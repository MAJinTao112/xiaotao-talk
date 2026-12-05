package rpcapi

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestGatewayProof(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	req, err := NewRequest("GetUserInfo", map[string]string{"uuid": "test-user"})
	if err != nil {
		t.Fatal(err)
	}
	if req.Verify(key, UserService) {
		t.Fatal("unsigned request accepted")
	}
	req.Sign(key, UserService)
	wire, _ := json.Marshal(req)
	var received Request
	if err := json.Unmarshal(wire, &received); err != nil || !received.Verify(key, UserService) {
		t.Fatal("signed request rejected:", err)
	}
	if received.Verify(key, GroupService) {
		t.Fatal("proof accepted by the wrong service")
	}
	received.Payload = json.RawMessage(`{"uuid":"different-user"}`)
	if received.Verify(key, UserService) {
		t.Fatal("changed request accepted")
	}
}
