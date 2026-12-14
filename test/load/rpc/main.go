package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/rpcauth"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/pkg/rpcapi"
	"xiaotao-talk/test/load/internal/loadtest"
)

type scenario struct {
	name string
	call func(context.Context, *rpcclient.Directory) (*rpcapi.Reply, error)
}

func main() {
	etcd := flag.String("etcd", "127.0.0.1:2379", "comma-separated etcd endpoints")
	concurrency := flag.Int("c", 50, "concurrent workers")
	duration := flag.Duration("d", 60*time.Second, "measured duration")
	warmup := flag.Duration("warmup", 5*time.Second, "warm-up duration")
	timeout := flag.Duration("timeout", 3*time.Second, "RPC timeout")
	clientCount := flag.Int("clients", 1, "independent gRPC clients; 1 matches the gateway's shared RPC client")
	namespace := flag.String("namespace", "", "etcd namespace (empty uses the application default)")
	selected := flag.String("scenarios", "all", "comma-separated: user,contact,group,session,message or all")
	userID := flag.String("user", "U_RPC_TEST_001", "existing test user ID")
	peerID := flag.String("peer", "U_RPC_TEST_002", "existing peer user ID")
	maxSamples := flag.Int("max-samples", 2_000_000, "maximum latency samples retained per scenario")
	output := flag.String("output", "", "optional JSON result path")
	flag.Parse()
	cliLog := log.New(os.Stderr, "", log.LstdFlags)
	key, err := config.JWTKey()
	if err != nil {
		cliLog.Fatal(err)
	}

	if *duration <= 0 || *timeout <= 0 || *clientCount <= 0 {
		cliLog.Fatal("duration, timeout and clients must be positive")
	}

	endpoints := splitNonEmpty(*etcd)
	if len(endpoints) == 0 {
		cliLog.Fatal("at least one etcd endpoint is required")
	}
	scenarios, err := selectScenarios(*selected, *userID, *peerID)
	if err != nil {
		cliLog.Fatal(err)
	}

	handles := make([]*rpcclient.Directory, 0, *clientCount)
	clientConf := config.RPCConfig{EtcdEndpoints: endpoints, Namespace: *namespace, ClientTimeoutSeconds: int((*timeout + time.Second - 1) / time.Second)}
	for i := 0; i < *clientCount; i++ {
		client, err := rpcclient.NewDirectory(clientConf, key)
		if err != nil {
			closeHandles(handles)
			cliLog.Fatalf("create client %d: %v", i, err)
		}
		handles = append(handles, client)
	}
	defer closeHandles(handles)

	operation := func(ctx context.Context, workerID int, iteration uint64) (string, string) {
		item := scenarios[(workerID+int(iteration))%len(scenarios)]
		handle := handles[workerID%len(handles)]
		ctx, cancel := context.WithTimeout(rpcauth.AsActor(ctx, *userID), *timeout)
		defer cancel()
		res, err := item.call(ctx, handle)
		if err != nil {
			if ctx.Err() != nil {
				return item.name, "canceled"
			}
			return item.name, "rpc_error"
		}
		if res.Code < 0 {
			return item.name, "business_error"
		}
		return item.name, ""
	}

	if *warmup > 0 {
		fmt.Printf("RPC warm-up: concurrency=%d clients=%d duration=%s scenarios=%s\n", *concurrency, *clientCount, *warmup, scenarioNames(scenarios))
		loadtest.Run(*warmup, *concurrency, 1, operation)
	}

	fmt.Printf("RPC load test: concurrency=%d clients=%d duration=%s scenarios=%s\n", *concurrency, *clientCount, *duration, scenarioNames(scenarios))
	suite, elapsed := loadtest.Run(*duration, *concurrency, *maxSamples, operation)
	reports := suite.Reports(elapsed)
	loadtest.Print("xiaotao talk direct gRPC", elapsed, reports)

	metadata := map[string]interface{}{
		"etcd_endpoints": endpoints,
		"concurrency":    *concurrency,
		"clients":        *clientCount,
		"warmup":         warmup.String(),
		"timeout":        timeout.String(),
		"scenarios":      scenarioNames(scenarios),
		"user_id":        *userID,
		"peer_id":        *peerID,
	}
	if err := loadtest.WriteJSON(*output, "rpc", elapsed, metadata, reports); err != nil {
		cliLog.Fatal(err)
	}
	if *output != "" {
		fmt.Println("JSON result:", *output)
	}
}

func selectScenarios(selected, userID, peerID string) ([]scenario, error) {
	all := map[string]scenario{
		"user": {"user", func(ctx context.Context, c *rpcclient.Directory) (*rpcapi.Reply, error) {
			return c.User().GetUserInfo(ctx, &rpcapi.GetUserInfoRequest{Uuid: userID})
		}},
		"contact": {"contact", func(ctx context.Context, c *rpcclient.Directory) (*rpcapi.Reply, error) {
			return c.Contact().GetUserList(ctx, &rpcapi.OwnlistRequest{OwnerId: userID})
		}},
		"group": {"group", func(ctx context.Context, c *rpcclient.Directory) (*rpcapi.Reply, error) {
			return c.Group().GetGroupInfoList(ctx, &rpcapi.Empty{})
		}},
		"session": {"session", func(ctx context.Context, c *rpcclient.Directory) (*rpcapi.Reply, error) {
			return c.Session().GetUserSessionList(ctx, &rpcapi.OwnlistRequest{OwnerId: userID})
		}},
		"message": {"message", func(ctx context.Context, c *rpcclient.Directory) (*rpcapi.Reply, error) {
			return c.Message().GetMessageList(ctx, &rpcapi.GetMessageListRequest{UserOneId: userID, UserTwoId: peerID})
		}},
	}
	order := []string{"user", "contact", "group", "session", "message"}
	if strings.TrimSpace(selected) == "all" {
		result := make([]scenario, 0, len(order))
		for _, name := range order {
			result = append(result, all[name])
		}
		return result, nil
	}

	var result []scenario
	seen := make(map[string]struct{})
	for _, name := range splitNonEmpty(selected) {
		item, ok := all[name]
		if !ok {
			return nil, fmt.Errorf("unknown RPC scenario %q", name)
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, item)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("at least one RPC scenario is required")
	}
	return result, nil
}

func splitNonEmpty(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func scenarioNames(items []scenario) string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.name)
	}
	return strings.Join(names, ",")
}

func closeHandles(handles []*rpcclient.Directory) {
	for _, handle := range handles {
		handle.Close()
	}
}
