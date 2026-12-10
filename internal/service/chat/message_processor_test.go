package chat

import (
	"encoding/json"
	"sync"
	"testing"

	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

type fakeMessageStore struct {
	mu           sync.Mutex
	bySenderKey  map[string]model.Message
	seqs         map[string]int64
	savedRecords []model.Message
	groupMembers map[string][]string
}

func newFakeMessageStore() *fakeMessageStore {
	return &fakeMessageStore{
		bySenderKey:  make(map[string]model.Message),
		seqs:         make(map[string]int64),
		groupMembers: make(map[string][]string),
	}
}

func (s *fakeMessageStore) SaveIdempotent(message model.Message) (model.Message, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if message.ClientMsgId != nil {
		key := message.SendId + "|" + *message.ClientMsgId
		if existing, ok := s.bySenderKey[key]; ok {
			return existing, true, nil
		}
		s.seqs[message.ConversationKey]++
		message.Seq = s.seqs[message.ConversationKey]
		message.Status = message_status_enum.Saved
		s.bySenderKey[key] = message
		s.savedRecords = append(s.savedRecords, message)
		return message, false, nil
	}
	s.seqs[message.ConversationKey]++
	message.Seq = s.seqs[message.ConversationKey]
	message.Status = message_status_enum.Saved
	s.savedRecords = append(s.savedRecords, message)
	return message, false, nil
}

func (s *fakeMessageStore) LoadGroupMembers(groupID string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.groupMembers[groupID], nil
}

func (s *fakeMessageStore) LoadMessageByUUID(uuid string) (model.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.savedRecords {
		if m.Uuid == uuid {
			return m, nil
		}
	}
	return model.Message{}, permanentMessageError{err: osErrNotExist}
}

var osErrNotExist = &permanentMessageError{}

func (s *fakeMessageStore) EnsureRecipientSessions(model.Message, []string) {}

func (s *fakeMessageStore) SaveCallEvent(model.Message) error {
	return nil
}

type fakeMessageCache struct {
	privateCalls int
	groupCalls   int
}

func (c *fakeMessageCache) AppendPrivate(string, respond.GetMessageListRespond) error {
	c.privateCalls++
	return nil
}

func (c *fakeMessageCache) AppendGroup(string, respond.GetGroupMessageListRespond) error {
	c.groupCalls++
	return nil
}

type fakeDirectory struct {
	clients map[string]*Client
}

func (d fakeDirectory) GetClient(uuid string) *Client {
	return d.clients[uuid]
}

func newBufferedClient(uuid string) *Client {
	return &Client{
		Uuid:     uuid,
		SendBack: make(chan *MessageBack, 16),
		Done:     make(chan struct{}),
	}
}

func TestBuildStoredMessage(t *testing.T) {
	tests := []struct {
		name     string
		input    request.ChatMessageRequest
		wantURL  string
		wantSize string
	}{
		{
			name: "text clears file metadata",
			input: request.ChatMessageRequest{
				SessionId: "S1", ClientMsgId: "  c-1  ", Type: message_type_enum.Text, Content: "hello",
				SendId: "U2", ReceiveId: "U1", Url: "/file", FileSize: "3KB",
			},
			wantSize: "0B",
		},
		{
			name: "file keeps file metadata",
			input: request.ChatMessageRequest{
				SessionId: "S1", Type: message_type_enum.File,
				SendId: "U1", ReceiveId: "U2", Url: "/file", FileSize: "3KB",
			},
			wantURL: "/file", wantSize: "3KB",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := buildStoredMessage(tt.input)
			if message.Url != tt.wantURL || message.FileSize != tt.wantSize {
				t.Fatalf("got url=%q size=%q", message.Url, message.FileSize)
			}
			if message.ConversationKey != "P:U1:U2" {
				t.Fatalf("got conversation_key=%q, want P:U1:U2", message.ConversationKey)
			}
			if message.Status != message_status_enum.Saved {
				t.Fatalf("got status=%d, want Saved(%d)", message.Status, message_status_enum.Saved)
			}
		})
	}
}

func TestProcessChatMessageIdempotentPrivateAndSeq(t *testing.T) {
	store := newFakeMessageStore()
	cache := &fakeMessageCache{}
	clientA := newBufferedClient("U1")
	clientB := newBufferedClient("U2")
	dir := fakeDirectory{clients: map[string]*Client{"U1": clientA, "U2": clientB}}

	req := request.ChatMessageRequest{
		SessionId:   "S1",
		ClientMsgId: "client-dup-1",
		Type:        message_type_enum.Text,
		Content:     "hello once",
		SendId:      "U1",
		SendName:    "Alice",
		ReceiveId:   "U2",
	}
	payload, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := processChatMessageWith(payload, dir, store, cache); err != nil {
		t.Fatalf("first process failed: %v", err)
	}
	if _, err := processChatMessageWith(payload, dir, store, cache); err != nil {
		t.Fatalf("duplicate process failed: %v", err)
	}

	if len(store.savedRecords) != 1 {
		t.Fatalf("expected 1 stored row for duplicate client_msg_id, got %d", len(store.savedRecords))
	}
	if cache.privateCalls != 2 { // 2 Redis keys updated once on first save, 0 on duplicate
		t.Fatalf("expected cache updated only on first write (2 keys), got %d calls", cache.privateCalls)
	}

	var firstEcho, secondEcho respond.GetMessageListRespond
	if err := json.Unmarshal((<-clientA.SendBack).Message, &firstEcho); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal((<-clientA.SendBack).Message, &secondEcho); err != nil {
		t.Fatal(err)
	}
	if firstEcho.Uuid == "" || firstEcho.Uuid != secondEcho.Uuid {
		t.Fatalf("expected duplicate retry to return original uuid: first=%q second=%q", firstEcho.Uuid, secondEcho.Uuid)
	}
	if firstEcho.Seq != 1 || secondEcho.Seq != 1 {
		t.Fatalf("expected seq=1 for both echoes, got %d and %d", firstEcho.Seq, secondEcho.Seq)
	}
	if firstEcho.ClientMsgId != "client-dup-1" || firstEcho.Status != message_status_enum.Saved {
		t.Fatalf("unexpected echo metadata: %+v", firstEcho)
	}

	// Different sender with the same client_msg_id is NOT a duplicate and gets seq=2 in P:U1:U2.
	replyReq := req
	replyReq.SendId = "U2"
	replyReq.ReceiveId = "U1"
	replyReq.SessionId = "S2"
	replyReq.Content = "reply from B"
	replyPayload, _ := json.Marshal(replyReq)
	if _, err := processChatMessageWith(replyPayload, dir, store, cache); err != nil {
		t.Fatalf("reply process failed: %v", err)
	}
	if len(store.savedRecords) != 2 {
		t.Fatalf("expected 2 stored rows across different senders, got %d", len(store.savedRecords))
	}
	if store.savedRecords[1].Seq != 2 {
		t.Fatalf("expected reply to get seq=2 in shared private conversation, got %d", store.savedRecords[1].Seq)
	}
}

func TestProcessChatMessageIdempotentGroup(t *testing.T) {
	store := newFakeMessageStore()
	store.groupMembers["G1"] = []string{"U1", "U2"}
	cache := &fakeMessageCache{}
	clientA := newBufferedClient("U1")
	dir := fakeDirectory{clients: map[string]*Client{"U1": clientA}}

	payload, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "SG1",
		ClientMsgId: "group-msg-1",
		Type:        message_type_enum.Text,
		Content:     "hi group",
		SendId:      "U1",
		ReceiveId:   "G1",
	})

	if _, err := processChatMessageWith(payload, dir, store, cache); err != nil {
		t.Fatal(err)
	}
	if _, err := processChatMessageWith(payload, dir, store, cache); err != nil {
		t.Fatal(err)
	}
	if len(store.savedRecords) != 1 {
		t.Fatalf("expected 1 stored group message, got %d", len(store.savedRecords))
	}
	if cache.groupCalls != 1 {
		t.Fatalf("expected group cache updated once, got %d", cache.groupCalls)
	}
}

func TestNormalizePath(t *testing.T) {
	if got := normalizePath("https://example.com/static/avatars/a.png"); got != "/static/avatars/a.png" {
		t.Fatalf("unexpected normalized path %q", got)
	}
	if got := normalizePath(""); got != "" {
		t.Fatalf("empty path changed to %q", got)
	}
}

func TestShouldPersistCallEvent(t *testing.T) {
	if !shouldPersistCallEvent(request.AVData{MessageId: "PROXY", Type: "start_call"}) {
		t.Fatal("start_call should be persisted")
	}
	if shouldPersistCallEvent(request.AVData{MessageId: "PROXY", Type: "candidate"}) {
		t.Fatal("ICE candidate should not be persisted")
	}
}
