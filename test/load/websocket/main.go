package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/test/load/internal/loadtest"
)

type pendingMessage struct {
	started time.Time
}

type loadClient struct {
	id        string
	sessionID string
	conn      *websocket.Conn
	connected time.Time
	pending   sync.Map // content -> pendingMessage
	sequence  atomic.Uint64
}

type messageResponse struct {
	Content string `json:"content"`
}

func main() {
	endpoint := flag.String("url", "wss://127.0.0.1:8000/wss", "WebSocket endpoint")
	connections := flag.Int("connections", 50, "simultaneous WebSocket connections")
	duration := flag.Duration("d", 60*time.Second, "message sending duration")
	settle := flag.Duration("settle", 3*time.Second, "wait after connecting before sending")
	rate := flag.Float64("rate", 1, "messages per second per connection")
	ackTimeout := flag.Duration("ack-timeout", 5*time.Second, "maximum wait for final echoes")
	writeTimeout := flag.Duration("write-timeout", 3*time.Second, "WebSocket write timeout")
	insecureTLS := flag.Bool("insecure", true, "skip TLS verification (test environments only)")
	accountsFile := flag.String("accounts", "", "local JSON file with one test account per connection")
	receiverID := flag.String("receiver", "U_RPC_TEST_002", "private-message receiver ID")
	payloadBytes := flag.Int("payload-bytes", 128, "approximate text payload size")
	runID := flag.String("run-id", time.Now().Format("20060102T150405"), "unique run ID used in message content")
	maxSamples := flag.Int("max-samples", 2_000_000, "maximum latency samples retained per scenario")
	output := flag.String("output", "", "optional JSON result path")
	flag.Parse()

	if *connections <= 0 || *duration <= 0 || *rate <= 0 || *ackTimeout <= 0 || *writeTimeout <= 0 {
		log.Fatal("connections, duration, rate, ack-timeout and write-timeout must be positive")
	}
	if *payloadBytes < 32 {
		log.Fatal("payload-bytes must be at least 32")
	}
	if !strings.HasPrefix(*receiverID, "U") {
		log.Fatal("receiver must be a user ID beginning with U")
	}
	wsURL, err := url.Parse(*endpoint)
	if err != nil || wsURL.Scheme != "wss" || wsURL.Host == "" {
		log.Fatal("provide a wss endpoint")
	}
	raw, err := os.ReadFile(*accountsFile)
	var accounts []loadtest.Credentials
	if err != nil || json.Unmarshal(raw, &accounts) != nil || len(accounts) < *connections {
		log.Fatal("-accounts must contain enough disposable test accounts")
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: *insecureTLS}, // #nosec G402: explicit load-test option
	}
	suite := loadtest.NewSuite(*maxSamples)
	var readers sync.WaitGroup
	var stopping atomic.Bool

	clients := connectAll(*endpoint, "https://"+wsURL.Host, *receiverID, accounts[:*connections], &dialer, suite, &readers, &stopping)
	if len(clients) == 0 {
		reports := suite.Reports(time.Second)
		loadtest.Print("xiaotao talk WebSocket connection setup", time.Second, reports)
		log.Fatal("no WebSocket connections succeeded")
	}
	fmt.Printf("WebSocket connections: requested=%d connected=%d settle=%s\n", *connections, len(clients), *settle)
	if *settle > 0 {
		time.Sleep(*settle)
	}

	testCtx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()
	startGate := make(chan struct{})
	var senders sync.WaitGroup
	interval := time.Duration(float64(time.Second) / *rate)
	if interval < time.Microsecond {
		interval = time.Microsecond
	}
	started := time.Now()
	for _, client := range clients {
		senders.Add(1)
		go func(c *loadClient) {
			defer senders.Done()
			<-startGate
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-testCtx.Done():
					return
				case <-ticker.C:
					sendOne(c, *receiverID, *runID, *payloadBytes, *writeTimeout, suite)
				}
			}
		}(client)
	}
	close(startGate)
	senders.Wait()

	waitForAcknowledgements(clients, *ackTimeout)
	for _, client := range clients {
		client.pending.Range(func(key, value interface{}) bool {
			entry := value.(pendingMessage)
			suite.Record("message_roundtrip", time.Since(entry.started), "ack_timeout")
			client.pending.Delete(key)
			return true
		})
	}

	stopping.Store(true)
	for _, client := range clients {
		deadline := time.Now().Add(*writeTimeout)
		_ = client.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, "load test complete"),
			deadline,
		)
		_ = client.conn.Close()
	}
	readers.Wait()
	elapsed := time.Since(started)
	reports := suite.Reports(elapsed)
	loadtest.Print("xiaotao talk WebSocket -> Kafka/Channel -> MySQL -> echo", elapsed, reports)

	messagePrefix := fmt.Sprintf("load-%s-", *runID)
	metadata := map[string]interface{}{
		"url":                   *endpoint,
		"requested_connections": *connections,
		"connected":             len(clients),
		"send_duration":         duration.String(),
		"settle":                settle.String(),
		"rate_per_connection":   *rate,
		"receiver_id":           *receiverID,
		"payload_bytes":         *payloadBytes,
		"run_id":                *runID,
		"message_prefix":        messagePrefix,
	}
	if err := loadtest.WriteJSON(*output, "websocket", elapsed, metadata, reports); err != nil {
		log.Fatal(err)
	}
	if *output != "" {
		fmt.Println("JSON result:", *output)
	}
	fmt.Printf("Cleanup only this run after verification:\nDELETE FROM message WHERE content LIKE '%s%%';\n", messagePrefix)
}

func connectAll(endpoint, base, recipient string, accounts []loadtest.Credentials, dialer *websocket.Dialer, suite *loadtest.Suite, readers *sync.WaitGroup, stopping *atomic.Bool) []*loadClient {
	clients := make([]*loadClient, 0, len(accounts))
	var clientsMu sync.Mutex
	var connectors sync.WaitGroup
	for _, account := range accounts {
		connectors.Add(1)
		go func(account loadtest.Credentials) {
			defer connectors.Done()
			jar, _ := cookiejar.New(nil)
			httpClient := &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: dialer.TLSClientConfig}, Timeout: 10 * time.Second}
			defer httpClient.CloseIdleConnections()
			userID, err := loadtest.Login(httpClient, base, account)
			var sessionID string
			if err != nil || loadtest.Post(httpClient, base, "/session/openSession",
				map[string]string{"receive_id": recipient}, &sessionID) != nil {
				suite.Record("connect", 0, "login_or_session_error")
				return
			}
			connectionDialer := *dialer
			connectionDialer.Jar = jar
			started := time.Now()
			conn, response, err := connectionDialer.Dial(endpoint, http.Header{"Origin": {base}})
			latency := time.Since(started)
			if err != nil {
				if response != nil && response.Body != nil {
					_ = response.Body.Close()
				}
				suite.Record("connect", latency, "dial_error")
				return
			}

			client := &loadClient{
				id:        userID,
				sessionID: sessionID,
				conn:      conn,
				connected: time.Now(),
			}
			suite.Record("connect", latency, "")
			clientsMu.Lock()
			clients = append(clients, client)
			clientsMu.Unlock()

			readers.Add(1)
			go readLoop(client, suite, readers, stopping)
		}(account)
	}
	connectors.Wait()
	return clients
}

func readLoop(client *loadClient, suite *loadtest.Suite, readers *sync.WaitGroup, stopping *atomic.Bool) {
	defer readers.Done()
	for {
		_, data, err := client.conn.ReadMessage()
		if err != nil {
			if !stopping.Load() {
				suite.Record("connection_lifetime", time.Since(client.connected), "read_error")
			}
			return
		}
		var response messageResponse
		if err := json.Unmarshal(data, &response); err != nil || response.Content == "" {
			continue // welcome text and non-message frames are not acknowledgements
		}
		value, ok := client.pending.LoadAndDelete(response.Content)
		if !ok {
			continue
		}
		entry := value.(pendingMessage)
		suite.Record("message_roundtrip", time.Since(entry.started), "")
	}
}

func sendOne(client *loadClient, receiverID, runID string, payloadBytes int, writeTimeout time.Duration, suite *loadtest.Suite) {
	sequence := client.sequence.Add(1)
	prefix := fmt.Sprintf("load-%s-%s-%08d-", runID, client.id, sequence)
	content := prefix
	if len(content) < payloadBytes {
		content += strings.Repeat("x", payloadBytes-len(content))
	}

	started := time.Now()
	client.pending.Store(content, pendingMessage{started: started})
	payload := request.ChatMessageRequest{
		SessionId:  client.sessionID,
		Type:       0,
		Content:    content,
		SendId:     client.id,
		SendName:   "LoadTest",
		SendAvatar: "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png",
		ReceiveId:  receiverID,
		FileSize:   "0B",
	}
	_ = client.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	if err := client.conn.WriteJSON(payload); err != nil {
		client.pending.Delete(content)
		suite.Record("message_roundtrip", time.Since(started), "write_error")
	}
}

func waitForAcknowledgements(clients []*loadClient, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		pending := 0
		for _, client := range clients {
			client.pending.Range(func(_, _ interface{}) bool {
				pending++
				return true
			})
		}
		if pending == 0 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
}
