package chat

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/zlog"
)

type fakeKafkaConsumer struct {
	messages   []kafkago.Message
	fetchIndex int
	committed  []int64
	commitErr  error
	onCommit   func(msg kafkago.Message)
}

func (f *fakeKafkaConsumer) FetchMessage(ctx context.Context) (kafkago.Message, error) {
	if f.fetchIndex >= len(f.messages) {
		<-ctx.Done()
		return kafkago.Message{}, ctx.Err()
	}
	msg := f.messages[f.fetchIndex]
	f.fetchIndex++
	return msg, nil
}

func (f *fakeKafkaConsumer) CommitMessages(_ context.Context, msgs ...kafkago.Message) error {
	if f.commitErr != nil {
		return f.commitErr
	}
	for _, m := range msgs {
		f.committed = append(f.committed, m.Offset)
		if f.onCommit != nil {
			f.onCommit(m)
		}
	}
	return nil
}

func TestKafkaConsumerRetriesUntilPersistSucceedsBeforeCommit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := &fakeKafkaConsumer{
		messages: []kafkago.Message{
			{Partition: 0, Offset: 10, Value: []byte("msg-10")},
			{Partition: 0, Offset: 11, Value: []byte("msg-11")},
		},
	}
	reader.onCommit = func(msg kafkago.Message) {
		if msg.Offset == 11 {
			cancel()
		}
	}

	attempts := 0
	process := func(data []byte) (processOutcome, error) {
		if string(data) == "msg-10" {
			attempts++
			if attempts < 3 {
				return processOutcome{SendID: "U1", ClientMsgID: "cid-10"}, errors.New("mysql temporary unavailable")
			}
		}
		return processOutcome{SendID: "U1", ClientMsgID: "cid-10", MessageID: "M10", Seq: 1, Persisted: true}, nil
	}

	consumeKafkaLoop(ctx, reader, process, time.Millisecond, 4*time.Millisecond)

	if attempts != 3 {
		t.Fatalf("expected 3 attempts for offset 10, got %d", attempts)
	}
	if len(reader.committed) != 2 || reader.committed[0] != 10 || reader.committed[1] != 11 {
		t.Fatalf("expected strict in-order commits [10, 11], got %v", reader.committed)
	}
}

func TestKafkaConsumerDoesNotCommitWhenCancelledDuringRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := &fakeKafkaConsumer{
		messages: []kafkago.Message{
			{Partition: 0, Offset: 20, Value: []byte("msg-20")},
			{Partition: 0, Offset: 21, Value: []byte("msg-21")},
		},
	}

	attempts := 0
	process := func([]byte) (processOutcome, error) {
		attempts++
		if attempts == 2 {
			cancel()
		}
		return processOutcome{SendID: "U1", ClientMsgID: "cid-20"}, errors.New("mysql down")
	}

	consumeKafkaLoop(ctx, reader, process, time.Millisecond, 2*time.Millisecond)

	if len(reader.committed) != 0 {
		t.Fatalf("expected zero commits when persistence never succeeded, got %v", reader.committed)
	}
	if reader.fetchIndex != 1 {
		t.Fatalf("must not fetch offset 21 while offset 20 is failing; fetchIndex=%d", reader.fetchIndex)
	}
}

func TestKafkaConsumerCrashBeforeCommitRedeliveryIsIdempotent(t *testing.T) {
	store := newFakeMessageStore()
	cache := &fakeMessageCache{}
	dir := fakeDirectory{clients: map[string]*Client{}}

	payload, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S1",
		ClientMsgId: "crash-recovery-1",
		Type:        message_type_enum.Text,
		Content:     "persisted before crash",
		SendId:      "U1",
		ReceiveId:   "U2",
	})

	// First run: writes to MySQL, then fails to commit offset before shutdown.
	ctx1, cancel1 := context.WithCancel(context.Background())
	reader1 := &fakeKafkaConsumer{
		messages:  []kafkago.Message{{Partition: 0, Offset: 30, Value: payload}},
		commitErr: errors.New("broker disconnected"),
	}
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel1()
	}()
	consumeKafkaLoop(ctx1, reader1, func(data []byte) (processOutcome, error) {
		return safeProcessChatMessageWith(data, dir, store, cache)
	}, time.Millisecond, 2*time.Millisecond)

	if len(store.savedRecords) != 1 {
		t.Fatalf("expected 1 DB record after first run, got %d", len(store.savedRecords))
	}
	if len(reader1.committed) != 0 {
		t.Fatalf("expected 0 commits in first run, got %v", reader1.committed)
	}

	// Second run: Kafka redelivers offset 30; idempotent store returns existing row and commits.
	ctx2, cancel2 := context.WithCancel(context.Background())
	reader2 := &fakeKafkaConsumer{
		messages: []kafkago.Message{{Partition: 0, Offset: 30, Value: payload}},
		onCommit: func(kafkago.Message) { cancel2() },
	}
	consumeKafkaLoop(ctx2, reader2, func(data []byte) (processOutcome, error) {
		return safeProcessChatMessageWith(data, dir, store, cache)
	}, time.Millisecond, 2*time.Millisecond)

	if len(store.savedRecords) != 1 {
		t.Fatalf("redelivery must not insert a duplicate DB row, got %d", len(store.savedRecords))
	}
	if len(reader2.committed) != 1 || reader2.committed[0] != 30 {
		t.Fatalf("expected offset 30 committed after idempotent redelivery, got %v", reader2.committed)
	}
}

type fakeDeadLetterRecorder struct {
	failTimes int
	attempts  int
	recorded  []kafkago.Message
	causes    []string
}

func (d *fakeDeadLetterRecorder) RecordDeadLetter(_ context.Context, msg kafkago.Message, _ processOutcome, cause error) (string, error) {
	d.attempts++
	if d.attempts <= d.failTimes {
		return "", errors.New("temporary DLQ broker error")
	}
	d.recorded = append(d.recorded, msg)
	d.causes = append(d.causes, cause.Error())
	return "chat_message_dlq", nil
}

func TestValidateChatMessageInputAndErrorClassification(t *testing.T) {
	valid := request.ChatMessageRequest{
		SessionId:   "S123",
		ClientMsgId: "cid-ok-1",
		Type:        message_type_enum.File,
		SendId:      "U1",
		SendName:    "Alice",
		ReceiveId:   "U2",
		Url:         "/static/files/doc.pdf",
		FileType:    "pdf",
		FileName:    "doc.pdf",
		FileSize:    "12KB",
	}
	if err := validateChatMessageInput(valid); err != nil {
		t.Fatalf("expected valid message to pass validation, got %v", err)
	}

	invalidCases := []struct {
		name   string
		mutate func(*request.ChatMessageRequest)
	}{
		{"oversized session_id", func(r *request.ChatMessageRequest) { r.SessionId = strings.Repeat("S", 21) }},
		{"oversized client_msg_id", func(r *request.ChatMessageRequest) { r.ClientMsgId = strings.Repeat("c", 65) }},
		{"oversized file_type", func(r *request.ChatMessageRequest) { r.FileType = "application/pdf" }},
		{"oversized file_name", func(r *request.ChatMessageRequest) { r.FileName = strings.Repeat("f", 51) }},
		{"oversized content", func(r *request.ChatMessageRequest) { r.Content = strings.Repeat("x", 65536) }},
		{"invalid utf8", func(r *request.ChatMessageRequest) { r.Content = string([]byte{0xff, 0xfe}) }},
		{"unknown receiver prefix", func(r *request.ChatMessageRequest) { r.ReceiveId = "X123" }},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			cp := valid
			tc.mutate(&cp)
			err := validateChatMessageInput(cp)
			if err == nil || !isPermanentMessageError(err) {
				t.Fatalf("expected permanent validation error for %s, got %v", tc.name, err)
			}
		})
	}

	// MySQL 1406 (Data too long) -> permanent; 1205 (Lock wait timeout) & ErrBadConn -> transient.
	if !isPermanentMessageError(classifyPersistenceError(&mysqlDriver.MySQLError{Number: 1406, Message: "Data too long"})) {
		t.Fatal("MySQL 1406 must be classified as permanent")
	}
	if isPermanentMessageError(classifyPersistenceError(&mysqlDriver.MySQLError{Number: 1205, Message: "Lock wait timeout"})) {
		t.Fatal("MySQL 1205 must stay retryable/transient")
	}
	if isPermanentMessageError(classifyPersistenceError(driver.ErrBadConn)) {
		t.Fatal("driver.ErrBadConn must stay retryable/transient")
	}
}

func TestKafkaConsumerDeadLettersPermanentWriteErrorWithoutBlockingNextMessage(t *testing.T) {
	core, recorded := observer.New(zapcore.DebugLevel)
	restore := zlog.ReplaceLoggerForTest(zap.New(core))
	defer restore()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	badPayload := []byte(`{"session_id":"S1","client_msg_id":"bad-1","type":0,"send_id":"U1","receive_id":"U2","content":"bad"}`)
	goodPayload := []byte(`{"session_id":"S1","client_msg_id":"good-2","type":0,"send_id":"U1","receive_id":"U2","content":"good"}`)

	reader := &fakeKafkaConsumer{
		messages: []kafkago.Message{
			{Topic: "chat_message", Partition: 0, Offset: 50, Value: badPayload},
			{Topic: "chat_message", Partition: 0, Offset: 51, Value: goodPayload},
		},
		onCommit: func(msg kafkago.Message) {
			if msg.Offset == 51 {
				cancel()
			}
		},
	}
	// DLQ fails once transiently, then succeeds: consumer must NOT drop the message
	// or commit offset 50 until DLQ write succeeds!
	dlq := &fakeDeadLetterRecorder{failTimes: 1}

	badAttempts := 0
	goodProcessed := 0
	consumeKafkaLoopWithDLQ(ctx, reader, dlq, func(data []byte) (processOutcome, error) {
		if strings.Contains(string(data), "bad-1") {
			badAttempts++
			return processOutcome{SendID: "U1", ReceiveID: "U2", SessionID: "S1", ClientMsgID: "bad-1"},
				classifyPersistenceError(&mysqlDriver.MySQLError{Number: 1406, Message: "Data too long for column 'url'"})
		}
		goodProcessed++
		return processOutcome{SendID: "U1", ReceiveID: "U2", SessionID: "S1", ClientMsgID: "good-2", MessageID: "M51", Seq: 1, Persisted: true}, nil
	}, time.Millisecond, 2*time.Millisecond)

	if badAttempts != 1 {
		t.Fatalf("permanent DB write error must not retry infinitely; got %d attempts", badAttempts)
	}
	if dlq.attempts != 2 || len(dlq.recorded) != 1 || dlq.recorded[0].Offset != 50 {
		t.Fatalf("expected unrecoverable message persisted to DLQ after 1 retry, got attempts=%d recorded=%d", dlq.attempts, len(dlq.recorded))
	}
	if goodProcessed != 1 {
		t.Fatalf("expected subsequent message at offset 51 to be processed, got %d", goodProcessed)
	}
	if len(reader.committed) != 2 || reader.committed[0] != 50 || reader.committed[1] != 51 {
		t.Fatalf("expected commits [50, 51], got %v", reader.committed)
	}
	if recorded.FilterField(zap.String("event", "chat_msg_dead_lettered")).Len() != 1 {
		t.Fatal("expected explicit chat_msg_dead_lettered failure log")
	}
}

func TestMessageLifecycleStructuredLogsAndPrivacy(t *testing.T) {
	core, recorded := observer.New(zapcore.DebugLevel)
	restore := zlog.ReplaceLoggerForTest(zap.New(core))
	defer restore()

	store := newFakeMessageStore()
	cache := &fakeMessageCache{}
	// Only U1 (sender) is online; U2 (recipient) is offline.
	dir := fakeDirectory{clients: map[string]*Client{"U1": newBufferedClient("U1")}}

	const secretBody = "TOP_SECRET_MESSAGE_CONTENT_DO_NOT_LOG"
	const secretFile = "secret-contract.pdf"
	payload, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S_TRACE_1",
		ClientMsgId: "cid-trace-1",
		Type:        message_type_enum.Text,
		Content:     secretBody,
		FileName:    secretFile,
		Url:         "/static/files/" + secretFile,
		SendId:      "U1",
		ReceiveId:   "U2",
	})

	ctx, cancel := context.WithCancel(context.Background())
	reader := &fakeKafkaConsumer{
		messages: []kafkago.Message{
			{Partition: 2, Offset: 77, Value: payload},
			{Partition: 2, Offset: 78, Value: payload}, // duplicate redelivery
		},
		onCommit: func(msg kafkago.Message) {
			if msg.Offset == 78 {
				cancel()
			}
		},
	}

	consumeKafkaLoop(ctx, reader, func(data []byte) (processOutcome, error) {
		return safeProcessChatMessageWith(data, dir, store, cache)
	}, time.Millisecond, 2*time.Millisecond)

	savedMsgID := store.savedRecords[0].Uuid
	seenEvents := make(map[string]observer.LoggedEntry)
	for _, entry := range recorded.All() {
		ctxMap := entry.ContextMap()
		if ev, ok := ctxMap["event"].(string); ok {
			seenEvents[ev] = entry
		}
		// Ensure neither message body nor file path/name ever leaks into logs.
		if strings.Contains(entry.Message, secretBody) || strings.Contains(entry.Message, secretFile) {
			t.Fatalf("sensitive payload leaked in log message: %s", entry.Message)
		}
		for k, v := range ctxMap {
			rendered := strings.ToLower(k) + "="
			if s, ok := v.(string); ok {
				rendered += s
			}
			if strings.Contains(rendered, secretBody) || strings.Contains(rendered, secretFile) {
				t.Fatalf("sensitive payload leaked in log field %s: %v", k, v)
			}
		}
	}

	for _, required := range []string{
		"chat_msg_persisted",
		"chat_msg_duplicate",
		"chat_msg_push_enqueued",
		"chat_msg_offset_committed",
	} {
		entry, ok := seenEvents[required]
		if !ok {
			t.Fatalf("missing structured lifecycle event %q", required)
		}
		fields := entry.ContextMap()
		if fields["send_id"] != "U1" || fields["client_msg_id"] != "cid-trace-1" {
			t.Fatalf("event %s missing send_id/client_msg_id: %+v", required, fields)
		}
		if fields["message_id"] != savedMsgID || fields["seq"] != int64(1) {
			t.Fatalf("event %s missing message_id=%s/seq=1: %+v", required, savedMsgID, fields)
		}
	}

	pushFields := seenEvents["chat_msg_push_enqueued"].ContextMap()
	if pushFields["target_count"] != int64(2) || pushFields["enqueued_count"] != int64(1) || pushFields["offline_count"] != int64(1) {
		t.Fatalf("unexpected push queue counts (U1 online, U2 offline): %+v", pushFields)
	}
	commitFields := seenEvents["chat_msg_offset_committed"].ContextMap()
	if commitFields["partition"] != int64(2) || commitFields["offset"] != int64(78) {
		t.Fatalf("unexpected committed partition/offset: %+v", commitFields)
	}
}
