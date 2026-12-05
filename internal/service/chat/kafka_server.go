package chat

import (
	"context"
	"fmt"

	"xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/zlog"
)

// KafkaServer only owns consumption; both transports share the online hub.
type KafkaServer struct{}

var KafkaChatServer = &KafkaServer{}

func (*KafkaServer) Start() {
	ctx := context.Background()
	for {
		message, err := kafka.KafkaService.ChatReader.ReadMessage(ctx)
		if err != nil {
			zlog.Error(err.Error())
			continue
		}
		if err := safeProcessChatMessage(message.Value, onlineClients); err != nil {
			zlog.Error(fmt.Sprintf("Kafka message processing failed (partition=%d offset=%d): %v", message.Partition, message.Offset, err))
		}
	}
}
