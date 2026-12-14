package chat

import (
	"context"
	"go.uber.org/zap"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/zlog"
)

// Server is the in-memory Channel transport. Business message processing is
// shared with KafkaServer through processChatMessage.
type Server struct {
	Transmit chan channelMessage
}

type channelMessage struct {
	data   []byte
	result chan error
}

var ChatServer = &Server{
	Transmit: make(chan channelMessage, constants.CHANNEL_SIZE),
}

func (s *Server) Start(ctx context.Context) {
	for {
		var job channelMessage
		select {
		case <-ctx.Done():
			return
		case job = <-s.Transmit:
		}
		outcome, err := safeProcessChatMessage(job.data, onlineClients)
		if job.result != nil {
			job.result <- err
		}
		if err != nil {
			event := "chat_msg_channel_failed"
			msg := "Channel message processing failed"
			if isPermanentMessageError(err) {
				event = "chat_msg_permanent_failed"
				msg = "Channel message permanently unrecoverable, dropped with failure record"
			}
			zlog.Error(msg,
				zap.String("event", event),
				zap.String("send_id", outcome.SendID),
				zap.String("receive_id", outcome.ReceiveID),
				zap.String("session_id", outcome.SessionID),
				zap.String("conversation_key", outcome.ConversationKey),
				zap.String("client_msg_id", outcome.ClientMsgID),
				zap.Error(err),
			)
		}
	}
}
