package gorm

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"time"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	myredis "xiaotao-talk/internal/service/redis"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/contact/contact_status_enum"
	"xiaotao-talk/pkg/enum/group_info/group_status_enum"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/user_info/user_status_enum"
	"xiaotao-talk/pkg/util/random"
	"xiaotao-talk/pkg/zlog"
)

type sessionService struct {
}

var SessionService = new(sessionService)

// CreateSession 创建会话
func (s *sessionService) CreateSession(req request.CreateSessionRequest) (string, string, int) {
	var user model.UserInfo
	if res := dao.GormDB.Where("uuid = ?", req.SendId).First(&user); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	var session model.Session
	session.Uuid = fmt.Sprintf("S%s", random.GetNowAndLenRandomString(11))
	session.SendId = req.SendId
	session.ReceiveId = req.ReceiveId
	session.CreatedAt = time.Now()
	if req.ReceiveId[0] == 'U' {
		var receiveUser model.UserInfo
		if res := dao.GormDB.Where("uuid = ?", req.ReceiveId).First(&receiveUser); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, "", -1
		}
		if receiveUser.Status == user_status_enum.DISABLE {
			zlog.Error("该用户被禁用了")
			return "该用户被禁用了", "", -2
		} else {
			session.ReceiveName = receiveUser.Nickname
			session.Avatar = receiveUser.Avatar
		}
	} else {
		var receiveGroup model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", req.ReceiveId).First(&receiveGroup); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, "", -1
		}
		if receiveGroup.Status == group_status_enum.DISABLE {
			zlog.Error("该群聊被禁用了")
			return "该群聊被禁用了", "", -2
		} else {
			session.ReceiveName = receiveGroup.Name
			session.Avatar = receiveGroup.Avatar
		}
	}

	if res := dao.GormDB.Create(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	if err := myredis.DelKeysWithPattern("group_session_list_" + req.SendId); err != nil {
		zlog.Error(err.Error())
	}
	if err := myredis.DelKeysWithPattern("session_list_" + req.SendId); err != nil {
		zlog.Error(err.Error())
	}
	return "会话创建成功", session.Uuid, 0
}

// CheckOpenSessionAllowed 检查是否允许发起会话
func (s *sessionService) CheckOpenSessionAllowed(sendId, receiveId string) (string, bool, int) {
	var contact model.UserContact
	if res := dao.GormDB.Where("user_id = ? and contact_id = ?", sendId, receiveId).First(&contact); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, false, -1
	}
	if contact.Status == contact_status_enum.BE_BLACK {
		return "已被对方拉黑，无法发起会话", false, -2
	} else if contact.Status == contact_status_enum.BLACK {
		return "已拉黑对方，先解除拉黑状态才能发起会话", false, -2
	}
	if receiveId[0] == 'U' {
		var user model.UserInfo
		if res := dao.GormDB.Where("uuid = ?", receiveId).First(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, false, -1
		}
		if user.Status == user_status_enum.DISABLE {
			zlog.Info("对方已被禁用，无法发起会话")
			return "对方已被禁用，无法发起会话", false, -2
		}
	} else {
		var group model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", receiveId).First(&group); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, false, -1
		}
		if group.Status == group_status_enum.DISABLE {
			zlog.Info("对方已被禁用，无法发起会话")
			return "对方已被禁用，无法发起会话", false, -2
		}
	}
	return "可以发起会话", true, 0
}

// DeleteSession 删除会话

// OpenSession 打开会话
func (s *sessionService) OpenSession(req request.OpenSessionRequest) (string, string, int) {
	rspString, err := myredis.GetKeyWithPrefixNilIsErr("session_" + req.SendId + "_" + req.ReceiveId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var session model.Session
			if res := dao.GormDB.Where("send_id = ? and receive_id = ?", req.SendId, req.ReceiveId).First(&session); res.Error != nil {
				if errors.Is(res.Error, gorm.ErrRecordNotFound) {
					zlog.Info("会话没有找到，将新建会话")
					createReq := request.CreateSessionRequest(req)
					return s.CreateSession(createReq)
				}
			}
			return "会话创建成功", session.Uuid, 0
		} else {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, "", -1
		}
	}
	var session model.Session
	if err := json.Unmarshal([]byte(rspString), &session); err != nil {
		zlog.Error(err.Error())
	}
	return "会话创建成功", session.Uuid, 0
}

// GetUserSessionList 获取用户会话列表
func (s *sessionService) GetUserSessionList(ownerId string) (string, []respond.UserSessionListRespond, int) {
	rspString, err := myredis.GetKeyNilIsErr("session_list_" + ownerId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var sessionList []model.Session
			if res := dao.GormDB.Order("created_at DESC").Where("send_id = ?", ownerId).Find(&sessionList); res.Error != nil {
				if errors.Is(res.Error, gorm.ErrRecordNotFound) {
					zlog.Info("未创建用户会话")
					return "未创建用户会话", nil, 0
				} else {
					zlog.Error(res.Error.Error())
					return constants.SYSTEM_ERROR, nil, -1
				}
			}
			var sessionListRsp []respond.UserSessionListRespond
			for i := 0; i < len(sessionList); i++ {
				if sessionList[i].ReceiveId[0] == 'U' {
					sessionListRsp = append(sessionListRsp, respond.UserSessionListRespond{
						SessionId: sessionList[i].Uuid,
						Avatar:    sessionList[i].Avatar,
						UserId:    sessionList[i].ReceiveId,
						Username:  sessionList[i].ReceiveName,
					})
				}
			}
			rspString, err := json.Marshal(sessionListRsp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := myredis.SetKeyEx("session_list_"+ownerId, string(rspString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}
			return "获取成功", populateUserSessionUnread(ownerId, sessionListRsp), 0
		} else {
			zlog.Error(resErrorString(err))
			return constants.SYSTEM_ERROR, nil, -1
		}
	}
	var rsp []respond.UserSessionListRespond
	if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
		zlog.Error(err.Error())
	}
	return "获取成功", populateUserSessionUnread(ownerId, rsp), 0
}

// GetGroupSessionList 获取群聊会话列表
func (s *sessionService) GetGroupSessionList(ownerId string) (string, []respond.GroupSessionListRespond, int) {
	rspString, err := myredis.GetKeyNilIsErr("group_session_list_" + ownerId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var sessionList []model.Session
			if res := dao.GormDB.Order("created_at DESC").Where("send_id = ?", ownerId).Find(&sessionList); res.Error != nil {
				if errors.Is(res.Error, gorm.ErrRecordNotFound) {
					zlog.Info("未创建群聊会话")
					return "未创建群聊会话", nil, 0
				} else {
					zlog.Error(res.Error.Error())
					return constants.SYSTEM_ERROR, nil, -1
				}
			}
			var sessionListRsp []respond.GroupSessionListRespond
			for i := 0; i < len(sessionList); i++ {
				if sessionList[i].ReceiveId[0] == 'G' {
					sessionListRsp = append(sessionListRsp, respond.GroupSessionListRespond{
						SessionId: sessionList[i].Uuid,
						Avatar:    sessionList[i].Avatar,
						GroupId:   sessionList[i].ReceiveId,
						GroupName: sessionList[i].ReceiveName,
					})
				}
			}
			rspString, err := json.Marshal(sessionListRsp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := myredis.SetKeyEx("group_session_list_"+ownerId, string(rspString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}
			return "获取成功", populateGroupSessionUnread(ownerId, sessionListRsp), 0
		} else {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
	}
	var rsp []respond.GroupSessionListRespond
	if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
		zlog.Error(err.Error())
	}
	return "获取成功", populateGroupSessionUnread(ownerId, rsp), 0
}

func resErrorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func clampAndAdvanceReadSeq(currentReadSeq, requestedSeq, maxConversationSeq int64) int64 {
	if requestedSeq < 0 {
		requestedSeq = 0
	}
	if maxConversationSeq >= 0 && requestedSeq > maxConversationSeq {
		requestedSeq = maxConversationSeq
	}
	if requestedSeq < currentReadSeq {
		return currentReadSeq
	}
	return requestedSeq
}

// MarkRead monotonically advances a user's read watermark for a conversation.
// Stale requests with smaller read_seq never move last_read_seq backwards, and
// values exceeding the conversation's current max seq are clamped.
func (s *sessionService) MarkRead(userId, targetId string, readSeq int64) (string, map[string]any, int) {
	if userId == "" || targetId == "" || (targetId[0] != 'U' && targetId[0] != 'G') {
		return "无效的会话目标", nil, -2
	}
	if readSeq < 0 {
		return "无效的已读序号", nil, -2
	}

	convKey := model.ConversationKey(userId, targetId)
	var seqRow model.ConversationSequence
	var maxSeq int64
	if err := dao.GormDB.Where("conversation_key = ?", convKey).First(&seqRow).Error; err == nil {
		maxSeq = seqRow.LastSeq
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	effectiveSeq := clampAndAdvanceReadSeq(0, readSeq, maxSeq)
	now := time.Now()
	if err := dao.GormDB.Exec(
		`INSERT INTO conversation_read_state (user_id, conversation_key, last_read_seq, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE
		   last_read_seq = GREATEST(last_read_seq, VALUES(last_read_seq)),
		   updated_at = VALUES(updated_at)`,
		userId, convKey, effectiveSeq, now,
	).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	var state model.ConversationReadState
	if err := dao.GormDB.Where("user_id = ? AND conversation_key = ?", userId, convKey).First(&state).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	unread := computeConversationUnreadMap(userId, []string{convKey})[convKey]
	return "更新已读状态成功", map[string]any{
		"target_id":     targetId,
		"last_read_seq": state.LastReadSeq,
		"has_unread":    unread,
	}, 0
}

func populateUserSessionUnread(ownerId string, list []respond.UserSessionListRespond) []respond.UserSessionListRespond {
	if len(list) == 0 {
		return list
	}
	keys := make([]string, 0, len(list))
	for _, item := range list {
		if item.UserId != "" {
			keys = append(keys, model.ConversationKey(ownerId, item.UserId))
		}
	}
	unreadMap := computeConversationUnreadMap(ownerId, keys)
	out := make([]respond.UserSessionListRespond, len(list))
	copy(out, list)
	for i := range out {
		out[i].HasUnread = unreadMap[model.ConversationKey(ownerId, out[i].UserId)]
	}
	return out
}

func populateGroupSessionUnread(ownerId string, list []respond.GroupSessionListRespond) []respond.GroupSessionListRespond {
	if len(list) == 0 {
		return list
	}
	keys := make([]string, 0, len(list))
	for _, item := range list {
		if item.GroupId != "" {
			keys = append(keys, model.ConversationKey(ownerId, item.GroupId))
		}
	}
	unreadMap := computeConversationUnreadMap(ownerId, keys)
	mentioned := unreadGroupMentions(ownerId, keys)
	out := make([]respond.GroupSessionListRespond, len(list))
	copy(out, list)
	for i := range out {
		key := model.ConversationKey(ownerId, out[i].GroupId)
		out[i].HasUnread = unreadMap[key] || mentioned[key]
		out[i].HasMention = mentioned[key]
	}
	return out
}

func unreadGroupMentions(ownerID string, keys []string) map[string]bool {
	result := make(map[string]bool)
	if len(keys) == 0 {
		return result
	}
	var matched []string
	if err := dao.GormDB.Table("message AS m").
		Joins("LEFT JOIN conversation_read_state AS r ON r.conversation_key = m.conversation_key AND r.user_id = ?", ownerID).
		Where("m.conversation_key IN ? AND m.seq > COALESCE(r.last_read_seq, 0)", keys).
		Where("m.status = ? AND JSON_CONTAINS(m.mention_ids, JSON_QUOTE(?)) = 1", message_status_enum.Saved, ownerID).
		Distinct("m.conversation_key").Pluck("m.conversation_key", &matched).Error; err != nil {
		zlog.Error("query unread mentions: " + err.Error())
		return result
	}
	for _, key := range matched {
		result[key] = true
	}
	return result
}

func computeConversationUnreadMap(ownerId string, convKeys []string) map[string]bool {
	result := make(map[string]bool, len(convKeys))
	if ownerId == "" || len(convKeys) == 0 || dao.GormDB == nil {
		return result
	}
	type maxSeqRow struct {
		ConversationKey string
		MaxSeq          int64
	}
	var peerRows []maxSeqRow
	if err := dao.GormDB.Model(&model.Message{}).
		Select("conversation_key, MAX(seq) AS max_seq").
		Where("conversation_key IN ? AND send_id <> ? AND seq > 0", convKeys, ownerId).
		Group("conversation_key").
		Scan(&peerRows).Error; err != nil {
		zlog.Error(err.Error())
		return result
	}
	if len(peerRows) == 0 {
		return result
	}
	var readRows []model.ConversationReadState
	if err := dao.GormDB.Where("user_id = ? AND conversation_key IN ?", ownerId, convKeys).
		Find(&readRows).Error; err != nil {
		zlog.Error(err.Error())
		return result
	}
	readMap := make(map[string]int64, len(readRows))
	for _, row := range readRows {
		readMap[row.ConversationKey] = row.LastReadSeq
	}
	for _, row := range peerRows {
		if row.MaxSeq > readMap[row.ConversationKey] {
			result[row.ConversationKey] = true
		}
	}
	return result
}

// DeleteSession 删除会话
func (s *sessionService) DeleteSession(ownerId, sessionId string) (string, int) {

	var session model.Session
	if res := dao.GormDB.Where("uuid = ?", sessionId).Find(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}
	session.DeletedAt.Valid = true
	session.DeletedAt.Time = time.Now()
	if res := dao.GormDB.Save(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if err := myredis.DelKeysWithPattern("group_session_list_" + ownerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := myredis.DelKeysWithPattern("session_list_" + ownerId); err != nil {
		zlog.Error(err.Error())
	}
	return "删除成功", 0
}
