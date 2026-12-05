package rpcclient

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	trpc "github.com/MAJinTao112/T-RPC-Go"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/pkg/rpcapi"
)

var (
	rpcClient *trpc.Client
	registry  *trpc.Registry
	proofKey  []byte
)

func Init(conf config.RPCConfig, key []byte) error {
	if !conf.Enabled {
		return errors.New("RPC is disabled; full RPC mode requires rpcConfig.enabled=true")
	}

	endpoints := conf.EtcdEndpoints
	if len(endpoints) == 0 {
		endpoints = []string{"127.0.0.1:2379"}
	}
	timeout := time.Duration(conf.ClientTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	reg, err := trpc.NewRegistry(endpoints)
	if err != nil {
		return err
	}
	createdClient, err := trpc.NewClient(reg, trpc.WithClientTimeout(timeout))
	if err != nil {
		_ = reg.Close()
		return err
	}

	registry = reg
	rpcClient = createdClient
	proofKey = key
	return nil
}

func Call(ctx context.Context, serviceName, operation string, payload interface{}) (string, int, interface{}, error) {
	if rpcClient == nil {
		return "", 0, nil, errors.New("RPC client is not initialized")
	}
	request, err := rpcapi.NewRequest(operation, payload)
	if err != nil {
		return "", 0, nil, err
	}
	request.Sign(proofKey, serviceName)

	var reply rpcapi.Reply
	err = rpcClient.Invoke(
		ctx,
		serviceName,
		rpcapi.DispatchMethod,
		request,
		&reply,
	)
	if err != nil {
		return "", 0, nil, err
	}

	var data interface{}
	if len(reply.Data) > 0 && string(reply.Data) != "null" {
		if err := json.Unmarshal(reply.Data, &data); err != nil {
			return "", 0, nil, err
		}
	}
	return reply.Message, reply.Code, data, nil
}

func Close() {
	if rpcClient != nil {
		rpcClient.Close()
	}
	if registry != nil {
		_ = registry.Close()
	}
}
