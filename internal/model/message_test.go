package model

import (
	"strings"
	"testing"
)

func TestConversationKey(t *testing.T) {
	if got := ConversationKey("U2", "U1"); got != "P:U1:U2" {
		t.Fatalf("ConversationKey(U2, U1) = %q, want P:U1:U2", got)
	}
	if got := ConversationKey("U1", "U2"); got != "P:U1:U2" {
		t.Fatalf("ConversationKey(U1, U2) = %q, want P:U1:U2", got)
	}
	if got := ConversationKey("U1", "G100"); got != "G:G100" {
		t.Fatalf("ConversationKey(U1, G100) = %q, want G:G100", got)
	}
}

func TestNormalizeClientMsgID(t *testing.T) {
	if got := NormalizeClientMsgID("   "); got != nil {
		t.Fatalf("expected nil for blank client_msg_id, got %q", *got)
	}
	got := NormalizeClientMsgID("  msg-123  ")
	if got == nil || *got != "msg-123" {
		t.Fatalf("unexpected normalized client_msg_id: %v", got)
	}
	long := strings.Repeat("a", 80)
	trimmed := NormalizeClientMsgID(long)
	if trimmed == nil || len(*trimmed) != 64 {
		t.Fatalf("expected length 64 cap, got %v", trimmed)
	}
}
