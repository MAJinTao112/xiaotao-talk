package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	trpc "github.com/MAJinTao112/T-RPC-Go"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/pkg/rpcapi"
	"xiaotao-talk/test/load/internal/loadtest"
)

type rpcHandle struct {
	registry *trpc.Registry
	client   *trpc.Client
}

type scenario struct {
	name      string
	service   string
	operation string
	payload   interface{}
}

func main() {
	etcd := flag.String("etcd", "127.0.0.1:2379", "comma-separated etcd endpoints")
	concurrency := flag.Int("c", 50, "concurrent workers")
	duration := flag.Duration("d", 60*time.Second, "measured duration")
	warmup := flag.Duration("warmup", 5*time.Second, "warm-up duration")
	timeout := flag.Duration("timeout", 3*time.Second, "RPC timeout")
	clientCount := flag.Int("clients", 1, "independent T-RPC-Go clients; 1 matches the gateway's shared RPC client")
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

	handles := make([]rpcHandle, 0, *clientCount)
	for i := 0; i < *clientCount; i++ {
		registry, err := trpc.NewRegistry(endpoints)
		if err != nil {
			closeHandles(handles)
			cliLog.Fatalf("create registry %d: %v", i, err)
		}
		client, err := trpc.NewClient(registry, trpc.WithClientTimeout(*timeout))
		if err != nil {
			_ = registry.Close()
			closeHandles(handles)
			cliLog.Fatalf("create client %d: %v", i, err)
		}
		handles = append(handles, rpcHandle{registry: registry, client: client})
	}
	defer closeHandles(handles)

	operation := func(ctx context.Context, workerID int, iteration uint64) (string, string) {
		item := scenarios[(workerID+int(iteration))%len(scenarios)]
		handle := handles[workerID%len(handles)]
		request, err := rpcapi.NewRequest(item.operation, item.payload)
		if err != nil {
			return item.name, "request_encode_error"
		}
		request.Sign(key, item.service)

		var reply rpcapi.Reply
		if err := handle.client.Invoke(ctx, item.service, rpcapi.DispatchMethod, request, &reply); err != nil {
			if ctx.Err() != nil {
				return item.name, "canceled"
			}
			return item.name, "rpc_error"
		}
		if reply.Code < 0 {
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
	loadtest.Print("xiaotao talk direct T-RPC-Go", elapsed, reports)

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
		"user": {
			name:      "user",
			service:   rpcapi.UserService,
			operation: "GetUserInfo",
			payload:   map[string]string{"uuid": userID},
		},
		"contact": {
			name:      "contact",
			service:   rpcapi.ContactService,
			operation: "GetUserList",
			payload:   map[string]string{"owner_id": userID},
		},
		"group": {
			name:      "group",
			service:   rpcapi.GroupService,
			operation: "GetGroupInfoList",
			payload:   struct{}{},
		},
		"session": {
			name:      "session",
			service:   rpcapi.SessionService,
			operation: "GetUserSessionList",
			payload:   map[string]string{"owner_id": userID},
		},
		"message": {
			name:      "message",
			service:   rpcapi.MessageService,
			operation: "GetMessageList",
			payload:   map[string]string{"user_one_id": userID, "user_two_id": peerID},
		},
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

func closeHandles(handles []rpcHandle) {
	for _, handle := range handles {
		handle.client.Close()
		_ = handle.registry.Close()
	}
}
