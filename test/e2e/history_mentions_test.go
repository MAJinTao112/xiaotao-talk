//go:build integration

package e2e

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

type browseResult struct {
	Messages []respond.GetMessageListRespond `json:"messages"`
	Next     int64                           `json:"next_before_seq"`
}

func decodeResult[T any](t *testing.T, response result) T {
	t.Helper()
	var data T
	if err := json.Unmarshal(response.Data, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestBrowseConversationHistory(t *testing.T) {
	base := isolatedURL(t)
	alice, bob, outsider := user(t, false, false), user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)
	clientA, clientC := newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientC, base, outsider)

	now := time.Now()
	rows := make([]model.Message, 0, 34)
	for seq := int64(1); seq <= 34; seq++ {
		row := model.Message{
			Uuid: fmt.Sprintf("M%019d", now.UnixNano()+seq), SessionId: "SBrowserFixture",
			ConversationKey: model.ConversationKey(alice.Uuid, bob.Uuid),
			Seq:             seq, UpdatedSeq: seq, Type: message_type_enum.Text,
			Content: "会议安排", SendId: alice.Uuid, SendName: alice.Nickname,
			ReceiveId: bob.Uuid, Status: message_status_enum.Saved, CreatedAt: now,
		}
		switch seq {
		case 2:
			row.Content = "旧消息：进度 90%_验收"
		case 3:
			row.Content = "旧消息：进度 90AB验收"
		case 4:
			row.Status = message_status_enum.Recalled
			row.Content = "旧数据中仍有撤回关键字"
		case 5:
			row.Type, row.FileName = message_type_enum.File, "技术方案.pdf"
		}
		rows = append(rows, row)
	}
	if err := dao.GormDB.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	browse := func(fields map[string]any) browseResult {
		fields["contact_id"] = bob.Uuid
		return decodeResult[browseResult](t, post(t, clientA, base, "/message/browse", fields, 200, 200))
	}
	first := browse(map[string]any{})
	if len(first.Messages) != 30 || first.Messages[0].Seq != 34 || first.Next != 5 {
		t.Fatalf("expected the latest 30 messages; count=%d cursor=%d", len(first.Messages), first.Next)
	}
	second := browse(map[string]any{"before_seq": first.Next})
	if len(second.Messages) != 4 || second.Messages[0].Seq != 4 || second.Messages[0].Content != "" || second.Next != 0 {
		t.Fatal("history should page without overlap and redact recalled content")
	}
	match := browse(map[string]any{"keyword": "90%_"})
	if len(match.Messages) != 1 || match.Messages[0].Seq != 2 {
		t.Fatal("search must find records outside the latest page, treating % and _ literally")
	}
	if got := browse(map[string]any{"keyword": "撤回关键字"}); len(got.Messages) != 0 {
		t.Fatal("search included a recalled message")
	}
	if got := browse(map[string]any{"keyword": "技术方案"}); len(got.Messages) != 1 || got.Messages[0].Seq != 5 {
		t.Fatal("search did not find a file by its name")
	}
	context := browse(map[string]any{"anchor_seq": 2})
	if len(context.Messages) != 12 || context.Messages[0].Seq != 1 || context.Messages[1].Seq != 2 || context.Messages[11].Seq != 12 {
		t.Fatal("search result should show the selected message and nearby context")
	}
	post(t, clientC, base, "/message/browse", map[string]any{"contact_id": bob.Uuid, "keyword": "会议"}, 403, 403)
	post(t, clientA, base, "/message/browse", map[string]any{"contact_id": bob.Uuid, "anchor_seq": -1}, 200, 400)

	var readRows int64
	if err := dao.GormDB.Model(&model.ConversationReadState{}).Where("user_id = ? AND conversation_key = ?",
		alice.Uuid, model.ConversationKey(alice.Uuid, bob.Uuid)).Count(&readRows).Error; err != nil {
		t.Fatal(err)
	}
	if readRows != 0 {
		t.Fatal("browsing history should not advance the chat read watermark")
	}
}

func TestGroupMentionLifecycle(t *testing.T) {
	base := isolatedURL(t)
	alice, bob, outsider := user(t, false, false), user(t, false, false), user(t, false, false)
	clientA, clientB, clientC := newClient(), newClient(), newClient()
	login(t, clientA, base, alice)
	login(t, clientB, base, bob)
	login(t, clientC, base, outsider)

	post(t, clientA, base, "/group/createGroup", map[string]any{"name": "测试提及", "add_mode": 0}, 200, 200)
	var group model.GroupInfo
	if err := dao.GormDB.First(&group, "owner_id = ?", alice.Uuid).Error; err != nil {
		t.Fatal(err)
	}
	post(t, clientB, base, "/group/enterGroupDirectly", map[string]string{"owner_id": group.Uuid}, 200, 200)
	session := decodeResult[string](t, post(t, clientA, base, "/session/openSession", map[string]string{"receive_id": group.Uuid}, 200, 200))
	wsB, wsA := connect(t, clientB, base), connect(t, clientA, base)
	send := func() wsChatMsg {
		cid := fmt.Sprintf("mention-%d", time.Now().UnixNano())
		if err := wsA.WriteJSON(map[string]any{
			"session_id": session, "client_msg_id": cid, "receive_id": group.Uuid,
			"type": 0, "content": "@同学 请看下这条消息", "mention_ids": []string{bob.Uuid, bob.Uuid, outsider.Uuid, alice.Uuid},
		}); err != nil {
			t.Fatal(err)
		}
		got := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.ClientMsgId == cid })
		if !slices.Equal(got.MentionIDs, []string{bob.Uuid}) {
			t.Fatal("mentions must include only distinct current group members other than the sender")
		}
		return got
	}
	hasMention := func() bool {
		reply := post(t, clientB, base, "/session/getGroupSessionList", map[string]string{}, 200, 200)
		for _, row := range decodeResult[[]respond.GroupSessionListRespond](t, reply) {
			if row.GroupId == group.Uuid {
				return row.HasMention
			}
		}
		t.Fatal("receiver group session missing")
		return false
	}
	first := send()
	if !hasMention() {
		t.Fatal("unread mention not reflected in session list")
	}
	page := decodeResult[browseResult](t, post(t, clientB, base, "/message/browse", map[string]any{
		"contact_id": group.Uuid, "keyword": "请看下",
	}, 200, 200))
	if len(page.Messages) != 1 || !slices.Equal(page.Messages[0].MentionIDs, []string{bob.Uuid}) {
		t.Fatal("group history must return saved mention IDs")
	}
	post(t, clientC, base, "/message/browse", map[string]any{"contact_id": group.Uuid}, 403, 403)
	post(t, clientB, base, "/session/markRead", map[string]any{"target_id": group.Uuid, "read_seq": first.Seq}, 200, 200)
	if hasMention() {
		t.Fatal("marking the conversation read should clear the mention badge")
	}
	second := send()
	if !hasMention() {
		t.Fatal("a later mention should relight the badge")
	}
	post(t, clientA, base, "/message/recall", map[string]string{"message_uuid": second.Uuid}, 200, 200)
	recalled := readWSUntil(t, wsB, func(m wsChatMsg) bool { return m.Uuid == second.Uuid && m.Status == message_status_enum.Recalled })
	if hasMention() || len(recalled.MentionIDs) != 0 || recalled.Content != "" {
		t.Fatal("recalled mentions must not survive in the badge or the WebSocket message")
	}
}
