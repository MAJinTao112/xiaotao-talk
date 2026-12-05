package v1

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/internal/service/chat"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/zlog"
)

var accountNumber = regexp.MustCompile(`^1[3-9][0-9]{9}$`)

func bindAndCallRPC(c *gin.Context, serviceName, operation string, body interface{}) {
	if body != nil && c.ShouldBindJSON(body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求格式错误"})
		return
	}
	telephone, public := loginTelephone(body)
	if public {
		if !accountNumber.MatchString(telephone) {
			JsonBack(c, "手机号格式错误", -2, nil)
			return
		}
		if !allowAccountAttempt(c, operation, telephone) {
			return
		}
	} else {
		if _, ok := c.Get(actorKey); !ok {
			authError(c, http.StatusUnauthorized)
			return
		}
		if err := authorizeBody(c.Request.Context(), currentActor(c), body); err != nil {
			if errors.Is(err, access.ErrForbidden) {
				authError(c, http.StatusForbidden)
			} else {
				authError(c, http.StatusServiceUnavailable)
			}
			return
		}
	}

	message, code, data, err := rpcclient.Call(c.Request.Context(), serviceName, operation, body)
	if err != nil {
		zlog.Error(serviceName + "." + operation + " RPC failed: " + err.Error())
		JsonBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	if code == 0 {
		switch operation {
		case "Login", "SmsLogin", "Register":
			if !startLogin(c, data) {
				return
			}
		case "ResetPassword":
			uid, _ := data.(string)
			chat.CloseSession(uid, "")
			data = nil
		case "DisableUsers", "DeleteUsers", "AbleUsers":
			for _, uid := range body.(*request.AbleUsersRequest).UuidList {
				chat.CloseSession(uid, "")
			}
		}
	}
	JsonBack(c, message, code, data)
}

func loginTelephone(body any) (string, bool) {
	switch p := body.(type) {
	case *request.LoginRequest:
		return p.Telephone, true
	case *request.RegisterRequest:
		return p.Telephone, true
	case *request.SmsLoginRequest:
		return p.Telephone, true
	case *request.ResetPasswordRequest:
		return p.Telephone, true
	case *request.SendSmsCodeRequest:
		return p.Telephone, true
	default:
		return "", false
	}
}
