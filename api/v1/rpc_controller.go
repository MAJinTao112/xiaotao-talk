package v1

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"xiaotao-talk/internal/rpcauth"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/rpcapi"
	"xiaotao-talk/pkg/zlog"
)

var accountNumber = regexp.MustCompile(`^1[3-9][0-9]{9}$`)

var businessRPC *rpcclient.Client

func ConfigureRPC(client *rpcclient.Client) { businessRPC = client }

func closeChatSessions(c *gin.Context, req *rpcapi.CloseSessionsRequest) {
	if _, err := businessRPC.ChatControl().CloseSessions(c.Request.Context(), req); err != nil {
		// Redis has already changed. WebSocket's periodic/on-message session
		// checks still reject invalid sessions when this fast-path is unavailable.
		zlog.Warn("chat close-session notification failed: " + status.Code(err).String())
	}
}

type rpcMethod[T proto.Message] func(context.Context, T, ...grpc.CallOption) (*rpcapi.Reply, error)
type afterSuccess func(*gin.Context, *rpcapi.Reply) bool

func bindRequest(c *gin.Context, body proto.Message) bool {
	if _, empty := body.(*rpcapi.Empty); empty || c.ShouldBindJSON(body) == nil {
		return true
	}
	badRequest(c)
	return false
}

func badRequest(c *gin.Context) {
	c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求格式错误"})
}

func bindAndCallRPC[T proto.Message](c *gin.Context, body T, call rpcMethod[T]) {
	protectedRPC(c, body, call, nil)
}

func protectedRPC[T proto.Message](c *gin.Context, body T, call rpcMethod[T], after afterSuccess) {
	if !bindRequest(c, body) {
		return
	}
	if _, ok := c.Get(claimsKey); !ok {
		authError(c, http.StatusUnauthorized)
		return
	}
	res, err := call(rpcauth.AsActor(c.Request.Context(), CurrentClaims(c).Subject), body)
	writeRPC(c, res, err, after)
}

func accountRPC[T interface {
	proto.Message
	GetTelephone() string
}](c *gin.Context, body T, call rpcMethod[T], operation string, after afterSuccess) {
	if !bindRequest(c, body) {
		return
	}
	telephone := body.GetTelephone()
	if !accountNumber.MatchString(telephone) {
		JsonBack(c, "手机号格式错误", -2, nil)
		return
	}
	if !allowAccountAttempt(c, operation, telephone) {
		return
	}
	res, err := call(c.Request.Context(), body)
	writeRPC(c, res, err, after)
}

func writeRPC(c *gin.Context, res *rpcapi.Reply, err error, after afterSuccess) {
	if err != nil {
		switch status.Code(err) {
		case codes.PermissionDenied:
			authError(c, http.StatusForbidden)
		case codes.Unauthenticated:
			authError(c, http.StatusUnauthorized)
		case codes.Unavailable, codes.DeadlineExceeded:
			authError(c, http.StatusServiceUnavailable)
		case codes.InvalidArgument:
			badRequest(c)
		default:
			zlog.Error(c.FullPath() + " gRPC failed: " + status.Code(err).String())
			JsonBack(c, constants.SYSTEM_ERROR, -1, nil)
		}
		return
	}
	if res.Code == 0 && after != nil && !after(c, res) {
		return
	}
	if len(res.DataJson) == 0 {
		JsonBack(c, res.Message, int(res.Code), nil)
	} else {
		JsonBack(c, res.Message, int(res.Code), json.RawMessage(res.DataJson))
	}
}

func loginSuccess(c *gin.Context, res *rpcapi.Reply) bool {
	return startLogin(c, res.DataJson)
}

func passwordResetSuccess(c *gin.Context, res *rpcapi.Reply) bool {
	var uid string
	if json.Unmarshal(res.DataJson, &uid) == nil && uid != "" {
		closeChatSessions(c, &rpcapi.CloseSessionsRequest{UserIds: []string{uid}})
	}
	res.DataJson = nil
	return true
}

func changeAccounts(c *gin.Context, call rpcMethod[*rpcapi.AbleUsersRequest]) {
	req := &rpcapi.AbleUsersRequest{}
	protectedRPC(c, req, call, func(c *gin.Context, _ *rpcapi.Reply) bool {
		closeChatSessions(c, &rpcapi.CloseSessionsRequest{UserIds: req.GetUuidList()})
		return true
	})
}
