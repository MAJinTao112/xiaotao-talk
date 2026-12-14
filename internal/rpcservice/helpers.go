package rpcservice

import (
	"context"
	"encoding/json"
	"errors"
	"math"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/internal/rpcauth"
	"xiaotao-talk/pkg/rpcapi"
)

type ActorLookup func(context.Context, string) (model.UserInfo, error)

func authorize(ctx context.Context, body proto.Message, source ...ActorLookup) error {
	if err := validateNarrowFields(body); err != nil {
		return err
	}
	actorID := rpcauth.Actor(ctx)
	if actorID == "" {
		return status.Error(codes.Unauthenticated, "missing authenticated actor")
	}
	lookup := access.User
	if len(source) != 0 {
		lookup = source[0]
	}
	actor, err := lookup(ctx, actorID)
	if errors.Is(err, access.ErrForbidden) {
		return status.Error(codes.Unauthenticated, "inactive actor")
	}
	if err != nil {
		return accessStatus(err)
	}
	return accessStatus(access.AuthorizeBody(ctx, actor, body))
}

// Protobuf has no int8 type. Preserve the legacy request range checks before
// passing these fields to business code, which still uses int8.
func validateNarrowFields(body proto.Message) error {
	var narrow int32
	var limit int64
	switch p := body.(type) {
	case *rpcapi.CreateGroupRequest:
		narrow = p.GetAddMode()
	case *rpcapi.UpdateGroupInfoRequest:
		narrow = p.GetAddMode()
	case *rpcapi.SetGroupsStatusRequest:
		narrow = p.GetStatus()
	case *rpcapi.AbleUsersRequest:
		narrow = p.GetIsAdmin()
	case *rpcapi.GetMessageListRequest:
		limit = p.GetLimit()
	case *rpcapi.GetGroupMessageListRequest:
		limit = p.GetLimit()
	case *rpcapi.ListMomentsRequest:
		limit = p.GetLimit()
	}
	if narrow < math.MinInt8 || narrow > math.MaxInt8 || int64(int(limit)) != limit {
		return status.Error(codes.InvalidArgument, "request field is out of range")
	}
	return nil
}

func accessStatus(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, access.ErrForbidden):
		return status.Error(codes.PermissionDenied, "permission denied")
	default:
		return status.Error(codes.Unavailable, "access check unavailable")
	}
}

func reply(message string, code int, data any) (*rpcapi.Reply, error) {
	res := &rpcapi.Reply{Message: message, Code: int32(code)}
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return nil, status.Error(codes.Internal, "cannot encode business response")
		}
		if string(b) != "null" {
			res.DataJson = b
		}
	}
	return res, nil
}
