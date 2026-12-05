package chat

import "sync"

type clientDirectory interface {
	GetClient(uuid string) *Client
}

type clientHub struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

var onlineClients = &clientHub{clients: make(map[string]*Client)}

func (h *clientHub) add(client *Client) {
	h.mu.Lock()
	previous := h.clients[client.Uuid]
	h.clients[client.Uuid] = client
	h.mu.Unlock()
	if previous != nil && previous != client {
		previous.Close()
	}
}

func (h *clientHub) GetClient(uuid string) *Client {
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
