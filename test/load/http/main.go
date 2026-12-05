package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"time"

	"xiaotao-talk/test/load/internal/loadtest"
)

type scenario struct {
	name string
	path string
	body []byte
}

type apiResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func main() {
	baseURL := flag.String("base-url", "https://127.0.0.1:8000", "xiaotao talk HTTPS base URL")
	concurrency := flag.Int("c", 50, "concurrent workers")
	duration := flag.Duration("d", 60*time.Second, "measured duration")
	warmup := flag.Duration("warmup", 5*time.Second, "warm-up duration")
	timeout := flag.Duration("timeout", 5*time.Second, "per-request timeout")
	insecureTLS := flag.Bool("insecure", true, "skip TLS verification (test environments only)")
	selected := flag.String("scenarios", "all", "comma-separated: user,contact,group,session,message or all")
	userID := flag.String("user", "U_RPC_TEST_001", "existing test user ID")
	peerID := flag.String("peer", "U_RPC_TEST_002", "existing peer user ID")
	maxSamples := flag.Int("max-samples", 2_000_000, "maximum latency samples retained per scenario")
	output := flag.String("output", "", "optional JSON result path")
	flag.Parse()

	if *duration <= 0 || *timeout <= 0 {
		log.Fatal("duration and timeout must be positive")
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: *timeout, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:          *concurrency * 2,
		MaxIdleConnsPerHost:   *concurrency,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   *timeout,
		ResponseHeaderTimeout: *timeout,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: *insecureTLS}, // #nosec G402: explicit load-test option
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Transport: transport, Timeout: *timeout, Jar: jar}
	defer transport.CloseIdleConnections()
	signedIn, err := loadtest.Login(client, *baseURL, loadtest.Credentials{
		Telephone: os.Getenv("XIAOTAO_LOAD_PHONE"), Password: os.Getenv("XIAOTAO_LOAD_PASSWORD"),
	})
	if err != nil || signedIn != *userID {
		log.Fatal("test login failed or -user does not match the signed-in account")
	}
	scenarios, err := selectScenarios(*selected, *userID, *peerID)
	if err != nil {
		log.Fatal(err)
	}

	operation := func(ctx context.Context, workerID int, iteration uint64) (string, string) {
		item := scenarios[(workerID+int(iteration))%len(scenarios)]
		return item.name, execute(ctx, client, strings.TrimRight(*baseURL, "/")+item.path, item.body)
	}

	if *warmup > 0 {
		fmt.Printf("HTTP warm-up: concurrency=%d duration=%s scenarios=%s\n", *concurrency, *warmup, scenarioNames(scenarios))
		loadtest.Run(*warmup, *concurrency, 1, operation)
	}

	fmt.Printf("HTTP load test: concurrency=%d duration=%s scenarios=%s\n", *concurrency, *duration, scenarioNames(scenarios))
	suite, elapsed := loadtest.Run(*duration, *concurrency, *maxSamples, operation)
	reports := suite.Reports(elapsed)
	loadtest.Print("xiaotao talk HTTP -> Gin -> T-RPC-Go -> storage", elapsed, reports)

	metadata := map[string]interface{}{
		"base_url":    *baseURL,
		"concurrency": *concurrency,
		"warmup":      warmup.String(),
		"timeout":     timeout.String(),
		"scenarios":   scenarioNames(scenarios),
		"user_id":     *userID,
		"peer_id":     *peerID,
	}
	if err := loadtest.WriteJSON(*output, "http", elapsed, metadata, reports); err != nil {
		log.Fatal(err)
	}
	if *output != "" {
		fmt.Println("JSON result:", *output)
	}
}

func execute(ctx context.Context, client *http.Client, url string, body []byte) string {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "request_build_error"
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return "canceled"
		}
		return "transport_error"
	}
	defer response.Body.Close()

	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "response_read_error"
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "http_status_error"
	}

	var result apiResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return "invalid_json"
	}
	if result.Code != 200 {
		return "business_error"
	}
	return ""
}

func selectScenarios(selected, userID, peerID string) ([]scenario, error) {
	all := map[string]scenario{
		"user": {
			name: "user",
			path: "/user/getUserInfo",
			body: mustJSON(map[string]string{"uuid": userID}),
		},
		"contact": {
			name: "contact",
			path: "/contact/getUserList",
			body: mustJSON(map[string]string{"owner_id": userID}),
		},
		"group": {
			name: "group",
			path: "/group/getGroupInfoList",
			body: []byte(`{}`),
		},
		"session": {
			name: "session",
			path: "/session/getUserSessionList",
			body: mustJSON(map[string]string{"owner_id": userID}),
		},
		"message": {
			name: "message",
			path: "/message/getMessageList",
			body: mustJSON(map[string]string{"user_one_id": userID, "user_two_id": peerID}),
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
	for _, raw := range strings.Split(selected, ",") {
		name := strings.TrimSpace(raw)
		item, ok := all[name]
		if !ok {
			return nil, fmt.Errorf("unknown HTTP scenario %q", name)
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, item)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("at least one HTTP scenario is required")
	}
	return result, nil
}

func mustJSON(value interface{}) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return data
}

func scenarioNames(items []scenario) string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.name)
	}
	return strings.Join(names, ",")
}
