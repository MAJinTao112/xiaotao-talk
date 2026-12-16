package chat

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-redis/redis/v8"
	"github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	myredis "xiaotao-talk/internal/service/redis"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/group_info/group_status_enum"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/util/random"
	"xiaotao-talk/pkg/zlog"
)

// permanentMessageError marks malformed payloads that can never succeed on retry.
type permanentMessageError struct {
	err error
}

func (e permanentMessageError) Error() string { return e.err.Error() }
func (e permanentMessageError) Unwrap() error { return e.err }

func isPermanentMessageError(err error) bool {
	var target permanentMessageError
	return errors.As(err, &target)
}

type messageStore interface {
	SaveIdempotent(message model.Message) (saved model.Message, duplicate bool, err error)
	LoadMessageByUUID(uuid string) (model.Message, error)
	LoadGroupMembers(groupID string) ([]string, error)
	EnsureRecipientSessions(message model.Message, groupMembers []string)
	SaveCallEvent(message model.Message) error
}

type messageCache interface {
	AppendPrivate(key string, value respond.GetMessageListRespond) error
	AppendGroup(key string, value respond.GetGroupMessageListRespond) error
}

var (
	defaultMessageStore messageStore = gormMessageStore{}
	defaultMessageCache messageCache = redisMessageCache{}
)

type gormMessageStore struct{}

func (gormMessageStore) SaveIdempotent(message model.Message) (model.Message, bool, error) {
	return saveMessageIdempotent(dao.GormDB, message)
}

func (gormMessageStore) LoadMessageByUUID(uuid string) (model.Message, error) {
	var msg model.Message
	if err := dao.GormDB.Where("uuid = ?", uuid).First(&msg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, permanentMessageError{err: fmt.Errorf("recalled message %q not found", uuid)}
		}
		return model.Message{}, err
	}
	return msg, nil
}

func (gormMessageStore) EnsureRecipientSessions(message model.Message, groupMembers []string) {
	ensureRecipientSessionsInDB(dao.GormDB, message, groupMembers)
}

func (gormMessageStore) LoadGroupMembers(groupID string) ([]string, error) {
	var group model.GroupInfo
	if err := dao.GormDB.Where("uuid = ?", groupID).First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Group was dismissed/deleted after the message entered the queue;
			// skip push rather than blocking the Kafka partition forever.
			zlog.Warn("group not found while delivering message: " + groupID)
			return nil, nil
		}
		return nil, fmt.Errorf("load group members: %w", err)
	}
	var members []string
	if err := json.Unmarshal(group.Members, &members); err != nil {
		return nil, permanentMessageError{err: fmt.Errorf("decode group members: %w", err)}
	}
	return members, nil
}

func (gormMessageStore) SaveCallEvent(message model.Message) error {
	if err := dao.GormDB.Create(&message).Error; err != nil {
		return fmt.Errorf("persist call event: %w", classifyPersistenceError(err))
	}
	return nil
}

type redisMessageCache struct{}

func (redisMessageCache) AppendPrivate(key string, value respond.GetMessageListRespond) error {
	return appendCacheIfPresent(key, value, func(item respond.GetMessageListRespond) string { return item.Uuid })
}

func (redisMessageCache) AppendGroup(key string, value respond.GetGroupMessageListRespond) error {
	return appendCacheIfPresent(key, value, func(item respond.GetGroupMessageListRespond) string { return item.Uuid })
}

func saveMessageIdempotent(db *gorm.DB, message model.Message) (model.Message, bool, error) {
	if message.ClientMsgId != nil {
		var existing model.Message
		err := db.Where("send_id = ? AND client_msg_id = ?", message.SendId, *message.ClientMsgId).First(&existing).Error
		if err == nil {
			return existing, true, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, false, fmt.Errorf("check idempotent message: %w", err)
		}
	}

	var saved model.Message
	var duplicate bool
	err := db.Transaction(func(tx *gorm.DB) error {
		if message.ClientMsgId != nil {
			var existing model.Message
			err := tx.Where("send_id = ? AND client_msg_id = ?", message.SendId, *message.ClientMsgId).First(&existing).Error
			if err == nil {
				saved = existing
				duplicate = true
				return nil
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("check idempotent message in tx: %w", err)
			}
		}

		if message.Type == message_type_enum.Image {
			imageKey := strings.TrimPrefix(message.Url, "/message/image/")
			var img model.ChatImage
			if err := tx.Where("image_key = ?", imageKey).First(&img).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return permanentMessageError{err: errors.New("referenced chat image does not exist")}
				}
				return err
			}
			if img.UploaderId != message.SendId || img.ConversationKey != message.ConversationKey || img.IsRecalled {
				return permanentMessageError{err: errors.New("referenced chat image is not authorized for this conversation")}
			}
		}
		if len(message.MentionIDs) != 0 {
			var err error
			message.MentionIDs, err = currentGroupMentions(tx, message)
			if err != nil {
				return err
			}
		}

		nextSeq, err := allocateNextSeq(tx, message.ConversationKey)
		if err != nil {
			return err
		}
		message.Seq = nextSeq
		message.UpdatedSeq = nextSeq
		message.Status = message_status_enum.Saved
		if !message.SendAt.Valid {
			message.SendAt = sql.NullTime{Time: message.CreatedAt, Valid: true}
		}
		if err := tx.Create(&message).Error; err != nil {
			return err
		}
		saved = message
		return nil
	})
	if err != nil {
		if message.ClientMsgId != nil && isDuplicateKeyError(err) {
			var existing model.Message
			if lookupErr := db.Where("send_id = ? AND client_msg_id = ?", message.SendId, *message.ClientMsgId).First(&existing).Error; lookupErr == nil {
				return existing, true, nil
			}
		}
		return model.Message{}, false, fmt.Errorf("persist message: %w", classifyPersistenceError(err))
	}
	return saved, duplicate, nil
}

func allocateNextSeq(tx *gorm.DB, conversationKey string) (int64, error) {
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&model.ConversationSequence{ConversationKey: conversationKey, LastSeq: 0}).Error; err != nil {
		return 0, fmt.Errorf("ensure conversation sequence: %w", err)
	}
	var seqRow model.ConversationSequence
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("conversation_key = ?", conversationKey).First(&seqRow).Error; err != nil {
		return 0, fmt.Errorf("lock conversation sequence: %w", err)
	}
	nextSeq := seqRow.LastSeq + 1
	if err := tx.Model(&model.ConversationSequence{}).
		Where("conversation_key = ?", conversationKey).
		Update("last_seq", nextSeq).Error; err != nil {
		return 0, fmt.Errorf("update conversation sequence: %w", err)
	}
	return nextSeq, nil
}

func isDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate entry")
}

// classifyPersistenceError wraps confirmed unrecoverable MySQL data/constraint
// errors in permanentMessageError while keeping connection, lock, timeout, and
// unknown server errors retryable.
func classifyPersistenceError(err error) error {
	if err == nil || isPermanentMessageError(err) {
		return err
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1048, // ER_BAD_NULL_ERROR: Column cannot be null
			1264, // ER_WARN_DATA_OUT_OF_RANGE: Out of range value for column
			1265, // WARN_DATA_TRUNCATED: Data truncated for column
			1292, // ER_TRUNCATED_WRONG_VALUE: Incorrect value
			1364, // ER_NO_DEFAULT_FOR_FIELD: Field doesn't have a default value
			1366, // ER_TRUNCATED_WRONG_VALUE_FOR_FIELD: Incorrect string value
			1406, // ER_DATA_TOO_LONG: Data too long for column
			1452, // ER_NO_REFERENCED_ROW_2: Foreign key constraint fails
			3140, // ER_INVALID_JSON_TEXT: Invalid JSON text
			3819: // ER_CHECK_CONSTRAINT_VIOLATED: Check constraint is violated
			return permanentMessageError{err: err}
		}
	}
	return err
}

const (
	maxIDRunes         = 20
	maxClientMsgRunes  = 64
	maxSendNameRunes   = 20
	maxPathRunes       = 255
	maxFileTypeRunes   = 10
	maxFileNameRunes   = 50
	maxFileSizeRunes   = 20
	maxTextContentSize = 65535
)

// validateChatMessageInput validates fields against schema constraints before
// enqueueing at the gateway and again before processing in consumers.
func validateChatMessageInput(input request.ChatMessageRequest) error {
	fields := []struct {
		name  string
		value string
	}{
		{"session_id", input.SessionId},
		{"client_msg_id", input.ClientMsgId},
		{"send_id", input.SendId},
		{"send_name", input.SendName},
		{"send_avatar", input.SendAvatar},
		{"receive_id", input.ReceiveId},
		{"content", input.Content},
		{"url", input.Url},
		{"file_type", input.FileType},
		{"file_name", input.FileName},
		{"file_size", input.FileSize},
		{"av_data", input.AVdata},
	}
	for _, f := range fields {
		if !utf8.ValidString(f.value) {
			return permanentMessageError{err: fmt.Errorf("field %s contains invalid UTF-8", f.name)}
		}
	}

	if input.SessionId == "" || input.SendId == "" || input.ReceiveId == "" {
		return permanentMessageError{err: errors.New("session_id, send_id and receive_id are required")}
	}
	if utf8.RuneCountInString(input.SessionId) > maxIDRunes {
		return permanentMessageError{err: fmt.Errorf("session_id exceeds %d characters", maxIDRunes)}
	}
	if utf8.RuneCountInString(input.SendId) > maxIDRunes {
		return permanentMessageError{err: fmt.Errorf("send_id exceeds %d characters", maxIDRunes)}
	}
	if utf8.RuneCountInString(input.ReceiveId) > maxIDRunes {
		return permanentMessageError{err: fmt.Errorf("receive_id exceeds %d characters", maxIDRunes)}
	}
	if input.ReceiveId[0] != 'U' && input.ReceiveId[0] != 'G' {
		return permanentMessageError{err: fmt.Errorf("unsupported receiver prefix in receive_id")}
	}
	if utf8.RuneCountInString(strings.TrimSpace(input.ClientMsgId)) > maxClientMsgRunes {
		return permanentMessageError{err: fmt.Errorf("client_msg_id exceeds %d characters", maxClientMsgRunes)}
	}
	if utf8.RuneCountInString(input.SendName) > maxSendNameRunes {
		return permanentMessageError{err: fmt.Errorf("send_name exceeds %d characters", maxSendNameRunes)}
	}
	if utf8.RuneCountInString(normalizePath(input.SendAvatar)) > maxPathRunes {
		return permanentMessageError{err: fmt.Errorf("send_avatar exceeds %d characters", maxPathRunes)}
	}

	switch input.Type {
	case message_type_enum.Text:
		if len(input.Content) > maxTextContentSize {
			return permanentMessageError{err: fmt.Errorf("content exceeds %d bytes", maxTextContentSize)}
		}
	case message_type_enum.Voice, message_type_enum.File:
		if len(input.Content) > maxTextContentSize {
			return permanentMessageError{err: fmt.Errorf("content exceeds %d bytes", maxTextContentSize)}
		}
		if utf8.RuneCountInString(input.Url) > maxPathRunes {
			return permanentMessageError{err: fmt.Errorf("url exceeds %d characters", maxPathRunes)}
		}
		if utf8.RuneCountInString(input.FileType) > maxFileTypeRunes {
			return permanentMessageError{err: fmt.Errorf("file_type exceeds %d characters", maxFileTypeRunes)}
		}
		if utf8.RuneCountInString(input.FileName) > maxFileNameRunes {
			return permanentMessageError{err: fmt.Errorf("file_name exceeds %d characters", maxFileNameRunes)}
		}
		if utf8.RuneCountInString(input.FileSize) > maxFileSizeRunes {
			return permanentMessageError{err: fmt.Errorf("file_size exceeds %d characters", maxFileSizeRunes)}
		}
	case message_type_enum.Image:
		normURL := normalizeChatImageURL(input.Url)
		if !strings.HasPrefix(normURL, "/message/image/") || len(strings.TrimPrefix(normURL, "/message/image/")) == 0 {
			return permanentMessageError{err: errors.New("image message requires a valid /message/image/ url")}
		}
		if utf8.RuneCountInString(normURL) > maxPathRunes {
			return permanentMessageError{err: fmt.Errorf("url exceeds %d characters", maxPathRunes)}
		}
		if utf8.RuneCountInString(input.FileType) > maxFileTypeRunes {
			return permanentMessageError{err: fmt.Errorf("file_type exceeds %d characters", maxFileTypeRunes)}
		}
		if utf8.RuneCountInString(input.FileName) > maxFileNameRunes {
			return permanentMessageError{err: fmt.Errorf("file_name exceeds %d characters", maxFileNameRunes)}
		}
		if utf8.RuneCountInString(input.FileSize) > maxFileSizeRunes {
			return permanentMessageError{err: fmt.Errorf("file_size exceeds %d characters", maxFileSizeRunes)}
		}
	case message_type_enum.AudioOrVideo:
		if input.ReceiveId[0] != 'U' {
			return permanentMessageError{err: errors.New("WebRTC signaling only supports user receivers")}
		}
		var avData request.AVData
		if err := json.Unmarshal([]byte(input.AVdata), &avData); err != nil {
			return permanentMessageError{err: fmt.Errorf("decode WebRTC signaling data: %w", err)}
		}
	default:
		return permanentMessageError{err: fmt.Errorf("unsupported message type %d", input.Type)}
	}
	return nil
}

// processOutcome carries non-sensitive correlation identifiers across persistence,
// push queue enqueueing, and Kafka offset commit logging.
type processOutcome struct {
	SendID          string
	ReceiveID       string
	SessionID       string
	ConversationKey string
	ClientMsgID     string
	MessageID       string
	Seq             int64
	MessageType     int8
	Persisted       bool
	Duplicate       bool
}

type pushStats struct {
	TargetCount   int
	EnqueuedCount int
	OfflineCount  int
	DroppedCount  int
}

func safeProcessChatMessage(data []byte, clients clientDirectory) (outcome processOutcome, err error) {
	return safeProcessChatMessageWith(data, clients, defaultMessageStore, defaultMessageCache)
}

func safeProcessChatMessageWith(data []byte, clients clientDirectory, store messageStore, cache messageCache) (outcome processOutcome, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic while processing message: %v", recovered)
		}
	}()
	return processChatMessageWith(data, clients, store, cache)
}

func processChatMessage(data []byte, clients clientDirectory) (processOutcome, error) {
	return processChatMessageWith(data, clients, defaultMessageStore, defaultMessageCache)
}

func processChatMessageWith(data []byte, clients clientDirectory, store messageStore, cache messageCache) (processOutcome, error) {
	var input request.ChatMessageRequest
	if err := json.Unmarshal(data, &input); err != nil {
		return processOutcome{}, permanentMessageError{err: fmt.Errorf("decode message: %w", err)}
	}
	outcome := processOutcome{
		SendID:      input.SendId,
		ReceiveID:   input.ReceiveId,
		SessionID:   input.SessionId,
		ClientMsgID: strings.TrimSpace(input.ClientMsgId),
		MessageType: input.Type,
	}
	if input.SendId != "" && input.ReceiveId != "" {
		outcome.ConversationKey = model.ConversationKey(input.SendId, input.ReceiveId)
	}
	if input.Action == "recall_broadcast" {
		return processRecallBroadcast(input, outcome, clients, store)
	}
	if err := validateChatMessageInput(input); err != nil {
		return outcome, err
	}

	switch input.Type {
	case message_type_enum.Text, message_type_enum.Voice, message_type_enum.File, message_type_enum.Image:
		return processStoredMessage(input, outcome, clients, store, cache)
	case message_type_enum.AudioOrVideo:
		return processAVMessage(input, outcome, clients, store)
	default:
		return outcome, permanentMessageError{err: fmt.Errorf("unsupported message type %d", input.Type)}
	}
}

func processStoredMessage(
	input request.ChatMessageRequest,
	outcome processOutcome,
	clients clientDirectory,
	store messageStore,
	cache messageCache,
) (processOutcome, error) {
	if input.ReceiveId[0] != 'U' && input.ReceiveId[0] != 'G' {
		return outcome, permanentMessageError{err: fmt.Errorf("unknown receiver %q", input.ReceiveId)}
	}
	message := buildStoredMessage(input)
	saved, duplicate, err := store.SaveIdempotent(message)
	if err != nil {
		zlog.Error("chat message persist failed",
			zap.String("event", "chat_msg_persist_failed"),
			zap.String("send_id", outcome.SendID),
			zap.String("receive_id", outcome.ReceiveID),
			zap.String("session_id", outcome.SessionID),
			zap.String("conversation_key", outcome.ConversationKey),
			zap.String("client_msg_id", outcome.ClientMsgID),
			zap.Int8("msg_type", outcome.MessageType),
			zap.Error(err),
		)
		return outcome, err
	}

	outcome.MessageID = saved.Uuid
	outcome.ClientMsgID = saved.ClientMsgIDValue()
	outcome.Seq = saved.Seq
	outcome.Persisted = true
	outcome.Duplicate = duplicate

	if duplicate {
		zlog.Info("chat message duplicate redelivery matched existing record",
			zap.String("event", "chat_msg_duplicate"),
			zap.String("send_id", saved.SendId),
			zap.String("receive_id", saved.ReceiveId),
			zap.String("session_id", saved.SessionId),
			zap.String("conversation_key", saved.ConversationKey),
			zap.String("client_msg_id", outcome.ClientMsgID),
			zap.String("message_id", saved.Uuid),
			zap.Int64("seq", saved.Seq),
			zap.Int8("msg_type", saved.Type),
		)
	} else {
		zlog.Info("chat message persisted to mysql",
			zap.String("event", "chat_msg_persisted"),
			zap.String("send_id", saved.SendId),
			zap.String("receive_id", saved.ReceiveId),
			zap.String("session_id", saved.SessionId),
			zap.String("conversation_key", saved.ConversationKey),
			zap.String("client_msg_id", outcome.ClientMsgID),
			zap.String("message_id", saved.Uuid),
			zap.Int64("seq", saved.Seq),
			zap.Int8("msg_type", saved.Type),
		)
	}

	switch saved.ReceiveId[0] {
	case 'U':
		if !duplicate {
			store.EnsureRecipientSessions(saved, nil)
		}
		return outcome, deliverPrivateMessage(saved, duplicate, clients, cache)
	case 'G':
		return outcome, deliverGroupMessage(saved, duplicate, clients, store, cache)
	}
	return outcome, nil
}

func processRecallBroadcast(
	input request.ChatMessageRequest,
	outcome processOutcome,
	clients clientDirectory,
	store messageStore,
) (processOutcome, error) {
	uuid := strings.TrimSpace(input.MessageUuid)
	if uuid == "" {
		return outcome, permanentMessageError{err: errors.New("recall_broadcast requires message_uuid")}
	}
	msg, err := store.LoadMessageByUUID(uuid)
	if err != nil {
		return outcome, err
	}
	if msg.Status != message_status_enum.Recalled || (input.UpdatedSeq != 0 && input.UpdatedSeq != msg.UpdatedSeq) {
		// Ignore stale notices and never rebroadcast the original payload.
		return outcome, nil
	}
	outcome.MessageID = msg.Uuid
	outcome.SendID = msg.SendId
	outcome.ReceiveID = msg.ReceiveId
	outcome.SessionID = msg.SessionId
	outcome.ConversationKey = msg.ConversationKey
	outcome.ClientMsgID = msg.ClientMsgIDValue()
	outcome.Seq = msg.Seq
	outcome.Persisted = true
	outcome.Duplicate = true

	if strings.HasPrefix(msg.ReceiveId, "G") {
		return outcome, deliverGroupMessage(msg, true, clients, store, nil)
	}
	return outcome, deliverPrivateMessage(msg, true, clients, nil)
}

func buildStoredMessage(input request.ChatMessageRequest) model.Message {
	now := time.Now()
	message := model.Message{
		Uuid:            newMessageID(),
		SessionId:       input.SessionId,
		ConversationKey: model.ConversationKey(input.SendId, input.ReceiveId),
		ClientMsgId:     model.NormalizeClientMsgID(input.ClientMsgId),
		Type:            input.Type,
		Content:         input.Content,
		Url:             input.Url,
		SendId:          input.SendId,
		SendName:        input.SendName,
		SendAvatar:      normalizePath(input.SendAvatar),
		ReceiveId:       input.ReceiveId,
		FileSize:        input.FileSize,
		FileType:        input.FileType,
		FileName:        input.FileName,
		Status:          message_status_enum.Saved,
		CreatedAt:       now,
		SendAt:          sql.NullTime{Time: now, Valid: true},
	}
	if input.Type == message_type_enum.Text {
		if strings.HasPrefix(input.ReceiveId, "G") {
			message.MentionIDs = input.MentionIDs[:min(len(input.MentionIDs), maxGroupMentions)]
		}
		message.Url = ""
		message.FileSize = "0B"
		message.FileType = ""
		message.FileName = ""
	} else if input.Type == message_type_enum.Image {
		message.Content = ""
		message.Url = normalizeChatImageURL(input.Url)
	}
	return message
}

const maxGroupMentions = 10

// Keep text deliverable if a tagged member left before the queue was consumed.
// Check membership within the same transaction as the message insert.
func currentGroupMentions(tx *gorm.DB, message model.Message) ([]string, error) {
	var group model.GroupInfo
	err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Select("members", "status").
		First(&group, "uuid = ?", message.ReceiveId).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if group.Status != group_status_enum.NORMAL {
		return nil, nil
	}
	var members []string
	if err := json.Unmarshal(group.Members, &members); err != nil {
		return nil, permanentMessageError{err: errors.New("invalid member list for mention")}
	}
	if !slices.Contains(members, message.SendId) {
		return nil, permanentMessageError{err: errors.New("mention sender is no longer a group member")}
	}
	var allowed []string
	for _, id := range message.MentionIDs {
		if id != message.SendId && slices.Contains(members, id) && !slices.Contains(allowed, id) {
			allowed = append(allowed, id)
		}
	}
	return allowed, nil
}

func normalizeChatImageURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if idx := strings.Index(trimmed, "/message/image/"); idx >= 0 {
		return trimmed[idx:]
	}
	return trimmed
}

func ensureRecipientSessionsInDB(db *gorm.DB, message model.Message, groupMembers []string) {
	if db == nil || message.SendId == "" || message.ReceiveId == "" {
		return
	}
	now := time.Now()
	if strings.HasPrefix(message.ReceiveId, "U") {
		var existing model.Session
		err := db.Where("send_id = ? AND receive_id = ?", message.ReceiveId, message.SendId).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			avatar := message.SendAvatar
			if avatar == "" {
				avatar = "default_avatar.png"
			}
			session := model.Session{
				Uuid:        fmt.Sprintf("S%s", random.GetNowAndLenRandomString(11)),
				SendId:      message.ReceiveId,
				ReceiveId:   message.SendId,
				ReceiveName: message.SendName,
				Avatar:      avatar,
				CreatedAt:   now,
			}
			if createErr := db.Create(&session).Error; createErr == nil {
				_ = myredis.DelKeysWithPattern("session_list_" + message.ReceiveId)
			}
		}
		return
	}
	if strings.HasPrefix(message.ReceiveId, "G") && len(groupMembers) > 0 {
		var group model.GroupInfo
		if err := db.Select("name", "avatar").Where("uuid = ?", message.ReceiveId).First(&group).Error; err != nil {
			return
		}
		avatar := group.Avatar
		if avatar == "" {
			avatar = "default_avatar.png"
		}
		for _, memberID := range groupMembers {
			if memberID == "" || memberID == message.SendId {
				continue
			}
			var existing model.Session
			err := db.Where("send_id = ? AND receive_id = ?", memberID, message.ReceiveId).First(&existing).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				session := model.Session{
					Uuid:        fmt.Sprintf("S%s", random.GetNowAndLenRandomString(11)),
					SendId:      memberID,
					ReceiveId:   message.ReceiveId,
					ReceiveName: group.Name,
					Avatar:      avatar,
					CreatedAt:   now,
				}
				if createErr := db.Create(&session).Error; createErr == nil {
					_ = myredis.DelKeysWithPattern("group_session_list_" + memberID)
				}
			}
		}
	}
}

func deliverPrivateMessage(message model.Message, duplicate bool, clients clientDirectory, cache messageCache) error {
	response := respond.GetMessageListRespond{
		Uuid:        message.Uuid,
		ClientMsgId: message.ClientMsgIDValue(),
		Seq:         message.Seq,
		UpdatedSeq:  message.UpdatedSeq,
		Status:      message.Status,
		SendId:      message.SendId,
		SendName:    message.SendName,
		SendAvatar:  message.SendAvatar,
		ReceiveId:   message.ReceiveId,
		Type:        message.Type,
		Content:     message.Content,
		Url:         message.Url,
		FileType:    message.FileType,
		FileName:    message.FileName,
		FileSize:    message.FileSize,
		CreatedAt:   formatMessageTime(message.CreatedAt),
	}
	if message.Status == message_status_enum.Recalled {
		response.Content = ""
		response.Url = ""
		response.FileType = ""
		response.FileName = ""
		response.FileSize = ""
	}
	stats, err := pushJSON(clients, message.Uuid, response, message.ReceiveId, message.SendId)
	if err != nil {
		return err
	}
	logPushEnqueued(message, duplicate, stats)

	if duplicate || cache == nil {
		return nil
	}
	keys := []string{
		"message_list_" + message.SendId + "_" + message.ReceiveId,
		"message_list_" + message.ReceiveId + "_" + message.SendId,
	}
	for _, key := range keys {
		if err := cache.AppendPrivate(key, response); err != nil {
			zlog.Error(err.Error())
		}
	}
	return nil
}

func deliverGroupMessage(message model.Message, duplicate bool, clients clientDirectory, store messageStore, cache messageCache) error {
	response := respond.GetGroupMessageListRespond{
		Uuid:        message.Uuid,
		ClientMsgId: message.ClientMsgIDValue(),
		Seq:         message.Seq,
		UpdatedSeq:  message.UpdatedSeq,
		Status:      message.Status,
		SendId:      message.SendId,
		SendName:    message.SendName,
		SendAvatar:  message.SendAvatar,
		ReceiveId:   message.ReceiveId,
		Type:        message.Type,
		Content:     message.Content,
		MentionIDs:  message.MentionIDs,
		Url:         message.Url,
		FileType:    message.FileType,
		FileName:    message.FileName,
		FileSize:    message.FileSize,
		CreatedAt:   formatMessageTime(message.CreatedAt),
	}
	if message.Status == message_status_enum.Recalled {
		response.Content = ""
		response.MentionIDs = nil
		response.Url = ""
		response.FileType = ""
		response.FileName = ""
		response.FileSize = ""
	}

	members, err := store.LoadGroupMembers(message.ReceiveId)
	if err != nil {
		return err
	}
	if !duplicate {
		store.EnsureRecipientSessions(message, members)
	}
	stats, err := pushJSON(clients, message.Uuid, response, members...)
	if err != nil {
		return err
	}
	logPushEnqueued(message, duplicate, stats)
	if duplicate || cache == nil {
		return nil
	}
	if err := cache.AppendGroup("group_messagelist_"+message.ReceiveId, response); err != nil {
		zlog.Error(err.Error())
	}
	return nil
}

func processAVMessage(
	input request.ChatMessageRequest,
	outcome processOutcome,
	clients clientDirectory,
	store messageStore,
) (processOutcome, error) {
	var avData request.AVData
	if err := json.Unmarshal([]byte(input.AVdata), &avData); err != nil {
		return outcome, permanentMessageError{err: fmt.Errorf("decode WebRTC signaling data: %w", err)}
	}
	if input.ReceiveId[0] != 'U' {
		return outcome, permanentMessageError{err: fmt.Errorf("WebRTC signaling only supports user receivers: %q", input.ReceiveId)}
	}

	message := model.Message{
		Uuid:            newMessageID(),
		SessionId:       input.SessionId,
		ConversationKey: outcome.ConversationKey,
		Type:            input.Type,
		SendId:          input.SendId,
		SendName:        input.SendName,
		SendAvatar:      normalizePath(input.SendAvatar),
		ReceiveId:       input.ReceiveId,
		Status:          message_status_enum.Saved,
		CreatedAt:       time.Now(),
		AVdata:          input.AVdata,
	}
	outcome.MessageID = message.Uuid
	if shouldPersistCallEvent(avData) {
		if err := store.SaveCallEvent(message); err != nil {
			return outcome, err
		}
		outcome.Persisted = true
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
	_, err := pushJSON(clients, message.Uuid, response, message.ReceiveId)
	return outcome, err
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

func pushJSON(clients clientDirectory, messageID string, payload interface{}, receiverIDs ...string) (pushStats, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return pushStats{}, fmt.Errorf("encode WebSocket response: %w", err)
	}
	message := &MessageBack{Message: data, Uuid: messageID}
	seen := make(map[string]struct{}, len(receiverIDs))
	var stats pushStats
	for _, receiverID := range receiverIDs {
		if receiverID == "" {
			continue
		}
		if _, ok := seen[receiverID]; ok {
			continue
		}
		seen[receiverID] = struct{}{}
		stats.TargetCount++
		client := clients.GetClient(receiverID)
		if client == nil {
			stats.OfflineCount++
			continue
		}
		if client.Send(message) {
			stats.EnqueuedCount++
		} else {
			stats.DroppedCount++
		}
	}
	return stats, nil
}

func logPushEnqueued(message model.Message, duplicate bool, stats pushStats) {
	// Note: "push enqueued" only means placed into local online WebSocket
	// outbound buffers (SendBack); it never implies peer receipt or read state.
	zlog.Info("chat message enqueued to local online push buffers",
		zap.String("event", "chat_msg_push_enqueued"),
		zap.String("send_id", message.SendId),
		zap.String("receive_id", message.ReceiveId),
		zap.String("session_id", message.SessionId),
		zap.String("conversation_key", message.ConversationKey),
		zap.String("client_msg_id", message.ClientMsgIDValue()),
		zap.String("message_id", message.Uuid),
		zap.Int64("seq", message.Seq),
		zap.Bool("duplicate", duplicate),
		zap.Int("target_count", stats.TargetCount),
		zap.Int("enqueued_count", stats.EnqueuedCount),
		zap.Int("offline_count", stats.OfflineCount),
		zap.Int("dropped_count", stats.DroppedCount),
	)
}

func appendCacheIfPresent[T any](key string, value T, idOf func(T) string) error {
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
	targetID := idOf(value)
	if targetID != "" {
		for _, existing := range values {
			if idOf(existing) == targetID {
				return nil
			}
		}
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

func newClientMsgID() string {
	return fmt.Sprintf("C%s", random.GetNowAndLenRandomString(15))
}

func formatMessageTime(value time.Time) string {
	return value.Format("2006-01-02 15:04:05")
}
