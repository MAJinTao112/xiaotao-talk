//go:build integration

package e2e

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
)

const (
	baseURL    = "https://127.0.0.1:8000"
	testUserID = "U_RPC_TEST_001"
	peerUserID = "U_RPC_TEST_002"
)

func TestRPCDomains(t *testing.T) {
	tests := []struct {
		name string
		path string
		body string
	}{
		{"user", "/user/getUserInfo", `{"uuid":"U_RPC_TEST_001"}`},
		{"contact", "/contact/getUserList", `{"owner_id":"U_RPC_TEST_001"}`},
		{"group", "/group/getGroupInfoList", `{}`},
		{"session", "/session/getUserSessionList", `{"owner_id":"U_RPC_TEST_001"}`},
		{"message", "/message/getMessageList", `{"user_one_id":"U_RPC_TEST_001","user_two_id":"U_RPC_TEST_002"}`},
	}

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} // test-only self-signed certificate
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := client.Post(baseURL+tt.path, "application/json", bytes.NewBufferString(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()

			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				Code int `json:"code"`
			}
			if err := json.Unmarshal(body, &result); err != nil {
				t.Fatalf("invalid JSON response: %v: %s", err, body)
			}
			if result.Code < 0 {
				t.Fatalf("RPC request failed: %s", body)
			}
		})
	}
}

func TestWebSocketMessageRoundTrip(t *testing.T) {
	dialer := websocket.Dialer{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}} // test-only self-signed certificate
	conn, _, err := dialer.Dial("wss://127.0.0.1:8000/wss?client_id="+testUserID, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	content := fmt.Sprintf("integration-message-%d", time.Now().UnixNano())
	sessionID := fmt.Sprintf("S%019d", time.Now().UnixNano())
	payload := map[string]interface{}{
		"session_id":  sessionID,
		"type":        0,
		"content":     content,
		"send_id":     testUserID,
		"send_name":   "RPC测试用户",
		"send_avatar": "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png",
		"receive_id":  peerUserID,
	}
	if err := conn.WriteJSON(payload); err != nil {
		t.Fatal(err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), content) {
			break
		}
	}

	var message model.Message
	deadline := time.Now().Add(5 * time.Second)
	for {
		err = dao.GormDB.Where("content = ?", content).First(&message).Error
		if err == nil && message.Status == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("message was not persisted and acknowledged: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Cleanup(func() {
		dao.GormDB.Unscoped().Delete(&model.Message{}, "uuid = ?", message.Uuid)
	})
}
