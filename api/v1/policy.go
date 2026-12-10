package v1

import (
	"context"
	"strings"

	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/model"
)

func authorizeBody(ctx context.Context, actor model.UserInfo, body any) error {
	self := func(id *string) error {
		if *id != "" && *id != actor.Uuid {
			return access.ErrForbidden
		}
		*id = actor.Uuid
		return nil
	}
	withSelf := func(id *string, check func() error) error {
		if err := self(id); err != nil {
			return err
		}
		return check()
	}
	owner := func(groupID string) error { return access.Group(ctx, actor.Uuid, groupID, access.GroupOwner) }
	member := func(groupID string) error { return access.Group(ctx, actor.Uuid, groupID, access.GroupMember) }
	admin := func() error {
		if actor.IsAdmin != 1 {
			return access.ErrForbidden
		}
		return nil
	}
	application := func(ownerID *string) error {
		if strings.HasPrefix(*ownerID, "G") {
			return owner(*ownerID)
		}
		return self(ownerID)
	}

	switch p := body.(type) {
	case nil: // group administration list
		return admin()
	case *request.GetUserInfoListRequest, *request.AbleUsersRequest, *request.DeleteGroupsRequest, *request.SetGroupsStatusRequest:
		return admin()
	case *request.GetUserInfoRequest:
		return self(&p.Uuid)
	case *request.UpdateUserInfoRequest:
		return self(&p.Uuid)
	case *request.OwnlistRequest:
		return self(&p.OwnerId)
	case *request.CreateGroupRequest:
		return self(&p.OwnerId)
	case *request.DeleteContactRequest:
		return self(&p.OwnerId)
	case *request.ApplyContactRequest:
		return self(&p.OwnerId)
	case *request.PassContactApplyRequest:
		return application(&p.OwnerId)
	case *request.BlackApplyRequest:
		return application(&p.OwnerId)
	case *request.BlackContactRequest:
		return self(&p.OwnerId)
	case *request.GetCurContactListInChatRoomRequest:
		return self(&p.OwnerId)
	case *request.AddGroupListRequest:
		return owner(p.GroupId)
	case *request.EnterGroupDirectlyRequest:
		return withSelf(&p.ContactId, func() error {
			return access.Group(ctx, actor.Uuid, p.OwnerId, access.GroupJoin)
		})
	case *request.LeaveGroupRequest:
		return withSelf(&p.UserId, func() error { return member(p.GroupId) })
	case *request.DismissGroupRequest:
		return withSelf(&p.OwnerId, func() error { return owner(p.GroupId) })
	case *request.UpdateGroupInfoRequest:
		return withSelf(&p.OwnerId, func() error { return owner(p.Uuid) })
	case *request.GetGroupMemberListRequest:
		return member(p.GroupId)
	case *request.RemoveGroupMembersRequest:
		return withSelf(&p.OwnerId, func() error { return owner(p.GroupId) })
	case *request.OpenSessionRequest:
		return withSelf(&p.SendId, func() error {
			return access.Conversation(ctx, actor.Uuid, p.ReceiveId)
		})
	case *request.CreateSessionRequest:
		// This preflight endpoint returns a business result; opening the
		// session itself always re-checks current access.
		return self(&p.SendId)
	case *request.DeleteSessionRequest:
		return withSelf(&p.OwnerId, func() error {
			return access.Session(ctx, actor.Uuid, p.SessionId, "")
		})
	case *request.MarkReadRequest:
		return withSelf(&p.UserId, func() error {
			return access.Conversation(ctx, actor.Uuid, p.TargetId)
		})
	case *request.GetMessageListRequest:
		if p.UserOneId != actor.Uuid && p.UserTwoId != actor.Uuid ||
			!strings.HasPrefix(p.UserOneId, "U") || !strings.HasPrefix(p.UserTwoId, "U") {
			return access.ErrForbidden
		}
	case *request.GetGroupMessageListRequest:
		return member(p.GroupId)
	case *request.RecallMessageRequest:
		return self(&p.UserId)
	case *request.CreateMomentRequest:
		return self(&p.UserId)
	case *request.ListMomentsRequest:
		return self(&p.UserId)
	case *request.MomentDetailRequest:
		return self(&p.UserId)
	case *request.ToggleMomentLikeRequest:
		return self(&p.UserId)
	case *request.CommentMomentRequest:
		return self(&p.UserId)
	case *request.DeleteMomentRequest:
		return self(&p.UserId)
	case *request.GetGroupInfoRequest, *request.GetContactInfoRequest, *request.CheckGroupAddModeRequest:
		// Directory lookups are used before making a contact/join request.
	default:
		return access.ErrForbidden
	}
	return nil
}
