package chat

import (
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/zlog"
)

// Server is the in-memory Channel transport. Business message processing is
// shared with KafkaServer through processChatMessage.
type Server struct {
	Transmit chan []byte
}

var ChatServer = &Server{
	Transmit: make(chan []byte, constants.CHANNEL_SIZE),
}

func (s *Server) Start() {
	for data := range s.Transmit {
		if err := safeProcessChatMessage(data, onlineClients); err != nil {
			zlog.Error("Channel message processing failed: " + err.Error())
		}
	}
}
