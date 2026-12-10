package chat

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/model"
	myKafka "xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/zlog"
)

type MessageBack struct {
	Message []byte
	Uuid    string
}

type Client struct {
	Conn      *websocket.Conn
	Uuid      string
	Mode      string
	SendBack  chan *MessageBack
	Done      chan struct{}
	closeOnce sync.Once
	claims    *auth.Claims
	sessions  *auth.Manager
}

var upgrader = websocket.Upgrader{ReadBufferSize: 2048, WriteBufferSize: 2048}

const (
	pingPeriod = 20 * time.Second
	pongWait   = 45 * time.Second
	writeWait  = 5 * time.Second
)

func (c *Client) Read() {
	defer c.Close()
	c.Conn.SetReadLimit(64 << 10)
	_ = c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error { return c.Conn.SetReadDeadline(time.Now().Add(pongWait)) })
	for {
		kind, data, err := c.Conn.ReadMessage()
		if err != nil {
			return
		}
		if kind != websocket.TextMessage {
			continue
		}
		var input request.ChatMessageRequest
		if json.Unmarshal(data, &input) != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		valid := c.sessions.Check(ctx, c.claims) == nil
		if valid {
			c.receive(ctx, input)
		}
		cancel()
		if !valid {
			c.closeAuth()
			return
		}
	}
}

func (c *Client) receive(ctx context.Context, input request.ChatMessageRequest) {
	actor, err := access.User(ctx, c.Uuid)
	if err != nil {
		c.Close()
		return
	}
	if input.SendId != "" && input.SendId != actor.Uuid {
		return
	}
	if input.ReceiveId == "" || access.Session(ctx, actor.Uuid, input.SessionId, input.ReceiveId) != nil ||
		access.Conversation(ctx, actor.Uuid, input.ReceiveId) != nil {
		return
	}
	// Strip internal-only control fields from untrusted client WebSocket frames.
	input.Action = ""
	input.MessageUuid = ""
	input.UpdatedSeq = 0
	input.SendId, input.SendName, input.SendAvatar = actor.Uuid, actor.Nickname, actor.Avatar
	input.ClientMsgId = strings.TrimSpace(input.ClientMsgId)
	if input.ClientMsgId == "" && (input.Type == message_type_enum.Text || input.Type == message_type_enum.Voice || input.Type == message_type_enum.File || input.Type == message_type_enum.Image) {
		// Assign an ingress client_msg_id for legacy clients so Kafka redelivery
		// after consumer restarts still hits (send_id, client_msg_id) idempotency.
		input.ClientMsgId = newClientMsgID()
	}
	conversationKey := model.ConversationKey(input.SendId, input.ReceiveId)
	transport := "kafka"
	if c.Mode == "channel" {
		transport = "channel"
	}
	baseFields := []zap.Field{
		zap.String("transport", transport),
		zap.String("send_id", input.SendId),
		zap.String("receive_id", input.ReceiveId),
		zap.String("session_id", input.SessionId),
		zap.String("conversation_key", conversationKey),
		zap.String("client_msg_id", input.ClientMsgId),
		zap.Int8("msg_type", input.Type),
	}
	if err := validateChatMessageInput(input); err != nil {
		zlog.Warn("chat message rejected before enqueue", append([]zap.Field{
			zap.String("event", "chat_msg_rejected"),
			zap.Error(err),
		}, baseFields...)...)
		return
	}
	zlog.Info("chat message received at gateway", append([]zap.Field{zap.String("event", "chat_msg_received")}, baseFields...)...)

	data, err := json.Marshal(input)
	if err != nil {
		zlog.Error("chat message encode failed at gateway", append([]zap.Field{
			zap.String("event", "chat_msg_publish_failed"),
			zap.Error(err),
		}, baseFields...)...)
		return
	}
	if c.Mode == "channel" {
		select {
		case ChatServer.Transmit <- channelMessage{data: data}:
			zlog.Info("chat message enqueued to channel transport", append([]zap.Field{zap.String("event", "chat_msg_published")}, baseFields...)...)
		case <-ctx.Done():
			zlog.Warn("chat message channel enqueue timed out", append([]zap.Field{
				zap.String("event", "chat_msg_publish_failed"),
				zap.Error(ctx.Err()),
			}, baseFields...)...)
		case <-c.Done:
			zlog.Warn("chat message dropped because client closed before channel enqueue", append([]zap.Field{
				zap.String("event", "chat_msg_publish_failed"),
			}, baseFields...)...)
		}
		return
	}
	if err := myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
		Key: []byte(conversationKey), Value: data,
	}); err != nil {
		zlog.Warn("chat message kafka publish failed", append([]zap.Field{
			zap.String("event", "chat_msg_publish_failed"),
			zap.Error(err),
		}, baseFields...)...)
		return
	}
	zlog.Info("chat message published to kafka", append([]zap.Field{zap.String("event", "chat_msg_published")}, baseFields...)...)
}

func (c *Client) Write() {
	defer c.Close()
	ping := time.NewTicker(pingPeriod)
	defer ping.Stop()
	expiry := time.NewTimer(time.Until(c.claims.ExpiresAt.Time))
	defer expiry.Stop()
	for {
		select {
		case <-c.Done:
			return
		case <-expiry.C:
			c.closeAuth()
			return
		case <-ping.C:
			if !c.sessionActive() {
				c.closeAuth()
				return
			}
			if c.Conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)) != nil {
				return
			}
		case outbound := <-c.SendBack:
			if !c.sessionActive() {
				c.closeAuth()
				return
			}
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.TextMessage, outbound.Message); err != nil {
				return
			}
			// Message status (Saved) is recorded when persisted to MySQL, not on
			// best-effort WebSocket frame write.
		}
	}
}

func (c *Client) sessionActive() bool {
	ctx, cancel := context.WithTimeout(context.Background(), writeWait)
	defer cancel()
	return c.sessions.Check(ctx, c.claims) == nil
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		onlineClients.removeIfMatch(c)
		close(c.Done)
		_ = c.Conn.Close()
	})
}

func (c *Client) closeAuth() {
	_ = c.Conn.WriteControl(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "login expired"), time.Now().Add(time.Second))
	c.Close()
}

func (c *Client) Send(message *MessageBack) bool {
	select {
	case <-c.Done:
		return false
	case c.SendBack <- message:
		return true
	default:
		c.Close()
		return false
	}
}

// Register only after the caller has authenticated the handshake and origin.
func NewClientInit(c *gin.Context, claims *auth.Claims, sessions *auth.Manager) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	client := &Client{
		Conn: conn, Uuid: claims.Subject, Mode: config.GetConfig().KafkaConfig.MessageMode,
		SendBack: make(chan *MessageBack, constants.CHANNEL_SIZE), Done: make(chan struct{}),
		claims: claims, sessions: sessions,
	}
	// Close the race between session revocation and the handshake.
	if !client.sessionActive() {
		client.closeAuth()
		return
	}
	onlineClients.add(client)
	if !client.sessionActive() {
		client.closeAuth()
		return
	}
	go client.Read()
	go client.Write()
}

func CloseSession(userID, sessionID string) {
	if client := onlineClients.GetClient(userID); client != nil && (sessionID == "" || client.claims.ID == sessionID) {
		client.closeAuth()
	}
}

func CloseOtherSession(userID, sessionID string) {
	if client := onlineClients.GetClient(userID); client != nil && client.claims.ID != sessionID && !client.sessionActive() {
		client.closeAuth()
	}
}

// publishRecallNotice waits for Kafka to acknowledge the write or for the
// in-memory consumer to process it, so merely entering a volatile queue does
// not retire the durable notice.
func publishRecallNotice(ctx context.Context, notice model.RecallNotice) error {
	envelope := request.ChatMessageRequest{
		Action:      "recall_broadcast",
		MessageUuid: notice.MessageUUID,
		UpdatedSeq:  notice.UpdatedSeq,
		SendId:      notice.SendID,
		ReceiveId:   notice.ReceiveID,
	}
	data, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	if config.GetConfig().KafkaConfig.MessageMode == "channel" {
		result := make(chan error, 1)
		select {
		case ChatServer.Transmit <- channelMessage{data: data, result: result}:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case err := <-result:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	convKey := model.ConversationKey(notice.SendID, notice.ReceiveID)
	return myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(convKey),
		Value: data,
	})
}
