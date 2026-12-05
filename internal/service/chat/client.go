package chat

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/segmentio/kafka-go"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/model"
	myKafka "xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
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
	input.SendId, input.SendName, input.SendAvatar = actor.Uuid, actor.Nickname, actor.Avatar
	data, err := json.Marshal(input)
	if err != nil {
		return
	}
	if c.Mode == "channel" {
		select {
		case ChatServer.Transmit <- data:
		case <-ctx.Done():
		case <-c.Done:
		}
		return
	}
	if err := myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
		Key: []byte(input.SessionId), Value: data,
	}); err != nil {
		zlog.Warn("could not publish chat message")
	}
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
			if err := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", outbound.Uuid).
				Update("status", message_status_enum.Sent).Error; err != nil {
				zlog.Warn("could not update message send status")
			}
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

func (c *Client) Send(message *MessageBack) {
	select {
	case <-c.Done:
	case c.SendBack <- message:
	default:
		c.Close()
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
