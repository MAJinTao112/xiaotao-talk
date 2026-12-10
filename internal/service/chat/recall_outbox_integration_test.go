//go:build integration

package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

func TestIntegrationRecallOutboxRetriesWithoutReconnecting(t *testing.T) {
	requireIsolatedFaultTestEnv(t)
	db := dao.GormDB
	stamp := time.Now().UnixNano()
	senderID, receiverID := fmt.Sprintf("U%019d", stamp), fmt.Sprintf("U%019d", stamp+1)
	conversation := model.ConversationKey(senderID, receiverID)
	msg, _, err := saveMessageIdempotent(db, model.Message{
		Uuid: fmt.Sprintf("M%019d", stamp), SessionId: "S_RECALL_RETRY",
		SendId: senderID, ReceiveId: receiverID, ConversationKey: conversation,
		Content: "recall outbox fixture", Type: message_type_enum.Text, CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Where("message_uuid = ?", msg.Uuid).Delete(&model.RecallNotice{})
		db.Where("uuid = ?", msg.Uuid).Delete(&model.Message{})
		db.Where("conversation_key = ?", conversation).Delete(&model.ConversationSequence{})
	})
	_, recalled, code := gormservice.MessageService.RecallMessage(senderID, msg.Uuid)
	if code != 0 || recalled == nil || recalled.UpdatedSeq <= msg.Seq || recalled.Content != "" {
		t.Fatalf("unexpected initial recall: code=%d, message=%+v", code, recalled)
	}
	_, repeated, code := gormservice.MessageService.RecallMessage(senderID, msg.Uuid)
	if code != 0 || repeated == nil || repeated.UpdatedSeq != recalled.UpdatedSeq {
		t.Fatalf("repeated recall must keep its original version: code=%d, message=%+v", code, repeated)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	receiver := newBufferedClient(receiverID)
	directory := fakeDirectory{clients: map[string]*Client{receiverID: receiver}}
	simulatedFailure := errors.New("injected first enqueue failure")
	if err := publishDueRecallNotices(ctx, db, func(_ context.Context, n model.RecallNotice) error {
		if n.MessageUUID != msg.Uuid || n.UpdatedSeq != recalled.UpdatedSeq {
			t.Fatalf("unexpected recall notice: %+v", n)
		}
		return simulatedFailure
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-receiver.SendBack:
		t.Fatal("failed attempt unexpectedly pushed a message")
	default:
	}
	var pending model.RecallNotice
	if err := db.Where("message_uuid = ?", msg.Uuid).First(&pending).Error; err != nil || pending.Attempts != 1 {
		t.Fatalf("failed publish should persist a retry: %+v, err=%v", pending, err)
	}
	var row model.Message
	if err := db.Where("uuid = ?", msg.Uuid).First(&row).Error; err != nil || row.Status != message_status_enum.Recalled || row.Content != "" {
		t.Fatalf("notice failure must not restore the message: status=%d, err=%v", row.Status, err)
	}
	// A fresh relay invocation has no memory of the first attempt. It reads
	// the durable job from MySQL and sends to the same online client.
	timer := time.NewTimer(time.Until(pending.NextAttemptAt) + 20*time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	publish := func(_ context.Context, n model.RecallNotice) error {
		payload, err := json.Marshal(request.ChatMessageRequest{
			Action: "recall_broadcast", MessageUuid: n.MessageUUID,
			UpdatedSeq: n.UpdatedSeq, SendId: n.SendID, ReceiveId: n.ReceiveID,
		})
		if err != nil {
			return err
		}
		_, err = processChatMessageWith(payload, directory, gormMessageStore{}, nil)
		return err
	}
	if err := publishDueRecallNotices(ctx, db, publish); err != nil {
		t.Fatal(err)
	}
	checkPush := func() {
		t.Helper()
		select {
		case pushed := <-receiver.SendBack:
			var notice respond.GetMessageListRespond
			if err := json.Unmarshal(pushed.Message, &notice); err != nil || notice.Uuid != msg.Uuid || notice.Seq != msg.Seq ||
				notice.UpdatedSeq != recalled.UpdatedSeq || notice.Status != message_status_enum.Recalled || notice.Content != "" {
				t.Fatalf("unexpected recalled push: %+v, err=%v", notice, err)
			}
		case <-ctx.Done():
			t.Fatal("online receiver did not get the recall")
		}
	}
	checkPush()
	// Redelivery after an ambiguous transport ack is safe: same id/version and no new message row.
	if err := publish(ctx, pending); err != nil {
		t.Fatal(err)
	}
	checkPush()
	var count int64
	if err := db.Model(&model.Message{}).Where("conversation_key = ?", conversation).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("redelivery created a new message: count=%d, err=%v", count, err)
	}
	if err := db.Model(&model.RecallNotice{}).Where("message_uuid = ?", msg.Uuid).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("successful publication did not retire the pending notice: count=%d, err=%v", count, err)
	}
}
