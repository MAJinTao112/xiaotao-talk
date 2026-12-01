package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/zlog"
)

func bindAndCallRPC(c *gin.Context, serviceName, operation string, request interface{}) {
	if request != nil {
		if err := c.ShouldBindJSON(request); err != nil {
			zlog.Error(err.Error())
			c.JSON(http.StatusOK, gin.H{
				"code":    500,
				"message": constants.SYSTEM_ERROR,
			})
			return
		}
	}

	message, code, data, err := rpcclient.Call(c.Request.Context(), serviceName, operation, request)
	if err != nil {
		zlog.Error(serviceName + "." + operation + " RPC failed: " + err.Error())
		JsonBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	JsonBack(c, message, code, data)
}
