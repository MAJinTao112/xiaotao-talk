//go:build integration

package e2e

import (
	"encoding/json"
	"testing"
	"time"
)

type noticePage struct {
	Items []struct {
		ID          int64  `json:"id"`
		MomentUUID  string `json:"moment_uuid"`
		CommentUUID string `json:"comment_uuid"`
		Nickname    string `json:"nickname"`
		Content     string `json:"content"`
		Unread      bool   `json:"unread"`
	} `json:"items"`
	UnreadCount int `json:"unread_count"`
}

func TestMomentNotificationsOnlineOfflineAndOwnership(t *testing.T) {
	base := isolatedURL(t)
	alice, bob := user(t, false, false), user(t, false, false)
	makeFriendship(t, alice, bob)
	author, friend := newClient(), newClient()
	login(t, author, base, alice)
	login(t, friend, base, bob)
	published := post(t, author, base, "/moment/create", map[string]string{"content": "通知测试"}, 200, 200)
	var moment struct {
		UUID string `json:"uuid"`
	}
	if err := json.Unmarshal(published.Data, &moment); err != nil || moment.UUID == "" {
		t.Fatalf("missing published moment: %v", err)
	}
	like := map[string]string{"moment_uuid": moment.UUID, "action": "like"}
	comment := map[string]string{"moment_uuid": moment.UUID, "content": "好看！"}
	post(t, author, base, "/moment/like", like, 200, 200)
	post(t, author, base, "/moment/comment", comment, 200, 200)

	check := func(wantUnread, wantItems int) noticePage {
		t.Helper()
		res := post(t, author, base, "/moment/notifications", map[string]any{}, 200, 200)
		var page noticePage
		if err := json.Unmarshal(res.Data, &page); err != nil {
			t.Fatal(err)
		}
		if page.UnreadCount != wantUnread || len(page.Items) != wantItems {
			t.Fatalf("want %d unread / %d items, got %d / %d", wantUnread, wantItems, page.UnreadCount, len(page.Items))
		}
		return page
	}
	check(0, 0)
	ws := connect(t, author, base)
	post(t, friend, base, "/moment/like", like, 200, 200)
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, frame, err := ws.ReadMessage()
		if err != nil {
			t.Fatalf("did not get the online reminder: %v", err)
		}
		var event struct {
			Event      string `json:"event"`
			MomentUUID string `json:"moment_uuid"`
		}
		if json.Unmarshal(frame, &event) == nil && event.Event == "moment_activity" && event.MomentUUID == moment.UUID {
			break
		}
	}
	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}

	post(t, friend, base, "/moment/like", like, 200, 200) // duplicate should not create a second reminder
	post(t, friend, base, "/moment/comment", comment, 200, 200)
	author = newClient()
	login(t, author, base, alice)
	offline := check(2, 2)
	if offline.Items[0].CommentUUID == "" || offline.Items[0].Content != "好看！" ||
		offline.Items[0].Nickname != bob.Nickname || offline.Items[0].MomentUUID != moment.UUID {
		t.Fatal("comment reminder lacks the expected author, destination or content")
	}
	id := offline.Items[0].ID
	post(t, friend, base, "/moment/notifications", map[string]string{"user_id": alice.Uuid}, 403, 403)
	post(t, friend, base, "/moment/notifications/read", map[string]any{"user_id": alice.Uuid, "ids": []int64{id}}, 403, 403)
	post(t, friend, base, "/moment/notifications/read", map[string]any{"ids": []int64{id}}, 200, 200)
	check(2, 2)
	post(t, author, base, "/moment/notifications/read", map[string]any{"ids": []int64{id}}, 200, 200)
	page := check(1, 2)
	if page.Items[0].Unread || !page.Items[1].Unread {
		t.Fatal("marking one item read changed the wrong records")
	}
	like["action"] = "unlike"
	post(t, friend, base, "/moment/like", like, 200, 200)
	check(0, 1)
	post(t, author, base, "/moment/delete", map[string]string{"moment_uuid": moment.UUID}, 200, 200)
	check(0, 0)
}
