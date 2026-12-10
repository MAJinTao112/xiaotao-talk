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
	"xiaotao-talk/pkg/enum/contact/contact_type_enum"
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

// CanViewMoment verifies that viewerID and authorID are active users and that
// viewerID is either authorID themselves or a mutual active friend (both
// directional user_contact rows have status = NORMAL and are not deleted).
func CanViewMoment(ctx context.Context, viewerID, authorID string) error {
	if viewerID == "" || authorID == "" {
		return ErrForbidden
	}
	if _, err := User(ctx, viewerID); err != nil {
		return err
	}
	if viewerID == authorID {
		return nil
	}
	if _, err := User(ctx, authorID); err != nil {
		return err
	}
	var forward model.UserContact
	if err := dao.GormDB.WithContext(ctx).Select("id").First(
		&forward,
		"user_id = ? AND contact_id = ? AND contact_type = ? AND status = ?",
		viewerID, authorID, contact_type_enum.USER, contact_status_enum.NORMAL,
	).Error; err != nil {
		return record(err)
	}
	var reverse model.UserContact
	if err := dao.GormDB.WithContext(ctx).Select("id").First(
		&reverse,
		"user_id = ? AND contact_id = ? AND contact_type = ? AND status = ?",
		authorID, viewerID, contact_type_enum.USER, contact_status_enum.NORMAL,
	).Error; err != nil {
		return record(err)
	}
	return nil
}

// VisibleMomentAuthorIDs returns viewerID plus all active mutual friends whose
// moments viewerID is permitted to browse.
func VisibleMomentAuthorIDs(ctx context.Context, viewerID string) ([]string, error) {
	if _, err := User(ctx, viewerID); err != nil {
		return nil, err
	}
	var friendIDs []string
	err := dao.GormDB.WithContext(ctx).
		Table("user_contact AS c1").
		Select("DISTINCT c1.contact_id").
		Joins("JOIN user_contact AS c2 ON c2.user_id = c1.contact_id AND c2.contact_id = c1.user_id AND c2.contact_type = ? AND c2.status = ? AND c2.deleted_at IS NULL",
			contact_type_enum.USER, contact_status_enum.NORMAL).
		Joins("JOIN user_info AS u ON u.uuid = c1.contact_id AND u.status = ? AND u.deleted_at IS NULL",
			user_status_enum.NORMAL).
		Where("c1.user_id = ? AND c1.contact_type = ? AND c1.status = ? AND c1.deleted_at IS NULL",
			viewerID, contact_type_enum.USER, contact_status_enum.NORMAL).
		Pluck("c1.contact_id", &friendIDs).Error
	if err != nil {
		return nil, err
	}
	authors := make([]string, 0, len(friendIDs)+1)
	authors = append(authors, viewerID)
	for _, fid := range friendIDs {
		if fid != "" && fid != viewerID {
			authors = append(authors, fid)
		}
	}
	return authors, nil
}

func record(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrForbidden
	}
	return err
}
