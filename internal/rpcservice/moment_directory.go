package rpcservice

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/pkg/rpcapi"
)

// MomentDirectory reads accounts and relationships from their owning services.
type MomentDirectory struct{ Client *rpcclient.Directory }

func (d MomentDirectory) NotifyActivity(ctx context.Context, id, momentUUID string) {
	_, _ = d.Client.ChatControl().NotifyMomentActivity(ctx, &rpcapi.MomentActivityHint{UserId: id, MomentUuid: momentUUID})
}

func (d MomentDirectory) ActiveUser(ctx context.Context, id string) (model.UserInfo, error) {
	profile, err := d.Client.User().GetActiveActor(ctx, &rpcapi.UserID{UserId: id})
	if err != nil {
		return model.UserInfo{}, directoryError(err)
	}
	return profileModel(profile), nil
}

func (d MomentDirectory) CanView(ctx context.Context, viewer, author string) error {
	_, err := d.Client.ChatControl().CheckMomentVisibility(ctx, &rpcapi.MomentVisibilityRequest{
		ViewerId: viewer, AuthorId: author,
	})
	return directoryError(err)
}

func (d MomentDirectory) VisibleAuthors(ctx context.Context, viewer string) ([]string, error) {
	res, err := d.Client.ChatControl().ListVisibleAuthors(ctx, &rpcapi.UserID{UserId: viewer})
	if err != nil {
		return nil, directoryError(err)
	}
	return res.UserIds, nil
}

func (d MomentDirectory) Profiles(ctx context.Context, ids []string) (map[string]model.UserInfo, error) {
	res, err := d.Client.User().ListProfiles(ctx, &rpcapi.UserIDs{UserIds: ids})
	if err != nil {
		return nil, err
	}
	result := make(map[string]model.UserInfo, len(res.Users))
	for _, p := range res.Users {
		result[p.UserId] = profileModel(p)
	}
	return result, nil
}

func directoryError(err error) error {
	if status.Code(err) == codes.PermissionDenied {
		return access.ErrForbidden
	}
	return err
}

func profileModel(p *rpcapi.Actor) model.UserInfo {
	u := model.UserInfo{Uuid: p.UserId, Nickname: p.Nickname, Avatar: p.Avatar}
	if p.IsAdmin {
		u.IsAdmin = 1
	}
	return u
}
