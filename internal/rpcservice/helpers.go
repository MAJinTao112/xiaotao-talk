package rpcservice

import (
	"encoding/json"
	"fmt"

	"xiaotao-talk/pkg/rpcapi"
)

func decode[T any](request *rpcapi.Request) (T, error) {
	var value T
	if len(request.Payload) == 0 || string(request.Payload) == "null" {
		return value, nil
	}
	err := json.Unmarshal(request.Payload, &value)
	return value, err
}

func set(reply *rpcapi.Reply, message string, code int, data interface{}) error {
	return rpcapi.SetReply(reply, message, code, data)
}

func unsupported(service, operation string) error {
	return fmt.Errorf("unsupported RPC operation %s.%s", service, operation)
}
