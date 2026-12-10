package gorm

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	myredis "xiaotao-talk/internal/service/redis"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/zlog"
)

type messageService struct {
}

var MessageService = new(messageService)

const (
	defaultCatchupLimit = 200
	maxCatchupLimit     = 500
	recallWindow        = 180 * time.Second
)

func normalizeCatchupLimit(afterSeq int64, limit int) int {
	if limit <= 0 {
		if afterSeq > 0 {
			return defaultCatchupLimit
		}
		return 0
	}
	if limit > maxCatchupLimit {
		return maxCatchupLimit
	}
	return limit
}

func toPrivateMessageRespond(message model.Message) respond.GetMessageListRespond {
	rsp := respond.GetMessageListRespond{
		Uuid:        message.Uuid,
		ClientMsgId: message.ClientMsgIDValue(),
		Seq:         message.Seq,
		UpdatedSeq:  message.UpdatedSeq,
		Status:      message.Status,
		SendId:      message.SendId,
		SendName:    message.SendName,
		SendAvatar:  message.SendAvatar,
		ReceiveId:   message.ReceiveId,
		Content:     message.Content,
		Url:         message.Url,
		Type:        message.Type,
		FileType:    message.FileType,
		FileName:    message.FileName,
		FileSize:    message.FileSize,
		CreatedAt:   message.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if message.Status == message_status_enum.Recalled {
		rsp.Content = ""
		rsp.Url = ""
		rsp.FileType = ""
		rsp.FileName = ""
		rsp.FileSize = ""
	}
	return rsp
}

func toGroupMessageRespond(message model.Message) respond.GetGroupMessageListRespond {
	rsp := respond.GetGroupMessageListRespond{
		Uuid:        message.Uuid,
		ClientMsgId: message.ClientMsgIDValue(),
		Seq:         message.Seq,
		UpdatedSeq:  message.UpdatedSeq,
		Status:      message.Status,
		SendId:      message.SendId,
		SendName:    message.SendName,
		SendAvatar:  message.SendAvatar,
		ReceiveId:   message.ReceiveId,
		Content:     message.Content,
		Url:         message.Url,
		Type:        message.Type,
		FileType:    message.FileType,
		FileName:    message.FileName,
		FileSize:    message.FileSize,
		CreatedAt:   message.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if message.Status == message_status_enum.Recalled {
		rsp.Content = ""
		rsp.Url = ""
		rsp.FileType = ""
		rsp.FileName = ""
		rsp.FileSize = ""
	}
	return rsp
}

// GetMessageList 获取私聊记录；传入 afterSeq > 0 时按 updated_seq 增量补拉新消息与撤回变更。
func (m *messageService) GetMessageList(userOneId, userTwoId string, afterSeq int64, limit int) (string, []respond.GetMessageListRespond, int) {
	effectiveLimit := normalizeCatchupLimit(afterSeq, limit)
	if afterSeq <= 0 && effectiveLimit == 0 {
		rspString, err := myredis.GetKeyNilIsErr("message_list_" + userOneId + "_" + userTwoId)
		if err == nil {
			var rsp []respond.GetMessageListRespond
			if err := json.Unmarshal([]byte(rspString), &rsp); err == nil && privateCacheHasMetadata(rsp) {
				return "获取聊天记录成功", sanitizeCachedPrivateList(rsp), 0
			}
		} else if !errors.Is(err, redis.Nil) {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
	}

	convKey := model.ConversationKey(userOneId, userTwoId)
	query := dao.GormDB.Where("conversation_key = ?", convKey)
	if afterSeq > 0 {
		query = query.Where("updated_seq > ?", afterSeq).Order("updated_seq ASC, id ASC")
	} else {
		if effectiveLimit > 0 {
			query = query.Where("seq > 0")
		}
		query = query.Order("seq ASC, id ASC")
	}
	if effectiveLimit > 0 {
		query = query.Limit(effectiveLimit)
	}

	var messageList []model.Message
	if res := query.Find(&messageList); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	rspList := make([]respond.GetMessageListRespond, 0, len(messageList))
	for _, message := range messageList {
		rspList = append(rspList, toPrivateMessageRespond(message))
	}
	return "获取聊天记录成功", rspList, 0
}

// GetGroupMessageList 获取群聊记录；传入 afterSeq > 0 时按 updated_seq 增量补拉新消息与撤回变更。
func (m *messageService) GetGroupMessageList(groupId string, afterSeq int64, limit int) (string, []respond.GetGroupMessageListRespond, int) {
	effectiveLimit := normalizeCatchupLimit(afterSeq, limit)
	if afterSeq <= 0 && effectiveLimit == 0 {
		rspString, err := myredis.GetKeyNilIsErr("group_messagelist_" + groupId)
		if err == nil {
			var rsp []respond.GetGroupMessageListRespond
			if err := json.Unmarshal([]byte(rspString), &rsp); err == nil && groupCacheHasMetadata(rsp) {
				return "获取聊天记录成功", sanitizeCachedGroupList(rsp), 0
			}
		} else if !errors.Is(err, redis.Nil) {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
	}

	convKey := model.ConversationKey("", groupId)
	query := dao.GormDB.Where("conversation_key = ?", convKey)
	if afterSeq > 0 {
		query = query.Where("updated_seq > ?", afterSeq).Order("updated_seq ASC, id ASC")
	} else {
		if effectiveLimit > 0 {
			query = query.Where("seq > 0")
		}
		query = query.Order("seq ASC, id ASC")
	}
	if effectiveLimit > 0 {
		query = query.Limit(effectiveLimit)
	}

	var messageList []model.Message
	if res := query.Find(&messageList); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	rspList := make([]respond.GetGroupMessageListRespond, 0, len(messageList))
	for _, message := range messageList {
		rspList = append(rspList, toGroupMessageRespond(message))
	}
	return "获取聊天记录成功", rspList, 0
}

func sanitizeCachedPrivateList(items []respond.GetMessageListRespond) []respond.GetMessageListRespond {
	for i := range items {
		if items[i].Status == message_status_enum.Recalled {
			items[i].Content = ""
			items[i].Url = ""
			items[i].FileType = ""
			items[i].FileName = ""
			items[i].FileSize = ""
		}
	}
	return items
}

func sanitizeCachedGroupList(items []respond.GetGroupMessageListRespond) []respond.GetGroupMessageListRespond {
	for i := range items {
		if items[i].Status == message_status_enum.Recalled {
			items[i].Content = ""
			items[i].Url = ""
			items[i].FileType = ""
			items[i].FileName = ""
			items[i].FileSize = ""
		}
	}
	return items
}

func privateCacheHasMetadata(items []respond.GetMessageListRespond) bool {
	for _, item := range items {
		if item.Uuid == "" {
			return false
		}
	}
	return true
}

func groupCacheHasMetadata(items []respond.GetGroupMessageListRespond) bool {
	for _, item := range items {
		if item.Uuid == "" {
			return false
		}
	}
	return true
}

func canRecallWithinWindow(sentAt, now time.Time) bool {
	elapsed := now.Sub(sentAt)
	return elapsed < recallWindow
}

// RecallMessage recalls an own text or image message within 180 seconds of server
// send time, preserving its uuid and seq while updating status and redacting payload.
func (m *messageService) RecallMessage(actorId, messageUuid string) (string, *respond.GetMessageListRespond, int) {
	messageUuid = strings.TrimSpace(messageUuid)
	if actorId == "" || messageUuid == "" {
		return "消息ID不能为空", nil, -2
	}

	var updated model.Message
	var code int
	var errMsg string

	err := dao.GormDB.Transaction(func(tx *gorm.DB) error {
		var msg model.Message
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", messageUuid).First(&msg).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				code = -4
				errMsg = "消息不存在"
				return nil
			}
			return err
		}
		if msg.SendId != actorId {
			code = -3
			errMsg = "只能撤回自己发送的消息"
			return nil
		}
		if msg.Type != message_type_enum.Text && msg.Type != message_type_enum.Image {
			code = -2
			errMsg = "仅支持撤回文本和图片消息"
			return nil
		}
		// Idempotent repeat recall: return existing recalled record without creating
		// a new row or advancing conversation_sequence again.
		if msg.Status == message_status_enum.Recalled {
			updated = msg
			return nil
		}

		sentAt := msg.CreatedAt
		if msg.SendAt.Valid {
			sentAt = msg.SendAt.Time
		}
		now := time.Now()
		if !canRecallWithinWindow(sentAt, now) {
			code = -2
			errMsg = "发送已满3分钟，无法撤回"
			return nil
		}

		convKey := msg.ConversationKey
		if convKey == "" {
			convKey = model.ConversationKey(msg.SendId, msg.ReceiveId)
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&model.ConversationSequence{ConversationKey: convKey, LastSeq: msg.Seq}).Error; err != nil {
			return err
		}
		var seqRow model.ConversationSequence
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("conversation_key = ?", convKey).First(&seqRow).Error; err != nil {
			return err
		}
		nextUpdatedSeq := seqRow.LastSeq + 1
		if err := tx.Model(&model.ConversationSequence{}).
			Where("conversation_key = ?", convKey).
			Update("last_seq", nextUpdatedSeq).Error; err != nil {
			return err
		}

		if strings.HasPrefix(msg.Url, "/message/image/") {
			imageKey := strings.TrimPrefix(msg.Url, "/message/image/")
			if err := tx.Model(&model.ChatImage{}).
				Where("image_key = ?", imageKey).
				Update("is_recalled", true).Error; err != nil {
				return err
			}
		}

		recalledAt := sql.NullTime{Time: now, Valid: true}
		if err := tx.Model(&model.Message{}).
			Where("id = ?", msg.Id).
			Updates(map[string]any{
				"conversation_key": convKey,
				"status":           message_status_enum.Recalled,
				"updated_seq":      nextUpdatedSeq,
				"recalled_at":      recalledAt,
				"content":          "",
				"url":              "",
				"file_name":        "",
				"file_type":        "",
				"file_size":        "0B",
			}).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.RecallNotice{
			MessageUUID: msg.Uuid, UpdatedSeq: nextUpdatedSeq,
			SendID: msg.SendId, ReceiveID: msg.ReceiveId, NextAttemptAt: now,
		}).Error; err != nil {
			return err
		}

		msg.ConversationKey = convKey
		msg.Status = message_status_enum.Recalled
		msg.UpdatedSeq = nextUpdatedSeq
		msg.RecalledAt = recalledAt
		msg.Content = ""
		msg.Url = ""
		msg.FileName = ""
		msg.FileType = ""
		msg.FileSize = "0B"
		updated = msg
		return nil
	})
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	if code != 0 {
		return errMsg, nil, code
	}

	invalidateConversationMessageCache(updated.SendId, updated.ReceiveId)
	rsp := toPrivateMessageRespond(updated)
	return "消息已撤回", &rsp, 0
}

func invalidateConversationMessageCache(sendId, receiveId string) {
	if strings.HasPrefix(receiveId, "G") {
		if err := myredis.DelKeysWithPattern("group_messagelist_" + receiveId); err != nil {
			zlog.Error(err.Error())
		}
		return
	}
	for _, key := range []string{
		"message_list_" + sendId + "_" + receiveId,
		"message_list_" + receiveId + "_" + sendId,
	} {
		if err := myredis.DelKeysWithPattern(key); err != nil {
			zlog.Error(err.Error())
		}
	}
}

// UploadChatImage validates and stores a chat image outside public static mounts
// and binds it to the target conversation for permission-checked retrieval.
func (m *messageService) UploadChatImage(c *gin.Context, uploaderId, receiveId string) (string, map[string]any, int) {
	saved, err := readAndSaveValidatedImage(c, "chat", "CI")
	if err != nil {
		if errors.Is(err, ErrImageRequired) || errors.Is(err, ErrImageTooLarge) || errors.Is(err, ErrImageBadFormat) {
			return err.Error(), nil, -2
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	convKey := model.ConversationKey(uploaderId, receiveId)
	record := model.ChatImage{
		ImageKey:        saved.Key,
		UploaderId:      uploaderId,
		ReceiveId:       receiveId,
		ConversationKey: convKey,
		FilePath:        saved.RelPath,
		ContentType:     saved.ContentType,
		FileName:        saved.OrigName,
		FileSize:        saved.Size,
		CreatedAt:       time.Now(),
	}
	if err := dao.GormDB.Create(&record).Error; err != nil {
		_ = os.Remove(saved.AbsPath)
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	urlPath := "/message/image/" + saved.Key
	return "图片上传成功", map[string]any{
		"image_key": saved.Key,
		"url":       urlPath,
		"file_name": saved.OrigName,
		"file_size": formatHumanBytes(saved.Size),
		"file_type": saved.Ext,
	}, 0
}

// ServeChatImage enforces conversation viewing permission and recall status
// before streaming a chat image to the authenticated requester.
func (m *messageService) ServeChatImage(c *gin.Context, actorId, imageKey string) {
	imageKey = strings.TrimSpace(imageKey)
	if actorId == "" || imageKey == "" {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
		return
	}

	var img model.ChatImage
	if err := dao.GormDB.Where("image_key = ?", imageKey).First(&img).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
			return
		}
		zlog.Error(err.Error())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": constants.SYSTEM_ERROR})
		return
	}

	if img.IsRecalled {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片已撤回"})
		return
	}

	// Verify conversation access:
	// - Group chat: requester must currently be an active member of the active group.
	// - Private chat: requester must be one of the two conversation participants.
	if strings.HasPrefix(img.ReceiveId, "G") {
		if err := access.Group(c.Request.Context(), actorId, img.ReceiveId, access.GroupMember); err != nil {
			if errors.Is(err, access.ErrForbidden) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "没有访问该会话图片的权限"})
				return
			}
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": constants.SYSTEM_ERROR})
			return
		}
	} else {
		if actorId != img.UploaderId && actorId != img.ReceiveId {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "没有访问该会话图片的权限"})
			return
		}
	}

	// Non-uploaders may only read images that belong to an active persisted message
	// in this conversation.
	if actorId != img.UploaderId {
		imageURL := "/message/image/" + img.ImageKey
		var activeCount int64
		if err := dao.GormDB.Model(&model.Message{}).
			Where("conversation_key = ? AND url = ? AND status = ?", img.ConversationKey, imageURL, message_status_enum.Saved).
			Count(&activeCount).Error; err != nil {
			zlog.Error(err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": constants.SYSTEM_ERROR})
			return
		}
		if activeCount == 0 {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在或已撤回"})
			return
		}
	}

	absPath, err := resolveProtectedMediaPath(img.FilePath)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
		return
	}
	if _, err := os.Stat(absPath); err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
		return
	}

	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", img.ContentType)
	c.File(absPath)
}

// UploadAvatar 上传头像
func (m *messageService) UploadAvatar(c *gin.Context) (string, int) {
	if err := c.Request.ParseMultipartForm(constants.FILE_MAX_SIZE); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	mForm := c.Request.MultipartForm
	for key := range mForm.File {
		file, fileHeader, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		defer file.Close()
		zlog.Info(fmt.Sprintf("文件名：%s，文件大小：%d", fileHeader.Filename, fileHeader.Size))
		// 原来Filename应该是213451545.xxx，将Filename修改为avatar_ownerId.xxx
		ext := filepath.Ext(fileHeader.Filename)
		zlog.Info(ext)
		localFileName := config.GetConfig().StaticAvatarPath + "/" + fileHeader.Filename
		out, err := os.Create(localFileName)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		defer out.Close()
		if _, err := io.Copy(out, file); err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		zlog.Info("完成文件上传")
	}
	return "上传成功", 0
}

// UploadFile 上传文件
func (m *messageService) UploadFile(c *gin.Context) (string, int) {
	if err := c.Request.ParseMultipartForm(constants.FILE_MAX_SIZE); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	mForm := c.Request.MultipartForm
	for key := range mForm.File {
		file, fileHeader, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		defer file.Close()
		zlog.Info(fmt.Sprintf("文件名：%s，文件大小：%d", fileHeader.Filename, fileHeader.Size))
		// 原来Filename应该是213451545.xxx，将Filename修改为avatar_ownerId.xxx
		ext := filepath.Ext(fileHeader.Filename)
		zlog.Info(ext)
		localFileName := config.GetConfig().StaticFilePath + "/" + fileHeader.Filename
		out, err := os.Create(localFileName)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		defer out.Close()
		if _, err := io.Copy(out, file); err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		zlog.Info("完成文件上传")
	}
	return "上传成功", 0
}
