package chat

import (
	"context"
	"encoding/json"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/model"
	myKafka "xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/zlog"
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/segmentio/kafka-go"
	"xiaotao-talk/internal/config"
)

type MessageBack struct {
	Message []byte
	Uuid    string
}

type Client struct {
	Conn      *websocket.Conn
	Uuid      string
	Mode      string
	SendBack  chan *MessageBack // 给前端
	Done      chan struct{}
	closeOnce sync.Once
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  2048,
	WriteBufferSize: 2048,
	// 检查连接的Origin头
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var ctx = context.Background()

// Read 读取 WebSocket 消息并写入 Kafka。
func (c *Client) Read() {
	zlog.Info("ws read goroutine start")
	defer func() {
		if c.Mode == "channel" {
			ChatServer.RemoveClientIfMatch(c)
		} else {
			KafkaChatServer.RemoveClientIfMatch(c)
		}
		c.Close()
	}()
	for {
		// 阻塞有一定隐患，因为下面要处理缓冲的逻辑，但是可以先不做优化，问题不大
		_, jsonMessage, err := c.Conn.ReadMessage() // 阻塞状态
		if err != nil {
			zlog.Error(err.Error())
			return // 直接断开websocket
		} else {
			var message = request.ChatMessageRequest{}
			if err := json.Unmarshal(jsonMessage, &message); err != nil {
				zlog.Error(err.Error())
				continue
			}
			log.Println("接受到消息为: ", jsonMessage)
			if c.Mode == "channel" {
				ChatServer.SendMessageToTransmit(jsonMessage)
			} else {
				messageKey := message.SessionId
				if messageKey == "" {
					messageKey = message.ReceiveId
				}
				if err := myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
					Key:   []byte(messageKey),
					Value: jsonMessage,
				}); err != nil {
					zlog.Error(err.Error())
					continue
				}
			}
			zlog.Info("已发送消息：" + string(jsonMessage))
		}
	}
}

// 从send通道读取消息发送给websocket
func (c *Client) Write() {
	zlog.Info("ws write goroutine start")
	for {
		var messageBack *MessageBack
		select {
		case <-c.Done:
			return
		case messageBack = <-c.SendBack:
		}
		// 通过 WebSocket 发送消息
		err := c.Conn.WriteMessage(websocket.TextMessage, messageBack.Message)
		if err != nil {
			zlog.Error(err.Error())
			return // 直接断开websocket
		}
		// 说明顺利发送，修改状态为已发送
		if res := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", messageBack.Uuid).Update("status", message_status_enum.Sent); res.Error != nil {
			zlog.Error(res.Error.Error())
		}
	}
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.Done)
		if err := c.Conn.Close(); err != nil {
			zlog.Error(err.Error())
		}
	})
}

func (c *Client) Send(message *MessageBack) {
	select {
	case <-c.Done:
		return
	case c.SendBack <- message:
		return
	}
}

// NewClientInit 当接受到前端有登录消息时，会调用该函数
func NewClientInit(c *gin.Context, clientId string) {
	mode := config.GetConfig().KafkaConfig.MessageMode
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	client := &Client{
		Conn:     conn,
		Uuid:     clientId,
		Mode:     mode,
		SendBack: make(chan *MessageBack, constants.CHANNEL_SIZE),
		Done:     make(chan struct{}),
	}
	if mode == "channel" {
		ChatServer.SendClientToLogin(client)
	} else {
		KafkaChatServer.SendClientToLogin(client)
	}
	go client.Read()
	go client.Write()
	zlog.Info("ws连接成功")
}

// ClientLogout 当接受到前端有登出消息时，会调用该函数
func ClientLogout(clientId string) (string, int) {
	mode := config.GetConfig().KafkaConfig.MessageMode
	var client *Client
	if mode == "channel" {
		client = ChatServer.GetClient(clientId)
	} else {
		client = KafkaChatServer.GetClient(clientId)
	}
	if client != nil {
		if mode == "channel" {
			ChatServer.SendClientToLogout(client)
		} else {
			KafkaChatServer.SendClientToLogout(client)
		}
		client.Close()
	}
	return "退出成功", 0
}
