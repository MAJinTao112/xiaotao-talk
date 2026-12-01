package chat

import (
	"fmt"

	"xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/zlog"
)

// KafkaServer is the Kafka transport. It only owns Kafka consumption and
// online-client lifecycle; message business rules live in message_processor.go.
type KafkaServer struct {
	hub    *clientHub
	Login  chan *Client
	Logout chan *Client
}

var KafkaChatServer = &KafkaServer{
	hub:    newClientHub(),
	Login:  make(chan *Client),
	Logout: make(chan *Client),
}

func (k *KafkaServer) Start() {
	go k.consume()
	runClientLifecycle(k.hub, k.Login, k.Logout)
}

func (k *KafkaServer) consume() {
	for {
		message, err := kafka.KafkaService.ChatReader.ReadMessage(ctx)
		if err != nil {
			zlog.Error(err.Error())
			continue
		}
		if err := safeProcessChatMessage(message.Value, k); err != nil {
			zlog.Error(fmt.Sprintf("Kafka message processing failed (partition=%d offset=%d): %v", message.Partition, message.Offset, err))
		}
	}
}

func (k *KafkaServer) SendClientToLogin(client *Client)   { k.Login <- client }
func (k *KafkaServer) SendClientToLogout(client *Client)  { k.Logout <- client }
func (k *KafkaServer) GetClient(uuid string) *Client      { return k.hub.get(uuid) }
func (k *KafkaServer) RemoveClientIfMatch(client *Client) { k.hub.removeIfMatch(client) }
