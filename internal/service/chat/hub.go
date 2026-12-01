package chat

import (
	"fmt"
	"sync"

	"github.com/gorilla/websocket"
	"xiaotao-talk/pkg/zlog"
)

type clientDirectory interface {
	GetClient(uuid string) *Client
}

type clientHub struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

func newClientHub() *clientHub {
	return &clientHub{clients: make(map[string]*Client)}
}

func (h *clientHub) add(client *Client) {
	h.mu.Lock()
	previous := h.clients[client.Uuid]
	h.clients[client.Uuid] = client
	h.mu.Unlock()
	if previous != nil && previous != client {
		previous.Close()
	}
}

func (h *clientHub) get(uuid string) *Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.clients[uuid]
}

func (h *clientHub) removeIfMatch(client *Client) {
	h.mu.Lock()
	if current, ok := h.clients[client.Uuid]; ok && current == client {
		delete(h.clients, client.Uuid)
	}
	h.mu.Unlock()
}

func runClientLifecycle(hub *clientHub, login, logout <-chan *Client) {
	const welcome = "欢迎来到 xiaotao talk"
	for {
		select {
		case client := <-login:
			hub.add(client)
			zlog.Debug(fmt.Sprintf("%s，用户 %s", welcome, client.Uuid))
			if err := client.Conn.WriteMessage(websocket.TextMessage, []byte(welcome)); err != nil {
				zlog.Error(err.Error())
			}
		case client := <-logout:
			hub.removeIfMatch(client)
			zlog.Info(fmt.Sprintf("用户%s退出登录", client.Uuid))
		}
	}
}
