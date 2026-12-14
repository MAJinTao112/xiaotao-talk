//go:build integration

package e2e

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

func TestWebRTCSignalingViaGateway(t *testing.T) {
	base := isolatedURL(t)
	a, b := user(t, false, false), user(t, false, false)
	makeFriendship(t, a, b)
	browserA, browserB := newClient(), newClient()
	login(t, browserA, base, a)
	login(t, browserB, base, b)
	session := func(ownerA bool) string {
		t.Helper()
		client, peer := browserA, b.Uuid
		if !ownerA {
			client, peer = browserB, a.Uuid
		}
		rsp := post(t, client, base, "/session/openSession", map[string]string{"receive_id": peer}, 200, 200)
		var id string
		if err := json.Unmarshal(rsp.Data, &id); err != nil || id == "" {
			t.Fatalf("could not open signaling session: %v", err)
		}
		return id
	}
	sessionA, sessionB := session(true), session(false)
	wsA, wsB := connect(t, browserA, base), connect(t, browserB, base)
	relay := func(from, to *websocket.Conn, sessionID, senderID, peerID, signal string) {
		t.Helper()
		err := from.WriteJSON(request.ChatMessageRequest{
			SessionId: sessionID, SendId: senderID, ReceiveId: peerID,
			Type: message_type_enum.AudioOrVideo, AVdata: signal,
		})
		if err != nil {
			t.Fatal(err)
		}
		_ = to.SetReadDeadline(time.Now().Add(8 * time.Second))
		for {
			_, frame, err := to.ReadMessage()
			if err != nil {
				t.Fatalf("signaling was not forwarded: %v", err)
			}
			var got respond.AVMessageRespond
			if json.Unmarshal(frame, &got) != nil || got.Type != message_type_enum.AudioOrVideo {
				continue
			}
			if got.SendId != senderID || got.ReceiveId != peerID || got.AVdata != signal {
				t.Fatalf("forwarded signaling does not match the sender, peer or payload")
			}
			return
		}
	}
	relay(wsA, wsB, sessionA, a.Uuid, b.Uuid, `{"messageId":"PROXY","type":"offer","messageData":{"sdp":"test-offer"}}`)
	relay(wsB, wsA, sessionB, b.Uuid, a.Uuid, `{"messageId":"PROXY","type":"answer","messageData":{"sdp":"test-answer"}}`)
	relay(wsA, wsB, sessionA, a.Uuid, b.Uuid, `{"messageId":"PROXY","type":"candidate","messageData":{"candidate":"test-ice"}}`)
}
