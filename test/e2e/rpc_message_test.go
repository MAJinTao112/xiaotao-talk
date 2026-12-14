//go:build integration

package e2e

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
	myredis "xiaotao-talk/internal/service/redis"
)

const testPassword = "isolated-test-password"

type result struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

func isolatedURL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("XIAOTAO_E2E_URL")
	endpoint, err := url.Parse(base)
	cfg := config.GetConfig()
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() != "127.0.0.1" ||
		cfg.MysqlConfig.Host != "127.0.0.1" || !strings.HasSuffix(cfg.MysqlConfig.DatabaseName, "_auth_test") {
		t.Skip("set XIAOTAO_E2E_URL and an isolated local *_auth_test database")
	}
	return strings.TrimRight(base, "/")
}

func newClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, Timeout: 8 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} // isolated self-signed test
}

func post(t *testing.T, client *http.Client, base, path string, body any, status, code int) result {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Post(base+path, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var value result
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status || value.Code != code {
		t.Fatalf("%s: got HTTP %d / code %d, want %d / %d", path, response.StatusCode, value.Code, status, code)
	}
	if (path == "/login" || path == "/user/smsLogin") && code == 200 {
		cookies := response.Cookies()
		if len(cookies) != 1 || cookies[0].Name != auth.CookieName || !cookies[0].HttpOnly || !cookies[0].Secure {
			t.Fatal("login did not set the expected protected cookie")
		}
	}
	return value
}

func user(t *testing.T, admin, legacy bool) model.UserInfo {
	t.Helper()
	now := time.Now().UnixNano()
	hash := []byte(testPassword)
	var err error
	if !legacy {
		hash, err = bcrypt.GenerateFromPassword(hash, bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
	}
	u := model.UserInfo{Uuid: fmt.Sprintf("U%019d", now), Nickname: "Test user",
		Telephone: fmt.Sprintf("199%08d", now%100000000), Password: string(hash)}
	if admin {
		u.IsAdmin = 1
	}
	if err := dao.GormDB.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func login(t *testing.T, client *http.Client, base string, u model.UserInfo) {
	t.Helper()
	post(t, client, base, "/login", map[string]string{"telephone": u.Telephone, "password": testPassword}, 200, 200)
	parsed, _ := url.Parse(base)
	for _, cookie := range client.Jar.Cookies(parsed) {
		if cookie.Name == auth.CookieName {
			return
		}
	}
	t.Fatal("browser authentication cookie missing")
}

func connect(t *testing.T, client *http.Client, base string) *websocket.Conn {
	t.Helper()
	dialer := websocket.Dialer{Jar: client.Jar, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	ws, _, err := dialer.Dial("wss"+strings.TrimPrefix(base, "https")+"/wss", http.Header{"Origin": {base}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.Close() })
	return ws
}

func assertClosed(t *testing.T, ws *websocket.Conn) {
	t.Helper()
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			if !websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
				t.Fatalf("expected authentication close, got %v", err)
			}
			return
		}
	}
}

func TestAuthenticatedChat(t *testing.T) {
	base := isolatedURL(t)
	sender, recipient, admin := user(t, false, false), user(t, false, false), user(t, true, false)
	for _, c := range []model.UserContact{
		{UserId: sender.Uuid, ContactId: recipient.Uuid, UpdateAt: time.Now()},
		{UserId: recipient.Uuid, ContactId: sender.Uuid, UpdateAt: time.Now()},
	} {
		if err := dao.GormDB.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}
	a, b, operator := newClient(), newClient(), newClient()
	post(t, a, base, "/user/getUserInfo", nil, 401, 401)
	login(t, a, base, sender)
	login(t, b, base, recipient)
	login(t, operator, base, admin)
	post(t, a, base, "/user/getUserInfo", map[string]string{}, 200, 200)
	post(t, a, base, "/contact/getUserList", map[string]string{}, 200, 200)
	post(t, a, base, "/session/getUserSessionList", map[string]string{}, 200, 200)
	post(t, operator, base, "/group/getGroupInfoList", nil, 200, 200)
	post(t, a, base, "/user/getUserInfoList", map[string]string{}, 403, 403)
	post(t, a, base, "/user/updateUserInfo", map[string]string{"uuid": recipient.Uuid}, 403, 403)
	history := map[string]string{"user_one_id": sender.Uuid, "user_two_id": recipient.Uuid}
	post(t, operator, base, "/message/getMessageList", history, 403, 403)
	// Direct Protobuf binding accepts int32; the service must still reject
	// values that do not fit the legacy int8 instead of silently truncating.
	post(t, a, base, "/group/createGroup", map[string]any{"name": "Invalid group", "add_mode": 256}, 400, 400)
	post(t, a, base, "/group/createGroup", map[string]any{"name": "Auth test group", "add_mode": 0}, 200, 200)
	var group model.GroupInfo
	if err := dao.GormDB.First(&group, "owner_id = ?", sender.Uuid).Error; err != nil {
		t.Fatal(err)
	}
	groupHistory := map[string]string{"group_id": group.Uuid}
	post(t, a, base, "/message/getGroupMessageList", groupHistory, 200, 200)
	post(t, b, base, "/message/getGroupMessageList", groupHistory, 403, 403)
	post(t, b, base, "/group/enterGroupDirectly", map[string]string{"owner_id": group.Uuid}, 200, 200)
	post(t, b, base, "/message/getGroupMessageList", groupHistory, 200, 200)
	joined := post(t, b, base, "/contact/loadMyJoinedGroup", map[string]string{}, 200, 200)
	if !bytes.Contains(joined.Data, []byte(group.Uuid)) {
		t.Fatal("joined group missing before deletion")
	}
	post(t, operator, base, "/group/deleteGroups", map[string][]string{"uuid_list": {group.Uuid}}, 200, 200)
	joined = post(t, b, base, "/contact/loadMyJoinedGroup", map[string]string{}, 200, 200)
	if bytes.Contains(joined.Data, []byte(group.Uuid)) {
		t.Fatal("deleted group is still present in the joined list")
	}
	post(t, a, base, "/session/openSession", map[string]string{
		"send_id": recipient.Uuid, "receive_id": recipient.Uuid,
	}, 403, 403)
	opened := post(t, a, base, "/session/openSession", map[string]string{"receive_id": recipient.Uuid}, 200, 200)
	var sessionID string
	if err := json.Unmarshal(opened.Data, &sessionID); err != nil || sessionID == "" {
		t.Fatalf("session not open: %v", err)
	}
	senderSocket, recipientSocket := connect(t, a, base), connect(t, b, base)
	content := fmt.Sprintf("auth-test-%d", time.Now().UnixNano())
	clientMsgID := fmt.Sprintf("e2e-cid-%d", time.Now().UnixNano())
	outbound := map[string]any{
		"session_id":    sessionID,
		"client_msg_id": clientMsgID,
		"receive_id":    recipient.Uuid,
		"content":       content,
		"type":          0,
	}
	if err := senderSocket.WriteJSON(outbound); err != nil {
		t.Fatal(err)
	}
	_ = recipientSocket.SetReadDeadline(time.Now().Add(8 * time.Second))
	var msg struct {
		Uuid        string `json:"uuid"`
		ClientMsgId string `json:"client_msg_id"`
		Seq         int64  `json:"seq"`
		Status      int8   `json:"status"`
		Sender      string `json:"send_id"`
		Content     string `json:"content"`
	}
	if err := recipientSocket.ReadJSON(&msg); err != nil || msg.Sender != sender.Uuid || msg.Content != content || msg.Uuid == "" || msg.Seq <= 0 {
		t.Fatalf("expected authenticated message at recipient: %v (msg=%+v)", err, msg)
	}

	// Retry sending the exact same client_msg_id: DB must still have only one record.
	if err := senderSocket.WriteJSON(outbound); err != nil {
		t.Fatal(err)
	}
	_ = recipientSocket.SetReadDeadline(time.Now().Add(8 * time.Second))
	var dupMsg struct {
		Uuid string `json:"uuid"`
		Seq  int64  `json:"seq"`
	}
	if err := recipientSocket.ReadJSON(&dupMsg); err != nil || dupMsg.Uuid != msg.Uuid || dupMsg.Seq != msg.Seq {
		t.Fatalf("expected idempotent retry to return original message %s/%d, got %+v (err=%v)", msg.Uuid, msg.Seq, dupMsg, err)
	}
	var count int64
	if err := dao.GormDB.Model(&model.Message{}).Where("send_id = ? AND client_msg_id = ?", sender.Uuid, clientMsgID).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("expected 1 persisted row for (%s, %s), got count=%d err=%v", sender.Uuid, clientMsgID, count, err)
	}

	// Disconnect B, send an offline message from A, then verify B catches up only messages after msg.Seq.
	_ = recipientSocket.Close()
	offlineContent := fmt.Sprintf("offline-catchup-%d", time.Now().UnixNano())
	offlineCID := fmt.Sprintf("e2e-offline-%d", time.Now().UnixNano())
	if err := senderSocket.WriteJSON(map[string]any{
		"session_id":    sessionID,
		"client_msg_id": offlineCID,
		"receive_id":    recipient.Uuid,
		"content":       offlineContent,
		"type":          0,
	}); err != nil {
		t.Fatal(err)
	}
	_ = senderSocket.SetReadDeadline(time.Now().Add(8 * time.Second))
	for {
		var ack struct {
			ClientMsgId string `json:"client_msg_id"`
			Seq         int64  `json:"seq"`
		}
		if err := senderSocket.ReadJSON(&ack); err != nil {
			t.Fatalf("waiting for offline message save confirmation: %v", err)
		}
		if ack.ClientMsgId == offlineCID {
			if ack.Seq <= msg.Seq {
				t.Fatalf("expected offline message seq > %d, got %d", msg.Seq, ack.Seq)
			}
			break
		}
	}
	catchup := post(t, b, base, "/message/getMessageList", map[string]any{
		"user_one_id": sender.Uuid,
		"user_two_id": recipient.Uuid,
		"after_seq":   msg.Seq,
	}, 200, 200)
	var caughtUp []struct {
		Uuid    string `json:"uuid"`
		Seq     int64  `json:"seq"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(catchup.Data, &caughtUp); err != nil {
		t.Fatal(err)
	}
	if len(caughtUp) != 1 || caughtUp[0].Content != offlineContent || caughtUp[0].Seq <= msg.Seq {
		t.Fatalf("expected only the 1 missed message after seq %d, got %+v", msg.Seq, caughtUp)
	}

	recipientSocket = connect(t, b, base)
	result := post(t, b, base, "/message/getMessageList", history, 200, 200)
	if !bytes.Contains(result.Data, []byte(content)) || !bytes.Contains(result.Data, []byte(offlineContent)) {
		t.Fatal("message not in persisted history")
	}
	parsed, _ := url.Parse(base)
	oldCookies := b.Jar.Cookies(parsed)
	post(t, b, base, "/user/wsLogout", nil, 200, 200)
	assertClosed(t, recipientSocket)
	b.Jar.SetCookies(parsed, oldCookies)
	post(t, b, base, "/user/getUserInfo", nil, 401, 401)
	post(t, operator, base, "/user/disableUsers", map[string]any{"uuid_list": []string{sender.Uuid}}, 200, 200)
	assertClosed(t, senderSocket)
	post(t, a, base, "/user/getUserInfo", nil, 401, 401)
}

func TestLegacyPasswordReset(t *testing.T) {
	base := isolatedURL(t)
	old := user(t, false, true)
	client := newClient()
	body := map[string]string{"telephone": old.Telephone, "password": testPassword}
	post(t, client, base, "/login", body, 200, 400)
	const otp = "054271"
	if err := myredis.SetKeyEx("auth_code_"+old.Telephone, otp, time.Minute); err != nil {
		t.Fatal(err)
	}
	body["sms_code"] = otp
	post(t, client, base, "/user/resetPassword", body, 200, 200)
	post(t, client, base, "/user/resetPassword", body, 200, 400)
	login(t, client, base, old)
	var stored model.UserInfo
	if err := dao.GormDB.First(&stored, "uuid = ?", old.Uuid).Error; err != nil ||
		bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte(testPassword)) != nil {
		t.Fatal("password was not stored as bcrypt after reset")
	}
	if err := myredis.SetKeyEx("auth_code_"+old.Telephone, otp, time.Minute); err != nil {
		t.Fatal(err)
	}
	codeBody := map[string]string{"telephone": old.Telephone, "sms_code": otp}
	post(t, newClient(), base, "/user/smsLogin", codeBody, 200, 200)
	post(t, newClient(), base, "/user/smsLogin", codeBody, 200, 400)
}
