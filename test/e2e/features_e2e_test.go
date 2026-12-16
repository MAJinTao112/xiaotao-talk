//go:build integration

package e2e

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

func makeFriendship(t *testing.T, u1, u2 model.UserInfo) {
	t.Helper()
	now := time.Now()
	for _, c := range []model.UserContact{
		{UserId: u1.Uuid, ContactId: u2.Uuid, ContactType: 0, Status: 0, CreatedAt: now, UpdateAt: now},
		{UserId: u2.Uuid, ContactId: u1.Uuid, ContactType: 0, Status: 0, CreatedAt: now, UpdateAt: now},
	} {
		if err := dao.GormDB.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func makeSamplePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{R: 220, G: 90, B: 40, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func uploadMultipart(
	t *testing.T,
	client *http.Client,
	base, path, fileName string,
	raw []byte,
	fields map[string]string,
	wantStatus, wantCode int,
) result {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, base+path, &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Origin", base)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var res result
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != wantStatus || res.Code != wantCode {
		t.Fatalf("%s: got HTTP %d / code %d, want %d / %d", path, resp.StatusCode, res.Code, wantStatus, wantCode)
	}
	return res
}

func getBinary(t *testing.T, client *http.Client, base, path string, wantStatus int) ([]byte, string) {
	t.Helper()
	resp, err := client.Get(base + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != wantStatus {
		t.Fatalf("GET %s: got HTTP %d, want %d (body=%s)", path, resp.StatusCode, wantStatus, string(raw))
	}
	return raw, resp.Header.Get("Content-Type")
}

type wsChatMsg struct {
	Uuid        string   `json:"uuid"`
	ClientMsgId string   `json:"client_msg_id"`
	Seq         int64    `json:"seq"`
	UpdatedSeq  int64    `json:"updated_seq"`
	Status      int8     `json:"status"`
	Type        int8     `json:"type"`
	SendId      string   `json:"send_id"`
	ReceiveId   string   `json:"receive_id"`
	Content     string   `json:"content"`
	MentionIDs  []string `json:"mention_ids"`
	Url         string   `json:"url"`
}

func readWSUntil(t *testing.T, ws *websocket.Conn, match func(wsChatMsg) bool) wsChatMsg {
	t.Helper()
	_ = ws.SetReadDeadline(time.Now().Add(8 * time.Second))
	for {
		_, raw, err := ws.ReadMessage()
		if err != nil {
			t.Fatalf("readWSUntil failed: %v", err)
		}
		var m wsChatMsg
		if json.Unmarshal(raw, &m) != nil {
			// Skip plain-text welcome frame.
			continue
		}
		if match(m) {
			return m
		}
	}
}

func findUserSessionUnread(t *testing.T, client *http.Client, base, ownerID, peerID string) (found bool, hasUnread bool) {
	t.Helper()
	rsp := post(t, client, base, "/session/getUserSessionList", map[string]string{"owner_id": ownerID}, 200, 200)
	var list []respond.UserSessionListRespond
	if err := json.Unmarshal(rsp.Data, &list); err != nil {
		t.Fatal(err)
	}
	for _, item := range list {
		if item.UserId == peerID {
			return true, item.HasUnread
		}
	}
	return false, false
}

func findGroupSessionUnread(t *testing.T, client *http.Client, base, ownerID, groupID string) (found bool, hasUnread bool) {
	t.Helper()
	rsp := post(t, client, base, "/session/getGroupSessionList", map[string]string{"owner_id": ownerID}, 200, 200)
	var list []respond.GroupSessionListRespond
	if err := json.Unmarshal(rsp.Data, &list); err != nil {
		t.Fatal(err)
	}
	for _, item := range list {
		if item.GroupId == groupID {
			return true, item.HasUnread
		}
	}
	return false, false
}

func TestUnreadRedDotPrivateAndGroup(t *testing.T) {
	base := isolatedURL(t)
	alice, bob := user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)

	clientA, clientB := newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientB, base, bob)

	opened := post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": bob.Uuid}, 200, 200)
	var sessionAB string
	if err := json.Unmarshal(opened.Data, &sessionAB); err != nil || sessionAB == "" {
		t.Fatalf("openSession failed: %v", err)
	}
	wsA := connect(t, clientA, base)

	// Alice sends 2 messages while Bob has not opened the session yet.
	cid1 := fmt.Sprintf("unread-1-%d", time.Now().UnixNano())
	cid2 := fmt.Sprintf("unread-2-%d", time.Now().UnixNano())
	for _, cid := range []string{cid1, cid2} {
		if err := wsA.WriteJSON(map[string]any{
			"session_id":    sessionAB,
			"client_msg_id": cid,
			"receive_id":    bob.Uuid,
			"content":       "hello " + cid,
			"type":          0,
		}); err != nil {
			t.Fatal(err)
		}
	}
	m1 := readWSUntil(t, wsA, func(m wsChatMsg) bool { return m.ClientMsgId == cid1 && m.Uuid != "" })
	m2 := readWSUntil(t, wsA, func(m wsChatMsg) bool { return m.ClientMsgId == cid2 && m.Uuid != "" })

	// Own messages must NOT count as unread for Alice; Bob's session list must auto-appear with red dot!
	_, aliceUnread := findUserSessionUnread(t, clientA, base, alice.Uuid, bob.Uuid)
	if aliceUnread {
		t.Fatal("sender's own message must not light unread dot")
	}
	bobFound, bobUnread := findUserSessionUnread(t, clientB, base, bob.Uuid, alice.Uuid)
	if !bobFound || !bobUnread {
		t.Fatalf("expected Bob's session row for Alice to exist with has_unread=true, got found=%v unread=%v", bobFound, bobUnread)
	}

	// Partial read up to m1.Seq must NOT clear unread dot because m2.Seq > m1.Seq is still unread.
	mark1 := post(t, clientB, base, "/session/markRead", map[string]any{
		"user_id":   bob.Uuid,
		"target_id": alice.Uuid,
		"read_seq":  m1.Seq,
	}, 200, 200)
	var mark1Data struct {
		LastReadSeq int64 `json:"last_read_seq"`
		HasUnread   bool  `json:"has_unread"`
	}
	_ = json.Unmarshal(mark1.Data, &mark1Data)
	if mark1Data.LastReadSeq != m1.Seq || !mark1Data.HasUnread {
		t.Fatalf("expected partial read to keep has_unread=true, got %+v", mark1Data)
	}

	// Reading up to m2.Seq clears the red dot.
	post(t, clientB, base, "/session/markRead", map[string]any{
		"user_id":   bob.Uuid,
		"target_id": alice.Uuid,
		"read_seq":  m2.Seq,
	}, 200, 200)
	_, bobUnread = findUserSessionUnread(t, clientB, base, bob.Uuid, alice.Uuid)
	if bobUnread {
		t.Fatal("expected unread dot to disappear after reading up to latest seq")
	}

	// Stale request with lower read_seq=1 must NOT push read watermark backward.
	stale := post(t, clientB, base, "/session/markRead", map[string]any{
		"user_id":   bob.Uuid,
		"target_id": alice.Uuid,
		"read_seq":  m1.Seq,
	}, 200, 200)
	var staleData struct {
		LastReadSeq int64 `json:"last_read_seq"`
		HasUnread   bool  `json:"has_unread"`
	}
	_ = json.Unmarshal(stale.Data, &staleData)
	if staleData.LastReadSeq != m2.Seq || staleData.HasUnread {
		t.Fatalf("stale markRead moved read_seq backward: %+v", staleData)
	}

	// Fresh re-login preserves read state (and becomes Bob's active session).
	clientB = newClient()
	login(t, clientB, base, bob)
	_, bobUnreadAfterRelogin := findUserSessionUnread(t, clientB, base, bob.Uuid, alice.Uuid)
	if bobUnreadAfterRelogin {
		t.Fatal("expected read state to persist across refresh/re-login")
	}

	// Group chat unread verification.
	post(t, clientA, base, "/group/createGroup", map[string]any{"name": "UnreadGrp", "add_mode": 0}, 200, 200)
	var grp model.GroupInfo
	if err := dao.GormDB.Order("id DESC").First(&grp, "owner_id = ?", alice.Uuid).Error; err != nil {
		t.Fatal(err)
	}
	post(t, clientB, base, "/group/enterGroupDirectly", map[string]string{"owner_id": grp.Uuid}, 200, 200)
	grpSessionRsp := post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": grp.Uuid}, 200, 200)
	var grpSessionID string
	_ = json.Unmarshal(grpSessionRsp.Data, &grpSessionID)

	grpCID := fmt.Sprintf("grp-unread-%d", time.Now().UnixNano())
	if err := wsA.WriteJSON(map[string]any{
		"session_id":    grpSessionID,
		"client_msg_id": grpCID,
		"receive_id":    grp.Uuid,
		"content":       "group notice",
		"type":          0,
	}); err != nil {
		t.Fatal(err)
	}
	gm := readWSUntil(t, wsA, func(m wsChatMsg) bool { return m.ClientMsgId == grpCID && m.Uuid != "" })

	_, aliceGrpUnread := findGroupSessionUnread(t, clientA, base, alice.Uuid, grp.Uuid)
	if aliceGrpUnread {
		t.Fatal("group sender must not see unread dot for own message")
	}
	grpFound, bobGrpUnread := findGroupSessionUnread(t, clientB, base, bob.Uuid, grp.Uuid)
	if !grpFound || !bobGrpUnread {
		t.Fatalf("expected Bob's group session to have unread dot, got found=%v unread=%v", grpFound, bobGrpUnread)
	}
	post(t, clientB, base, "/session/markRead", map[string]any{
		"user_id":   bob.Uuid,
		"target_id": grp.Uuid,
		"read_seq":  gm.Seq,
	}, 200, 200)
	_, bobGrpUnread = findGroupSessionUnread(t, clientB, base, bob.Uuid, grp.Uuid)
	if bobGrpUnread {
		t.Fatal("expected group unread dot to clear after markRead")
	}
}

func TestChatFileUploadAndDownload(t *testing.T) {
	base := isolatedURL(t)
	alice, bob := user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)
	clientA, clientB := newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientB, base, bob)

	tag := time.Now().UnixNano()
	name := fmt.Sprintf("附件 #%d.txt", tag)
	raw := []byte("xiaotao file attachment\n")
	uploadMultipart(t, clientA, base, "/message/uploadFile", name, raw, nil, 200, 200)

	opened := post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": bob.Uuid}, 200, 200)
	var sessionID string
	if err := json.Unmarshal(opened.Data, &sessionID); err != nil || sessionID == "" {
		t.Fatalf("expected an active session, got %q: %v", sessionID, err)
	}

	wsB, wsA := connect(t, clientB, base), connect(t, clientA, base)
	clientMsgID := fmt.Sprintf("file-%d", tag)
	fileURL := "/static/files/" + name
	if err := wsA.WriteJSON(map[string]any{
		"session_id":    sessionID,
		"client_msg_id": clientMsgID,
		"receive_id":    bob.Uuid,
		"type":          message_type_enum.File,
		"url":           fileURL,
		"file_name":     name,
		"file_size":     fmt.Sprintf("%dB", len(raw)),
		"file_type":     "txt",
	}); err != nil {
		t.Fatal(err)
	}

	msg := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == clientMsgID })
	if msg.Type != message_type_enum.File || msg.Url != fileURL || msg.Uuid == "" {
		t.Fatalf("expected a saved file message, got %+v", msg)
	}
	path := "/static/files/" + url.PathEscape(name)
	getBinary(t, newClient(), base, path, http.StatusUnauthorized)
	got, _ := getBinary(t, clientB, base, path, http.StatusOK)
	if !bytes.Equal(got, raw) {
		t.Fatal("recipient downloaded different file bytes")
	}
}

func TestChatImageUploadAndPermission(t *testing.T) {
	base := isolatedURL(t)
	alice, bob, carol := user(t, false, false), user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)

	clientA, clientB, clientC := newClient(), newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientB, base, bob)
	login(t, clientC, base, carol)

	// Invalid format (non-image disguised as .png) and unauthorized target must be rejected.
	uploadMultipart(t, clientA, base, "/message/uploadImage", "fake.png", []byte("not-an-image"),
		map[string]string{"receive_id": bob.Uuid}, 200, 400)
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	for _, upload := range []struct {
		url    string
		fields map[string]string
	}{
		{"/message/uploadImage", map[string]string{"receive_id": bob.Uuid}},
		{"/moment/uploadImage", nil},
	} {
		uploadMultipart(t, clientA, base, upload.url, "sample.webp", webp, upload.fields, 200, 200)
		uploadMultipart(t, clientA, base, upload.url, "broken.webp", webp[:len(webp)-1], upload.fields, 200, 400)
	}
	oversize := bytes.Repeat([]byte("A"), (10<<20)+1024)
	uploadMultipart(t, clientA, base, "/message/uploadImage", "huge.png", oversize,
		map[string]string{"receive_id": bob.Uuid}, 200, 400)
	pngBytes := makeSamplePNG(t)
	uploadMultipart(t, clientC, base, "/message/uploadImage", "unauth.png", pngBytes,
		map[string]string{"receive_id": alice.Uuid}, 403, 403)

	// Valid upload + real-time WebSocket delivery + history persistence + strict ACL check.
	up := uploadMultipart(t, clientA, base, "/message/uploadImage", "photo.png", pngBytes,
		map[string]string{"receive_id": bob.Uuid}, 200, 200)
	var upData struct {
		Url      string `json:"url"`
		FileName string `json:"file_name"`
		FileSize string `json:"file_size"`
		FileType string `json:"file_type"`
	}
	if err := json.Unmarshal(up.Data, &upData); err != nil || !strings.HasPrefix(upData.Url, "/message/image/") {
		t.Fatalf("unexpected upload response: %+v err=%v", upData, err)
	}

	opened := post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": bob.Uuid}, 200, 200)
	var sessionAB string
	_ = json.Unmarshal(opened.Data, &sessionAB)

	wsA, wsB := connect(t, clientA, base), connect(t, clientB, base)
	imgCID := fmt.Sprintf("img-cid-%d", time.Now().UnixNano())
	if err := wsA.WriteJSON(map[string]any{
		"session_id":    sessionAB,
		"client_msg_id": imgCID,
		"receive_id":    bob.Uuid,
		"type":          message_type_enum.Image,
		"url":           upData.Url,
		"file_name":     upData.FileName,
		"file_size":     upData.FileSize,
		"file_type":     upData.FileType,
	}); err != nil {
		t.Fatal(err)
	}

	gotB := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == imgCID })
	if gotB.Type != message_type_enum.Image || gotB.Url != upData.Url {
		t.Fatalf("expected Bob to receive image message in real time, got %+v", gotB)
	}

	// Visible in persisted history.
	hist := post(t, clientB, base, "/message/getMessageList", map[string]string{
		"user_one_id": alice.Uuid,
		"user_two_id": bob.Uuid,
	}, 200, 200)
	if !bytes.Contains(hist.Data, []byte(upData.Url)) {
		t.Fatalf("expected image URL %s in persisted history", upData.Url)
	}

	// Alice and Bob can fetch the image; third-party Carol gets 403 Forbidden.
	fetchedA, ctA := getBinary(t, clientA, base, upData.Url, 200)
	if !bytes.Equal(fetchedA, pngBytes) || ctA != "image/png" {
		t.Fatalf("Alice image mismatch: len=%d ct=%s", len(fetchedA), ctA)
	}
	fetchedB, _ := getBinary(t, clientB, base, upData.Url, 200)
	if !bytes.Equal(fetchedB, pngBytes) {
		t.Fatal("Bob image bytes mismatch")
	}
	getBinary(t, clientC, base, upData.Url, 403)

	// Group chat image ACL: send group image message, verify real-time & history, then after Bob leaves group, Bob loses access (403).
	post(t, clientA, base, "/group/createGroup", map[string]any{"name": "ImgGroup", "add_mode": 0}, 200, 200)
	var grp model.GroupInfo
	if err := dao.GormDB.Order("id DESC").First(&grp, "owner_id = ?", alice.Uuid).Error; err != nil {
		t.Fatal(err)
	}
	post(t, clientB, base, "/group/enterGroupDirectly", map[string]string{"owner_id": grp.Uuid}, 200, 200)
	grpSessionRsp := post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": grp.Uuid}, 200, 200)
	var grpSessionID string
	_ = json.Unmarshal(grpSessionRsp.Data, &grpSessionID)

	grpUp := uploadMultipart(t, clientA, base, "/message/uploadImage", "group.png", pngBytes,
		map[string]string{"receive_id": grp.Uuid}, 200, 200)
	var grpUpData struct {
		Url      string `json:"url"`
		FileName string `json:"file_name"`
		FileSize string `json:"file_size"`
		FileType string `json:"file_type"`
	}
	_ = json.Unmarshal(grpUp.Data, &grpUpData)

	// Before sending the group message, non-uploader Bob cannot read the unsent draft (404).
	getBinary(t, clientB, base, grpUpData.Url, 404)

	grpImgCID := fmt.Sprintf("grp-img-cid-%d", time.Now().UnixNano())
	if err := wsA.WriteJSON(map[string]any{
		"session_id":    grpSessionID,
		"client_msg_id": grpImgCID,
		"receive_id":    grp.Uuid,
		"type":          message_type_enum.Image,
		"url":           grpUpData.Url,
		"file_name":     grpUpData.FileName,
		"file_size":     grpUpData.FileSize,
		"file_type":     grpUpData.FileType,
	}); err != nil {
		t.Fatal(err)
	}
	gotGrpB := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == grpImgCID })
	if gotGrpB.Type != message_type_enum.Image || gotGrpB.Url != grpUpData.Url {
		t.Fatalf("expected Bob to receive group image message, got %+v", gotGrpB)
	}

	getBinary(t, clientB, base, grpUpData.Url, 200)
	getBinary(t, clientC, base, grpUpData.Url, 403)

	post(t, clientB, base, "/group/leaveGroup", map[string]string{"user_id": bob.Uuid, "group_id": grp.Uuid}, 200, 200)
	getBinary(t, clientB, base, grpUpData.Url, 403)
}

func TestMessageRecallRulesAndOfflineCatchup(t *testing.T) {
	base := isolatedURL(t)
	alice, bob := user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)

	clientA, clientB := newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientB, base, bob)

	opened := post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": bob.Uuid}, 200, 200)
	var sessionAB string
	_ = json.Unmarshal(opened.Data, &sessionAB)

	wsA, wsB := connect(t, clientA, base), connect(t, clientB, base)

	// 1. Send text message M1, image message M2, file message M3, and soon-expired message M4.
	pngBytes := makeSamplePNG(t)
	up := uploadMultipart(t, clientA, base, "/message/uploadImage", "recall.png", pngBytes,
		map[string]string{"receive_id": bob.Uuid}, 200, 200)
	var upData struct {
		Url string `json:"url"`
	}
	_ = json.Unmarshal(up.Data, &upData)

	cidText := fmt.Sprintf("rec-txt-%d", time.Now().UnixNano())
	cidImg := fmt.Sprintf("rec-img-%d", time.Now().UnixNano())
	cidFile := fmt.Sprintf("rec-file-%d", time.Now().UnixNano())
	cidOld := fmt.Sprintf("rec-old-%d", time.Now().UnixNano())

	for _, payload := range []map[string]any{
		{"session_id": sessionAB, "client_msg_id": cidText, "receive_id": bob.Uuid, "type": 0, "content": "SENSITIVE_RECALL_TEXT"},
		{"session_id": sessionAB, "client_msg_id": cidImg, "receive_id": bob.Uuid, "type": 4, "url": upData.Url, "file_name": "recall.png", "file_type": "png", "file_size": "120B"},
		{"session_id": sessionAB, "client_msg_id": cidFile, "receive_id": bob.Uuid, "type": 2, "url": "/static/files/a.txt", "file_name": "a.txt", "file_type": "txt", "file_size": "12B"},
		{"session_id": sessionAB, "client_msg_id": cidOld, "receive_id": bob.Uuid, "type": 0, "content": "TOO_OLD_TO_RECALL"},
	} {
		if err := wsA.WriteJSON(payload); err != nil {
			t.Fatal(err)
		}
	}

	mText := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == cidText })
	mImg := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == cidImg })
	mFile := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == cidFile })
	mOld := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == cidOld })

	// Recalling peer's message -> 403 Forbidden.
	post(t, clientB, base, "/message/recall", map[string]string{"message_uuid": mText.Uuid}, 403, 403)

	// Recalling non-text/image (file attachment) -> 400.
	post(t, clientA, base, "/message/recall", map[string]string{"message_uuid": mFile.Uuid}, 200, 400)

	// Backdate mOld to 181 seconds ago -> backend rejects >= 180s recall!
	past := time.Now().Add(-181 * time.Second)
	if err := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", mOld.Uuid).Updates(map[string]any{
		"created_at": past,
		"send_at":    sql.NullTime{Time: past, Valid: true},
	}).Error; err != nil {
		t.Fatal(err)
	}
	post(t, clientA, base, "/message/recall", map[string]string{"message_uuid": mOld.Uuid}, 200, 400)

	// Real-time recall push while Bob is online (recall mText):
	recRsp := post(t, clientA, base, "/message/recall", map[string]string{"message_uuid": mText.Uuid}, 200, 200)
	var recalledText respond.GetMessageListRespond
	if err := json.Unmarshal(recRsp.Data, &recalledText); err != nil {
		t.Fatal(err)
	}
	if recalledText.Uuid != mText.Uuid || recalledText.Seq != mText.Seq || recalledText.Status != message_status_enum.Recalled || recalledText.Content != "" {
		t.Fatalf("unexpected recall response: %+v", recalledText)
	}
	realtimeRecallB := readWSUntil(t, wsB, func(m wsChatMsg) bool {
		return m.Uuid == mText.Uuid && m.Status == message_status_enum.Recalled
	})
	if realtimeRecallB.Seq != mText.Seq || realtimeRecallB.Content != "" {
		t.Fatalf("realtime recall push leaked content or altered seq: %+v", realtimeRecallB)
	}

	// Duplicate recall must be idempotent and create no extra DB record.
	post(t, clientA, base, "/message/recall", map[string]string{"message_uuid": mText.Uuid}, 200, 200)
	var rowCount int64
	if err := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", mText.Uuid).Count(&rowCount).Error; err != nil || rowCount != 1 {
		t.Fatalf("expected 1 row after duplicate recall, got %d err=%v", rowCount, err)
	}

	// Now disconnect Bob (watermark before disconnect = max(realtimeRecallB.UpdatedSeq, mOld.Seq)),
	// recall image message mImg while Bob is offline, and verify Bob catches up the recall on reconnect!
	lastWatermarkBeforeOffline := realtimeRecallB.UpdatedSeq
	if mOld.Seq > lastWatermarkBeforeOffline {
		lastWatermarkBeforeOffline = mOld.Seq
	}
	_ = wsB.Close()

	post(t, clientA, base, "/message/recall", map[string]string{"message_uuid": mImg.Uuid}, 200, 200)

	// Old image URL must now return 404 Not Found!
	getBinary(t, clientA, base, upData.Url, 404)
	getBinary(t, clientB, base, upData.Url, 404)

	// Offline catch-up after lastWatermarkBeforeOffline returns recalled mImg with original seq & empty url.
	catchup := post(t, clientB, base, "/message/getMessageList", map[string]any{
		"user_one_id": alice.Uuid,
		"user_two_id": bob.Uuid,
		"after_seq":   lastWatermarkBeforeOffline,
	}, 200, 200)
	var delta []respond.GetMessageListRespond
	if err := json.Unmarshal(catchup.Data, &delta); err != nil {
		t.Fatal(err)
	}
	if len(delta) != 1 || delta[0].Uuid != mImg.Uuid || delta[0].Seq != mImg.Seq ||
		delta[0].Status != message_status_enum.Recalled || delta[0].Url != "" {
		t.Fatalf("expected offline catch-up to deliver recalled image state without URL, got %+v", delta)
	}

	// Full history also never leaks SENSITIVE_RECALL_TEXT or upData.Url.
	fullHist := post(t, clientB, base, "/message/getMessageList", map[string]any{
		"user_one_id": alice.Uuid,
		"user_two_id": bob.Uuid,
	}, 200, 200)
	if bytes.Contains(fullHist.Data, []byte("SENSITIVE_RECALL_TEXT")) || bytes.Contains(fullHist.Data, []byte(upData.Url)) {
		t.Fatalf("recalled plaintext or image URL leaked in history: %s", string(fullHist.Data))
	}
}

func TestMomentsVisibilityLifecycleAndUniqueLikes(t *testing.T) {
	base := isolatedURL(t)
	alice, bob, carol, dave := user(t, false, false), user(t, false, false), user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)
	makeFriendship(t, alice, dave)
	// Carol is NOT friends with Alice.

	clientA, clientB, clientC, clientD := newClient(), newClient(), newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientB, base, bob)
	login(t, clientC, base, carol)
	login(t, clientD, base, dave)

	// Upload moment image: draft image is accessible only to uploader Alice before publishing.
	pngBytes := makeSamplePNG(t)
	up := uploadMultipart(t, clientA, base, "/moment/uploadImage", "moment1.png", pngBytes, nil, 200, 200)
	var upData struct {
		MediaKey string `json:"media_key"`
		Url      string `json:"url"`
	}
	if err := json.Unmarshal(up.Data, &upData); err != nil || upData.MediaKey == "" {
		t.Fatalf("moment upload failed: %v", err)
	}
	getBinary(t, clientA, base, upData.Url, 200)
	getBinary(t, clientB, base, upData.Url, 403)
	getBinary(t, clientC, base, upData.Url, 403)

	// Publish Moment 1 (text + image) and Moment 2 (text) -> verify reverse chronological order + pagination.
	c1 := post(t, clientA, base, "/moment/create", map[string]any{
		"content":    "First moment with photo",
		"media_keys": []string{upData.MediaKey},
	}, 200, 200)
	var m1 respond.MomentItemRespond
	_ = json.Unmarshal(c1.Data, &m1)

	c2 := post(t, clientA, base, "/moment/create", map[string]any{
		"content": "Second newer moment",
	}, 200, 200)
	var m2 respond.MomentItemRespond
	_ = json.Unmarshal(c2.Data, &m2)

	// Friend Bob sees reverse-chronological pagination (m2 on page 1, m1 on page 2).
	page1Rsp := post(t, clientB, base, "/moment/list", map[string]any{"limit": 1}, 200, 200)
	var page1 respond.ListMomentsRespond
	_ = json.Unmarshal(page1Rsp.Data, &page1)
	if len(page1.Items) != 1 || page1.Items[0].Uuid != m2.Uuid || !page1.HasMore {
		t.Fatalf("unexpected page 1 for friend Bob: %+v", page1)
	}
	page2Rsp := post(t, clientB, base, "/moment/list", map[string]any{
		"before_id": page1.NextBeforeId,
		"limit":     1,
	}, 200, 200)
	var page2 respond.ListMomentsRespond
	_ = json.Unmarshal(page2Rsp.Data, &page2)
	if len(page2.Items) != 1 || page2.Items[0].Uuid != m1.Uuid {
		t.Fatalf("unexpected page 2 for friend Bob: %+v", page2)
	}

	// Friend Bob can view detail and published image.
	post(t, clientB, base, "/moment/detail", map[string]string{"moment_uuid": m1.Uuid}, 200, 200)
	getBinary(t, clientB, base, upData.Url, 200)

	// Stranger Carol sees 0 moments from Alice, and gets 403 on detail, image, like, and comment!
	carolListRsp := post(t, clientC, base, "/moment/list", map[string]any{"limit": 20}, 200, 200)
	var carolList respond.ListMomentsRespond
	_ = json.Unmarshal(carolListRsp.Data, &carolList)
	for _, item := range carolList.Items {
		if item.UserId == alice.Uuid {
			t.Fatalf("stranger Carol must not see Alice's moment in list: %+v", item)
		}
	}
	post(t, clientC, base, "/moment/detail", map[string]string{"moment_uuid": m1.Uuid}, 403, 403)
	getBinary(t, clientC, base, upData.Url, 403)
	post(t, clientC, base, "/moment/like", map[string]string{"moment_uuid": m1.Uuid, "action": "like"}, 403, 403)
	post(t, clientC, base, "/moment/comment", map[string]string{"moment_uuid": m1.Uuid, "content": "hi"}, 403, 403)

	// Duplicate like protection (both via API and raw DB unique constraint).
	post(t, clientB, base, "/moment/like", map[string]string{"moment_uuid": m1.Uuid, "action": "like"}, 200, 200)
	like2 := post(t, clientB, base, "/moment/like", map[string]string{"moment_uuid": m1.Uuid, "action": "like"}, 200, 200)
	var likedItem respond.MomentItemRespond
	_ = json.Unmarshal(like2.Data, &likedItem)
	if likedItem.LikeCount != 1 || !likedItem.LikedByMe {
		t.Fatalf("expected duplicate like to keep like_count=1, got %+v", likedItem)
	}
	// Verify DB-level unique constraint rejects raw duplicate insert directly.
	dupErr := dao.GormDB.Create(&model.MomentLike{
		MomentUuid: m1.Uuid,
		UserId:     bob.Uuid,
		CreatedAt:  time.Now(),
	}).Error
	if dupErr == nil {
		t.Fatal("expected DB unique constraint on moment_like(moment_uuid, user_id) to reject duplicate row")
	}

	// Unlike and comment by friend Bob; Bob cannot delete Alice's moment.
	unlikeRsp := post(t, clientB, base, "/moment/like", map[string]string{"moment_uuid": m1.Uuid, "action": "unlike"}, 200, 200)
	_ = json.Unmarshal(unlikeRsp.Data, &likedItem)
	if likedItem.LikeCount != 0 || likedItem.LikedByMe {
		t.Fatalf("expected unlike to drop like_count to 0, got %+v", likedItem)
	}
	commentRsp := post(t, clientB, base, "/moment/comment", map[string]string{
		"moment_uuid": m1.Uuid,
		"content":     "Great photo!",
	}, 200, 200)
	var commentedItem respond.MomentItemRespond
	_ = json.Unmarshal(commentRsp.Data, &commentedItem)
	if len(commentedItem.Comments) != 1 || commentedItem.Comments[0].Content != "Great photo!" {
		t.Fatalf("unexpected comments after AddComment: %+v", commentedItem.Comments)
	}
	post(t, clientB, base, "/moment/delete", map[string]string{"moment_uuid": m1.Uuid}, 403, 403)

	// Unfriending Bob immediately revokes Bob's access to Alice's moments & old image URL!
	post(t, clientA, base, "/contact/deleteContact", map[string]string{
		"owner_id":   alice.Uuid,
		"contact_id": bob.Uuid,
	}, 200, 200)
	post(t, clientB, base, "/moment/detail", map[string]string{"moment_uuid": m1.Uuid}, 403, 403)
	getBinary(t, clientB, base, upData.Url, 403)
	bobAfterUnfriendRsp := post(t, clientB, base, "/moment/list", map[string]any{"limit": 20}, 200, 200)
	var bobAfterUnfriend respond.ListMomentsRespond
	_ = json.Unmarshal(bobAfterUnfriendRsp.Data, &bobAfterUnfriend)
	for _, item := range bobAfterUnfriend.Items {
		if item.UserId == alice.Uuid {
			t.Fatal("unfriended Bob must no longer see Alice's moments in list")
		}
	}

	// Blacklisting friend Dave also immediately revokes Dave's access to old links!
	getBinary(t, clientD, base, upData.Url, 200)
	post(t, clientA, base, "/contact/blackContact", map[string]string{
		"owner_id":   alice.Uuid,
		"contact_id": dave.Uuid,
	}, 200, 200)
	post(t, clientD, base, "/moment/detail", map[string]string{"moment_uuid": m1.Uuid}, 403, 403)
	getBinary(t, clientD, base, upData.Url, 403)

	// Deleting own moment immediately revokes access to detail & old image URL (404) even for author Alice!
	post(t, clientA, base, "/moment/delete", map[string]string{"moment_uuid": m1.Uuid}, 200, 200)
	post(t, clientA, base, "/moment/detail", map[string]string{"moment_uuid": m1.Uuid}, 404, 404)
	getBinary(t, clientA, base, upData.Url, 404)
}
