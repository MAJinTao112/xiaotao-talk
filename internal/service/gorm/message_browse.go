package gorm

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/zlog"
)

const (
	browsePageSize = 30
	contextRadius  = 10
)

type messagePage struct {
	Messages      []respond.GetMessageListRespond `json:"messages"`
	NextBeforeSeq int64                           `json:"next_before_seq"`
}

// BrowseMessages is independent of updated_seq catch-up and the read watermark.
func (m *messageService) BrowseMessages(ctx context.Context, actorID, contactID, keyword string, before, anchor int64) (string, *messagePage, int) {
	keyword = strings.TrimSpace(keyword)
	if before < 0 || anchor < 0 || utf8.RuneCountInString(keyword) > 100 || anchor > 0 && (before != 0 || keyword != "") {
		return "无效的聊天记录查询条件", nil, -2
	}
	base := func() *gorm.DB {
		return dao.GormDB.WithContext(ctx).Where("conversation_key = ? AND seq > 0",
			model.ConversationKey(actorID, contactID)).
			Where("type IN ?", []int8{message_type_enum.Text, message_type_enum.Image, message_type_enum.File})
	}
	var rows []model.Message
	var nextBefore int64
	var err error
	if anchor > 0 {
		var newer []model.Message
		err = base().Where("seq >= ?", anchor).Order("seq ASC").Limit(contextRadius + 1).Find(&newer).Error
		if err == nil {
			if len(newer) == 0 || newer[0].Seq != anchor {
				return "该消息已不在会话记录中", nil, -2
			}
			err = base().Where("seq < ?", anchor).Order("seq DESC").Limit(contextRadius).Find(&rows).Error
			slices.Reverse(rows)
			rows = append(rows, newer...)
		}
	} else {
		query := base()
		if before > 0 {
			query = query.Where("seq < ?", before)
		}
		if keyword != "" {
			query = query.Where("status <> ? AND ((type = ? AND LOCATE(?, content) > 0) OR (type IN ? AND LOCATE(?, file_name) > 0))",
				message_status_enum.Recalled, message_type_enum.Text, keyword,
				[]int8{message_type_enum.File, message_type_enum.Image}, keyword)
		}
		err = query.Order("seq DESC").Limit(browsePageSize + 1).Find(&rows).Error
		if len(rows) > browsePageSize {
			rows = rows[:browsePageSize]
			nextBefore = rows[len(rows)-1].Seq
		}
	}
	if err != nil {
		zlog.Error("browse messages: " + err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	page := &messagePage{Messages: make([]respond.GetMessageListRespond, 0, len(rows)), NextBeforeSeq: nextBefore}
	for _, row := range rows {
		page.Messages = append(page.Messages, toPrivateMessageRespond(row))
	}
	return "获取聊天记录成功", page, 0
}
