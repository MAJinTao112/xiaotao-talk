package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	myredis "xiaotao-talk/internal/service/redis"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/util/random"
	"xiaotao-talk/pkg/zlog"
)

func safeProcessChatMessage(data []byte, clients clientDirectory) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic while processing message: %v", recovered)
		}
	}()
	return processChatMessage(data, clients)
}

func processChatMessage(data []byte, clients clientDirectory) error {
	var input request.ChatMessageRequest
	if err := json.Unmarshal(data, &input); err != nil {
		return fmt.Errorf("decode message: %w", err)
	}
	if input.SendId == "" || input.ReceiveId == "" || input.SessionId == "" {
		return errors.New("session_id, send_id and receive_id are required")
	}

	switch input.Type {
	case message_type_enum.Text, message_type_enum.Voice, message_type_enum.File:
		return processStoredMessage(input, clients)
	case message_type_enum.AudioOrVideo:
		return processAVMessage(input, clients)
	default:
		return fmt.Errorf("unsupported message type %d", input.Type)
	}
}

func processStoredMessage(input request.ChatMessageRequest, clients clientDirectory) error {
	if input.ReceiveId[0] != 'U' && input.ReceiveId[0] != 'G' {
		return fmt.Errorf("unknown receiver %q", input.ReceiveId)
	}
	message := buildStoredMessage(input)
	if err := dao.GormDB.Create(&message).Error; err != nil {
		return fmt.Errorf("persist message: %w", err)
	}

	switch message.ReceiveId[0] {
	case 'U':
		return deliverPrivateMessage(message, clients)
	case 'G':
		return deliverGroupMessage(message, clients)
	}
	return nil
}

func buildStoredMessage(input request.ChatMessageRequest) model.Message {
	message := model.Message{
		Uuid:       newMessageID(),
		SessionId:  input.SessionId,
		Type:       input.Type,
		Content:    input.Content,
		Url:        input.Url,
		SendId:     input.SendId,
		SendName:   input.SendName,
		SendAvatar: normalizePath(input.SendAvatar),
		ReceiveId:  input.ReceiveId,
		FileSize:   input.FileSize,
		FileType:   input.FileType,
		FileName:   input.FileName,
		Status:     message_status_enum.Unsent,
		CreatedAt:  time.Now(),
	}
	if input.Type == message_type_enum.Text {
		message.Url = ""
		message.FileSize = "0B"
		message.FileType = ""
		message.FileName = ""
	}
	return message
}

func deliverPrivateMessage(message model.Message, clients clientDirectory) error {
	response := respond.GetMessageListRespond{
		SendId:     message.SendId,
		SendName:   message.SendName,
		SendAvatar: message.SendAvatar,
		ReceiveId:  message.ReceiveId,
		Type:       message.Type,
		Content:    message.Content,
		Url:        message.Url,
		FileType:   message.FileType,
		FileName:   message.FileName,
		FileSize:   message.FileSize,
		CreatedAt:  formatMessageTime(message.CreatedAt),
	}
	if err := pushJSON(clients, message.Uuid, response, message.ReceiveId, message.SendId); err != nil {
		return err
	}

	keys := []string{
		"message_list_" + message.SendId + "_" + message.ReceiveId,
		"message_list_" + message.ReceiveId + "_" + message.SendId,
	}
	for _, key := range keys {
		if err := appendCacheIfPresent(key, response); err != nil {
			zlog.Error(err.Error())
		}
	}
	return nil
}

func deliverGroupMessage(message model.Message, clients clientDirectory) error {
	response := respond.GetGroupMessageListRespond{
		SendId:     message.SendId,
		SendName:   message.SendName,
		SendAvatar: message.SendAvatar,
		ReceiveId:  message.ReceiveId,
		Type:       message.Type,
		Content:    message.Content,
		Url:        message.Url,
		FileType:   message.FileType,
		FileName:   message.FileName,
		FileSize:   message.FileSize,
		CreatedAt:  formatMessageTime(message.CreatedAt),
	}

	var group model.GroupInfo
	if err := dao.GormDB.Where("uuid = ?", message.ReceiveId).First(&group).Error; err != nil {
		return fmt.Errorf("load group members: %w", err)
	}
	var members []string
	if err := json.Unmarshal(group.Members, &members); err != nil {
		return fmt.Errorf("decode group members: %w", err)
	}
	if err := pushJSON(clients, message.Uuid, response, members...); err != nil {
		return err
	}
	if err := appendCacheIfPresent("group_messagelist_"+message.ReceiveId, response); err != nil {
		zlog.Error(err.Error())
	}
	return nil
}

func processAVMessage(input request.ChatMessageRequest, clients clientDirectory) error {
	var avData request.AVData
	if err := json.Unmarshal([]byte(input.AVdata), &avData); err != nil {
		return fmt.Errorf("decode WebRTC signaling data: %w", err)
	}

	message := model.Message{
		Uuid:       newMessageID(),
		SessionId:  input.SessionId,
		Type:       input.Type,
		SendId:     input.SendId,
		SendName:   input.SendName,
		SendAvatar: normalizePath(input.SendAvatar),
		ReceiveId:  input.ReceiveId,
		Status:     message_status_enum.Unsent,
		CreatedAt:  time.Now(),
		AVdata:     input.AVdata,
	}
	if shouldPersistCallEvent(avData) {
		if err := dao.GormDB.Create(&message).Error; err != nil {
			return fmt.Errorf("persist call event: %w", err)
		}
	}
	if message.ReceiveId[0] != 'U' {
		return fmt.Errorf("WebRTC signaling only supports user receivers: %q", message.ReceiveId)
	}

	response := respond.AVMessageRespond{
		SendId:     message.SendId,
		SendName:   message.SendName,
		SendAvatar: message.SendAvatar,
		ReceiveId:  message.ReceiveId,
		Type:       message.Type,
		CreatedAt:  formatMessageTime(message.CreatedAt),
		AVdata:     message.AVdata,
	}
	return pushJSON(clients, message.Uuid, response, message.ReceiveId)
}

func shouldPersistCallEvent(data request.AVData) bool {
	if data.MessageId != "PROXY" {
		return false
	}
	switch data.Type {
	case "start_call", "receive_call", "reject_call":
		return true
	default:
		return false
	}
}

func pushJSON(clients clientDirectory, messageID string, payload interface{}, receiverIDs ...string) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode WebSocket response: %w", err)
	}
	message := &MessageBack{Message: data, Uuid: messageID}
	seen := make(map[string]struct{}, len(receiverIDs))
	for _, receiverID := range receiverIDs {
		if _, ok := seen[receiverID]; ok {
			continue
		}
		seen[receiverID] = struct{}{}
		if client := clients.GetClient(receiverID); client != nil {
			client.Send(message)
		}
	}
	return nil
}

func appendCacheIfPresent[T any](key string, value T) error {
	cached, err := myredis.GetKeyNilIsErr(key)
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read Redis cache %s: %w", key, err)
	}
	var values []T
	if err := json.Unmarshal([]byte(cached), &values); err != nil {
		return fmt.Errorf("decode Redis cache %s: %w", key, err)
	}
	values = append(values, value)
	encoded, err := json.Marshal(values)
	if err != nil {
		return fmt.Errorf("encode Redis cache %s: %w", key, err)
	}
	if err := myredis.SetKeyEx(key, string(encoded), time.Minute*constants.REDIS_TIMEOUT); err != nil {
		return fmt.Errorf("write Redis cache %s: %w", key, err)
	}
	return nil
}

func normalizePath(value string) string {
	if value == "" || value == "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png" {
		return value
	}
	if index := strings.Index(value, "/static/"); index >= 0 {
		return value[index:]
	}
	zlog.Warn("avatar path does not contain /static/: " + value)
	return value
}

func newMessageID() string {
	return fmt.Sprintf("M%s", random.GetNowAndLenRandomString(11))
}

func formatMessageTime(value time.Time) string {
	return value.Format("2006-01-02 15:04:05")
}
