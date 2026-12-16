package access

import (
	"context"
	"strings"

	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/rpcapi"
)

// AuthorizeBody is the fail-closed policy for gateway business requests,
// enforced at the receiving gRPC service.
func AuthorizeBody(ctx context.Context, actor model.UserInfo, body any) error {
	self := func(id *string) error {
		if *id != "" && *id != actor.Uuid {
			return ErrForbidden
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
	owner := func(groupID string) error { return Group(ctx, actor.Uuid, groupID, GroupOwner) }
	member := func(groupID string) error { return Group(ctx, actor.Uuid, groupID, GroupMember) }
	admin := func() error {
		if actor.IsAdmin != 1 {
			return ErrForbidden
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
	case *rpcapi.Empty: // group administration list
		return admin()
	case *rpcapi.GetUserInfoListRequest, *rpcapi.AbleUsersRequest, *rpcapi.DeleteGroupsRequest, *rpcapi.SetGroupsStatusRequest:
		return admin()
	case *rpcapi.GetUserInfoRequest:
		return self(&p.Uuid)
	case *rpcapi.UpdateUserInfoRequest:
		return self(&p.Uuid)
	case *rpcapi.OwnlistRequest:
		return self(&p.OwnerId)
	case *rpcapi.CreateGroupRequest:
		return self(&p.OwnerId)
	case *rpcapi.DeleteContactRequest:
		return self(&p.OwnerId)
	case *rpcapi.ApplyContactRequest:
		return self(&p.OwnerId)
	case *rpcapi.PassContactApplyRequest:
		return application(&p.OwnerId)
	case *rpcapi.BlackApplyRequest:
		return application(&p.OwnerId)
	case *rpcapi.BlackContactRequest:
		return self(&p.OwnerId)
	case *rpcapi.GetCurContactListInChatRoomRequest:
		return self(&p.OwnerId)
	case *rpcapi.AddGroupListRequest:
		return owner(p.GroupId)
	case *rpcapi.EnterGroupDirectlyRequest:
		return withSelf(&p.ContactId, func() error {
			return Group(ctx, actor.Uuid, p.OwnerId, GroupJoin)
		})
	case *rpcapi.LeaveGroupRequest:
		return withSelf(&p.UserId, func() error { return member(p.GroupId) })
	case *rpcapi.DismissGroupRequest:
		return withSelf(&p.OwnerId, func() error { return owner(p.GroupId) })
	case *rpcapi.UpdateGroupInfoRequest:
		return withSelf(&p.OwnerId, func() error { return owner(p.Uuid) })
	case *rpcapi.GetGroupMemberListRequest:
		return member(p.GroupId)
	case *rpcapi.RemoveGroupMembersRequest:
		return withSelf(&p.OwnerId, func() error { return owner(p.GroupId) })
	case *rpcapi.OpenSessionRequest:
		return withSelf(&p.SendId, func() error {
			return Conversation(ctx, actor.Uuid, p.ReceiveId)
		})
	case *rpcapi.CreateSessionRequest:
		// This preflight endpoint returns a business result; opening the
		// session itself always re-checks current access.
		return self(&p.SendId)
	case *rpcapi.DeleteSessionRequest:
		return withSelf(&p.OwnerId, func() error {
			return Session(ctx, actor.Uuid, p.SessionId, "")
		})
	case *rpcapi.MarkReadRequest:
		return withSelf(&p.UserId, func() error {
			return Conversation(ctx, actor.Uuid, p.TargetId)
		})
	case *rpcapi.GetMessageListRequest:
		if p.UserOneId != actor.Uuid && p.UserTwoId != actor.Uuid ||
			!strings.HasPrefix(p.UserOneId, "U") || !strings.HasPrefix(p.UserTwoId, "U") {
			return ErrForbidden
		}
	case *rpcapi.GetGroupMessageListRequest:
		return member(p.GroupId)
	case *rpcapi.BrowseMessagesRequest:
		return Conversation(ctx, actor.Uuid, p.ContactId)
	case *rpcapi.RecallMessageRequest:
		return self(&p.UserId)
	case *rpcapi.CreateMomentRequest:
		return self(&p.UserId)
	case *rpcapi.ListMomentsRequest:
		return self(&p.UserId)
	case *rpcapi.MomentDetailRequest:
		return self(&p.UserId)
	case *rpcapi.ToggleMomentLikeRequest:
		return self(&p.UserId)
	case *rpcapi.CommentMomentRequest:
		return self(&p.UserId)
	case *rpcapi.DeleteMomentRequest:
		return self(&p.UserId)
	case *rpcapi.ListMomentNotificationsRequest:
		return self(&p.UserId)
	case *rpcapi.ReadMomentNotificationsRequest:
		return self(&p.UserId)
	case *rpcapi.GetGroupInfoRequest, *rpcapi.GetContactInfoRequest, *rpcapi.CheckGroupAddModeRequest:
		// Directory lookups are used before making a contact/join request.
	default:
		return ErrForbidden
	}
	return nil
}
