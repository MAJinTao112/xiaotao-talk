package chat

import (
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/zlog"
)

// Server is the in-memory Channel transport. Business message processing is
// shared with KafkaServer through processChatMessage.
type Server struct {
	hub      *clientHub
	Transmit chan []byte
	Login    chan *Client
	Logout   chan *Client
}

var ChatServer = &Server{
	hub:      newClientHub(),
	Transmit: make(chan []byte, constants.CHANNEL_SIZE),
	Login:    make(chan *Client),
	Logout:   make(chan *Client),
}

func (s *Server) Start() {
	go runClientLifecycle(s.hub, s.Login, s.Logout)
	for data := range s.Transmit {
		if err := safeProcessChatMessage(data, s); err != nil {
			zlog.Error("Channel message processing failed: " + err.Error())
		}
	}
}

func (s *Server) SendClientToLogin(client *Client)   { s.Login <- client }
func (s *Server) SendClientToLogout(client *Client)  { s.Logout <- client }
func (s *Server) SendMessageToTransmit(data []byte)  { s.Transmit <- data }
func (s *Server) GetClient(uuid string) *Client      { return s.hub.get(uuid) }
func (s *Server) RemoveClientIfMatch(client *Client) { s.hub.removeIfMatch(client) }
