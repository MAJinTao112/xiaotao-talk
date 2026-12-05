package access

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"gorm.io/gorm"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/enum/contact/contact_status_enum"
	"xiaotao-talk/pkg/enum/group_info/add_mode_enum"
	"xiaotao-talk/pkg/enum/group_info/group_status_enum"
	"xiaotao-talk/pkg/enum/user_info/user_status_enum"
)

var ErrForbidden = errors.New("permission denied")

func User(ctx context.Context, id string) (model.UserInfo, error) {
	var user model.UserInfo
	err := dao.GormDB.WithContext(ctx).Select("uuid", "nickname", "avatar", "is_admin", "status").First(&user, "uuid = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && user.Status != user_status_enum.NORMAL {
		return user, ErrForbidden
	}
	return user, err
}

type GroupPermission int

const (
	GroupMember GroupPermission = iota
	GroupOwner
	GroupJoin
)

func Group(ctx context.Context, userID, groupID string, permission GroupPermission) error {
	var group model.GroupInfo
	err := dao.GormDB.WithContext(ctx).Select("owner_id", "members", "status", "add_mode").First(&group, "uuid = ?", groupID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && group.Status != group_status_enum.NORMAL {
		return ErrForbidden
	}
	if err != nil {
		return err
	}
	if permission == GroupOwner && group.OwnerId == userID {
		return nil
	}
	var members []string
	if err := json.Unmarshal(group.Members, &members); err != nil {
		return err
	}
	member := slices.Contains(members, userID)
	if permission == GroupMember && member || permission == GroupJoin && !member && group.AddMode == add_mode_enum.DIRECT {
		return nil
	}
	return ErrForbidden
}

func Conversation(ctx context.Context, userID, recipient string) error {
	switch {
	case strings.HasPrefix(recipient, "G"):
		return Group(ctx, userID, recipient, GroupMember)
	case strings.HasPrefix(recipient, "U"):
		if _, err := User(ctx, recipient); err != nil {
			return err
		}
		return record(dao.GormDB.WithContext(ctx).Select("id").First(new(model.UserContact),
			"user_id = ? and contact_id = ? and status = ?", userID, recipient, contact_status_enum.NORMAL).Error)
	default:
		return ErrForbidden
	}
}

func Session(ctx context.Context, userID, sessionID, recipient string) error {
	db := dao.GormDB.WithContext(ctx).Select("id").Where("uuid = ? and send_id = ?", sessionID, userID)
	if recipient != "" {
		db = db.Where("receive_id = ?", recipient)
	}
	return record(db.First(new(model.Session)).Error)
}

func record(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrForbidden
	}
	return err
}
