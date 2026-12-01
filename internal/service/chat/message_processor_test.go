package chat

import (
	"testing"

	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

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
				SessionId: "S1", Type: message_type_enum.Text, Content: "hello",
				SendId: "U1", ReceiveId: "U2", Url: "/file", FileSize: "3KB",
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
		})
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
