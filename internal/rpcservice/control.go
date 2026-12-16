package rpcservice

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/internal/service/chat"
	"xiaotao-talk/pkg/rpcapi"
)

func (s *UserService) IssueLogin(ctx context.Context, req *rpcapi.UserID) (*rpcapi.LoginSession, error) {
	if _, err := access.User(ctx, req.UserId); err != nil {
		return nil, accessStatus(err)
	}
	token, claims, err := s.Sessions.Issue(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "cannot issue login session")
	}
	return &rpcapi.LoginSession{Token: token, SessionId: claims.ID, ExpiresAt: claims.ExpiresAt.Unix()}, nil
}

func (s *UserService) RevokeLogin(ctx context.Context, req *rpcapi.RevokeLoginRequest) (*rpcapi.Empty, error) {
	if req.UserId == "" || req.SessionId == "" {
		return nil, status.Error(codes.InvalidArgument, "missing login session")
	}
	if err := s.Sessions.Revoke(ctx, req.UserId, req.SessionId); err != nil {
		return nil, status.Error(codes.Unavailable, "cannot revoke login session")
	}
	return &rpcapi.Empty{}, nil
}

func (s *UserService) GetActiveActor(ctx context.Context, req *rpcapi.UserID) (*rpcapi.Actor, error) {
	user, err := access.User(ctx, req.UserId)
	if err != nil {
		return nil, accessStatus(err)
	}
	return actor(user), nil
}

func (s *UserService) ListProfiles(ctx context.Context, req *rpcapi.UserIDs) (*rpcapi.Profiles, error) {
	res := &rpcapi.Profiles{}
	// Limit the IN-clause size even for discussions with many participants.
	for start := 0; start < len(req.UserIds); start += 500 {
		batch := req.UserIds[start:min(start+500, len(req.UserIds))]
		var users []model.UserInfo
		if err := dao.GormDB.WithContext(ctx).Select("uuid", "nickname", "avatar").
			Where("uuid IN ?", batch).Find(&users).Error; err != nil {
			return nil, accessStatus(err)
		}
		for _, user := range users {
			res.Users = append(res.Users, actor(user))
		}
	}
	return res, nil
}

func actor(user model.UserInfo) *rpcapi.Actor {
	return &rpcapi.Actor{UserId: user.Uuid, Nickname: user.Nickname, Avatar: user.Avatar, IsAdmin: user.IsAdmin == 1}
}

type ChatControlService struct {
	rpcapi.UnimplementedChatControlServiceServer
}

func (*ChatControlService) CloseSessions(_ context.Context, req *rpcapi.CloseSessionsRequest) (*rpcapi.Empty, error) {
	for _, id := range req.UserIds {
		if id == "" {
			continue
		}
		if req.KeepCurrent {
			chat.CloseOtherSession(id, req.SessionId)
		} else {
			chat.CloseSession(id, req.SessionId)
		}
	}
	return &rpcapi.Empty{}, nil
}

func (*ChatControlService) ListVisibleAuthors(ctx context.Context, req *rpcapi.UserID) (*rpcapi.UserIDs, error) {
	ids, err := access.VisibleMomentAuthorIDs(ctx, req.UserId)
	if err != nil {
		return nil, accessStatus(err)
	}
	return &rpcapi.UserIDs{UserIds: ids}, nil
}

func (*ChatControlService) CheckMomentVisibility(ctx context.Context, req *rpcapi.MomentVisibilityRequest) (*rpcapi.Empty, error) {
	if err := access.CanViewMoment(ctx, req.ViewerId, req.AuthorId); err != nil {
		return nil, accessStatus(err)
	}
	return &rpcapi.Empty{}, nil
}

func (*ChatControlService) NotifyMomentActivity(_ context.Context, req *rpcapi.MomentActivityHint) (*rpcapi.Empty, error) {
	if req.GetUserId() == "" || req.GetMomentUuid() == "" {
		return nil, status.Error(codes.InvalidArgument, "missing recipient or moment")
	}
	chat.NotifyMomentActivity(req.GetUserId(), req.GetMomentUuid())
	return &rpcapi.Empty{}, nil
}
