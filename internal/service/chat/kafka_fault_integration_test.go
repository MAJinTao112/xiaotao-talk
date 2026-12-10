//go:build integration

package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/enum/message/message_status_enum"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
)

func requireIsolatedFaultTestEnv(t *testing.T) config.Config {
	t.Helper()
	cfg := config.GetConfig()
	if cfg.MysqlConfig.Host != "127.0.0.1" || !strings.HasSuffix(cfg.MysqlConfig.DatabaseName, "_auth_test") {
		t.Skip("fault integration tests require local 127.0.0.1 MySQL with an isolated *_auth_test database")
	}
	if !strings.HasPrefix(cfg.KafkaConfig.HostPort, "127.0.0.1:") && !strings.HasPrefix(cfg.KafkaConfig.HostPort, "localhost:") {
		t.Skip("fault integration tests require a local Kafka broker")
	}
	if dao.GormDB == nil {
		t.Fatal("dao.GormDB is not initialized")
	}
	return *cfg
}

func createSinglePartitionFaultTopic(t *testing.T, brokerAddr, prefix string) string {
	t.Helper()
	topic := fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	client := &kafkago.Client{Addr: kafkago.TCP(brokerAddr)}
	meta, err := client.Metadata(ctx, &kafkago.MetadataRequest{})
	if err != nil {
		t.Fatalf("read Kafka metadata: %v", err)
	}
	controller := client.Addr
	if meta.Controller.Host != "" {
		controller = kafkago.TCP(net.JoinHostPort(meta.Controller.Host, strconv.Itoa(meta.Controller.Port)))
	}
	created, err := client.CreateTopics(ctx, &kafkago.CreateTopicsRequest{
		Addr: controller,
		Topics: []kafkago.TopicConfig{{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		}},
	})
	if err == nil {
		err = created.Errors[topic]
	}
	if err != nil && !errors.Is(err, kafkago.TopicAlreadyExists) {
		t.Fatalf("create isolated fault topic %s: %v", topic, err)
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		m, err := client.Metadata(ctx, &kafkago.MetadataRequest{Topics: []string{topic}})
		if err == nil && len(m.Topics) == 1 && m.Topics[0].Error == nil &&
			len(m.Topics[0].Partitions) == 1 && m.Topics[0].Partitions[0].Leader.Host != "" {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}

	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = client.DeleteTopics(cleanCtx, &kafkago.DeleteTopicsRequest{
			Addr:   controller,
			Topics: []string{topic},
		})
	})
	return topic
}

func fetchPartition0CommittedOffset(t *testing.T, brokerAddr, groupID, topic string) int64 {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := &kafkago.Client{Addr: kafkago.TCP(brokerAddr)}
	resp, err := client.OffsetFetch(ctx, &kafkago.OffsetFetchRequest{
		Addr:    kafkago.TCP(brokerAddr),
		GroupID: groupID,
		Topics:  map[string][]int{topic: {0}},
	})
	if err != nil {
		t.Fatalf("OffsetFetch(%s, %s): %v", groupID, topic, err)
	}
	if resp.Error != nil {
		t.Fatalf("OffsetFetch response error: %v", resp.Error)
	}
	partitions := resp.Topics[topic]
	if len(partitions) == 0 {
		return -1
	}
	if partitions[0].Error != nil {
		t.Fatalf("OffsetFetch partition error: %v", partitions[0].Error)
	}
	return partitions[0].CommittedOffset
}

func newRealFaultReader(brokerAddr, topic, groupID string) *kafkago.Reader {
	return kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        []string{brokerAddr},
		Topic:          topic,
		GroupID:        groupID,
		CommitInterval: 0, // manual synchronous commit only
		StartOffset:    kafkago.FirstOffset,
		MaxWait:        200 * time.Millisecond,
	})
}

func writeFaultMessages(t *testing.T, brokerAddr, topic string, payloads ...[]byte) {
	t.Helper()
	writer := &kafkago.Writer{
		Addr:         kafkago.TCP(brokerAddr),
		Topic:        topic,
		Balancer:     &kafkago.LeastBytes{},
		RequiredAcks: kafkago.RequireAll,
		WriteTimeout: 5 * time.Second,
	}
	defer writer.Close()

	msgs := make([]kafkago.Message, 0, len(payloads))
	for i, p := range payloads {
		msgs = append(msgs, kafkago.Message{
			Key:   []byte(fmt.Sprintf("conv-%d", i)),
			Value: p,
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := writer.WriteMessages(ctx, msgs...); err != nil {
		t.Fatalf("write Kafka test messages: %v", err)
	}
}

// crashBeforeCommitReader delegates FetchMessage to a real kafka.Reader,
// then aborts Consumer #1 right when CommitMessages is invoked (after MySQL
// persistence has already committed).
type crashBeforeCommitReader struct {
	real      *kafkago.Reader
	onAttempt func()
}

func (r *crashBeforeCommitReader) FetchMessage(ctx context.Context) (kafkago.Message, error) {
	return r.real.FetchMessage(ctx)
}

func (r *crashBeforeCommitReader) CommitMessages(_ context.Context, _ ...kafkago.Message) error {
	if r.onAttempt != nil {
		r.onAttempt()
	}
	return errors.New("simulated consumer crash right before Kafka offset commit")
}

// notifyCommitReader wraps a real kafka.Reader and notifies a callback after a
// real broker OffsetCommit succeeds.
type notifyCommitReader struct {
	real     *kafkago.Reader
	onCommit func(msg kafkago.Message)
}

func (r *notifyCommitReader) FetchMessage(ctx context.Context) (kafkago.Message, error) {
	return r.real.FetchMessage(ctx)
}

func (r *notifyCommitReader) CommitMessages(ctx context.Context, msgs ...kafkago.Message) error {
	if err := r.real.CommitMessages(ctx, msgs...); err != nil {
		return err
	}
	for _, m := range msgs {
		if r.onCommit != nil {
			r.onCommit(m)
		}
	}
	return nil
}

// TestIntegrationKafkaCrashAfterMySQLBeforeCommit verifies against real Kafka
// and real MySQL:
//  1. Consumer #1 fetches from Kafka, writes to MySQL, and stops BEFORE
//     committing the Kafka offset.
//  2. On restart, Consumer #2 in the same group receives the redelivered message
//     from Kafka, hits (send_id, client_msg_id) idempotency in MySQL, keeps
//     only 1 row in MySQL, returns the exact original message_id and seq, and
//     commits the Kafka offset.
func TestIntegrationKafkaCrashAfterMySQLBeforeCommit(t *testing.T) {
	cfg := requireIsolatedFaultTestEnv(t)
	broker := cfg.KafkaConfig.HostPort
	topic := createSinglePartitionFaultTopic(t, broker, "chat_fault_crash")
	groupID := fmt.Sprintf("chat_fault_crash_grp_%d", time.Now().UnixNano())

	now := time.Now().UnixNano()
	senderID := fmt.Sprintf("U%019d", now)
	receiverID := fmt.Sprintf("U%019d", now+1)
	clientMsgID := fmt.Sprintf("fault-crash-cid-%d", now)
	convKey := model.ConversationKey(senderID, receiverID)

	t.Cleanup(func() {
		dao.GormDB.Where("conversation_key = ?", convKey).Delete(&model.Message{})
		dao.GormDB.Where("conversation_key = ?", convKey).Delete(&model.ConversationSequence{})
	})

	payload, err := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S_FAULT_CRASH",
		ClientMsgId: clientMsgID,
		Type:        message_type_enum.Text,
		Content:     "crash between mysql and commit",
		SendId:      senderID,
		SendName:    "FaultSender",
		ReceiveId:   receiverID,
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFaultMessages(t, broker, topic, payload)

	// Consumer #1: real Kafka fetch + real MySQL write, then crash before commit.
	ctx1, cancel1 := context.WithTimeout(context.Background(), 15*time.Second)
	rawReader1 := newRealFaultReader(broker, topic, groupID)
	crashingReader := &crashBeforeCommitReader{
		real:      rawReader1,
		onAttempt: cancel1,
	}
	dir1 := fakeDirectory{clients: map[string]*Client{}}
	consumeKafkaLoop(ctx1, crashingReader, func(data []byte) (processOutcome, error) {
		return safeProcessChatMessageWith(data, dir1, gormMessageStore{}, nil)
	}, 20*time.Millisecond, 50*time.Millisecond)
	_ = rawReader1.Close()

	// Verify MySQL already persisted 1 row, while Kafka offset is still uncommitted.
	var firstSaved model.Message
	if err := dao.GormDB.Where("send_id = ? AND client_msg_id = ?", senderID, clientMsgID).First(&firstSaved).Error; err != nil {
		t.Fatalf("expected row persisted in MySQL before consumer crash: %v", err)
	}
	if firstSaved.Uuid == "" || firstSaved.Seq != 1 || firstSaved.Status != message_status_enum.Saved {
		t.Fatalf("unexpected persisted row before crash: %+v", firstSaved)
	}
	if committed := fetchPartition0CommittedOffset(t, broker, groupID, topic); committed > 0 {
		t.Fatalf("expected uncommitted Kafka offset (<= 0) after pre-commit crash, got %d", committed)
	}

	// Consumer #2 restarts in the same Consumer Group: Kafka redelivers offset 0.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel2()
	rawReader2 := newRealFaultReader(broker, topic, groupID)
	defer rawReader2.Close()

	var redeliveries atomic.Int32
	reader2 := &notifyCommitReader{
		real:     rawReader2,
		onCommit: func(kafkago.Message) { cancel2() },
	}
	receiverClient := newBufferedClient(receiverID)
	dir2 := fakeDirectory{clients: map[string]*Client{receiverID: receiverClient}}

	consumeKafkaLoop(ctx2, reader2, func(data []byte) (processOutcome, error) {
		redeliveries.Add(1)
		return safeProcessChatMessageWith(data, dir2, gormMessageStore{}, nil)
	}, 20*time.Millisecond, 50*time.Millisecond)

	if got := redeliveries.Load(); got != 1 {
		t.Fatalf("expected Kafka to redeliver uncommitted message once after restart, got %d", got)
	}

	// Verify DB still has strictly 1 row and sequence did not advance to 2.
	var totalRows int64
	if err := dao.GormDB.Model(&model.Message{}).
		Where("send_id = ? AND client_msg_id = ?", senderID, clientMsgID).
		Count(&totalRows).Error; err != nil || totalRows != 1 {
		t.Fatalf("expected strictly 1 row in MySQL after redelivery, got count=%d err=%v", totalRows, err)
	}
	var seqRow model.ConversationSequence
	if err := dao.GormDB.Where("conversation_key = ?", convKey).First(&seqRow).Error; err != nil || seqRow.LastSeq != 1 {
		t.Fatalf("expected conversation_sequence.last_seq=1 without gap, got %+v err=%v", seqRow, err)
	}

	// Verify redelivered push returned the exact original message_id and seq.
	select {
	case pushed := <-receiverClient.SendBack:
		var echoed respond.GetMessageListRespond
		if err := json.Unmarshal(pushed.Message, &echoed); err != nil {
			t.Fatal(err)
		}
		if echoed.Uuid != firstSaved.Uuid || echoed.Seq != firstSaved.Seq {
			t.Fatalf("redelivery changed message identity: got uuid=%s seq=%d, want uuid=%s seq=%d",
				echoed.Uuid, echoed.Seq, firstSaved.Uuid, firstSaved.Seq)
		}
	default:
		t.Fatal("expected online recipient to receive message push on redelivery")
	}

	// Verify real Kafka broker now records committed offset = 1 (offset 0 committed).
	if committed := fetchPartition0CommittedOffset(t, broker, groupID, topic); committed != 1 {
		t.Fatalf("expected Kafka committed offset=1 after recovery commit, got %d", committed)
	}
}

// mysqlFaultTCPProxy forwards TCP connections to real local MySQL when enabled,
// and drops/refuses TCP connections when disabled to simulate a real MySQL outage.
type mysqlFaultTCPProxy struct {
	listener  net.Listener
	target    string
	available atomic.Bool

	mu    sync.Mutex
	conns map[net.Conn]struct{}
	done  chan struct{}
}

func startMySQLFaultTCPProxy(t *testing.T, targetAddr string) *mysqlFaultTCPProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen TCP fault proxy: %v", err)
	}
	p := &mysqlFaultTCPProxy{
		listener: ln,
		target:   targetAddr,
		conns:    make(map[net.Conn]struct{}),
		done:     make(chan struct{}),
	}
	p.available.Store(true)
	go p.acceptLoop()
	t.Cleanup(p.Close)
	return p
}

func (p *mysqlFaultTCPProxy) Addr() string {
	return p.listener.Addr().String()
}

func (p *mysqlFaultTCPProxy) SetAvailable(ok bool) {
	p.available.Store(ok)
	if !ok {
		p.dropActiveConnections()
	}
}

func (p *mysqlFaultTCPProxy) dropActiveConnections() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for c := range p.conns {
		_ = c.Close()
		delete(p.conns, c)
	}
}

func (p *mysqlFaultTCPProxy) track(c net.Conn) {
	p.mu.Lock()
	p.conns[c] = struct{}{}
	p.mu.Unlock()
}

func (p *mysqlFaultTCPProxy) untrack(c net.Conn) {
	p.mu.Lock()
	delete(p.conns, c)
	p.mu.Unlock()
}

func (p *mysqlFaultTCPProxy) acceptLoop() {
	for {
		clientConn, err := p.listener.Accept()
		if err != nil {
			select {
			case <-p.done:
				return
			default:
				continue
			}
		}
		if !p.available.Load() {
			_ = clientConn.Close()
			continue
		}
		upstreamConn, err := net.DialTimeout("tcp", p.target, 2*time.Second)
		if err != nil {
			_ = clientConn.Close()
			continue
		}
		p.track(clientConn)
		p.track(upstreamConn)
		go func() {
			defer func() {
				p.untrack(clientConn)
				p.untrack(upstreamConn)
				_ = clientConn.Close()
				_ = upstreamConn.Close()
			}()
			_, _ = io.Copy(upstreamConn, clientConn)
		}()
		go func() {
			defer func() {
				p.untrack(clientConn)
				p.untrack(upstreamConn)
				_ = clientConn.Close()
				_ = upstreamConn.Close()
			}()
			_, _ = io.Copy(clientConn, upstreamConn)
		}()
	}
}

func (p *mysqlFaultTCPProxy) Close() {
	select {
	case <-p.done:
		return
	default:
		close(p.done)
	}
	_ = p.listener.Close()
	p.dropActiveConnections()
}

type customDBMessageStore struct {
	db *gorm.DB
}

func (s customDBMessageStore) SaveIdempotent(message model.Message) (model.Message, bool, error) {
	return saveMessageIdempotent(s.db, message)
}

func (s customDBMessageStore) LoadGroupMembers(groupID string) ([]string, error) {
	return gormMessageStore{}.LoadGroupMembers(groupID)
}

func (s customDBMessageStore) LoadMessageByUUID(uuid string) (model.Message, error) {
	var msg model.Message
	err := s.db.Where("uuid = ?", uuid).First(&msg).Error
	return msg, err
}

func (s customDBMessageStore) EnsureRecipientSessions(model.Message, []string) {}

func (s customDBMessageStore) SaveCallEvent(message model.Message) error {
	return s.db.Create(&message).Error
}

// TestIntegrationKafkaMySQLOutageDoesNotSkipOrAdvanceOffset verifies against
// real Kafka and real MySQL:
//  1. Two messages (offset 0 and offset 1) are published to Kafka while MySQL
//     is unreachable.
//  2. The consumer fails to write offset 0 and retries in place; Kafka offset
//     is NOT committed prematurely, nor does the consumer skip offset 0 and
//     commit offset 1.
//  3. Once MySQL connectivity recovers, offset 0 and offset 1 are both
//     persisted in order (seq=1, seq=2) and Kafka committed offset advances to 2.
func TestIntegrationKafkaMySQLOutageDoesNotSkipOrAdvanceOffset(t *testing.T) {
	cfg := requireIsolatedFaultTestEnv(t)
	broker := cfg.KafkaConfig.HostPort
	topic := createSinglePartitionFaultTopic(t, broker, "chat_fault_mysql")
	groupID := fmt.Sprintf("chat_fault_mysql_grp_%d", time.Now().UnixNano())

	mysqlTarget := fmt.Sprintf("%s:%d", cfg.MysqlConfig.Host, cfg.MysqlConfig.Port)
	proxy := startMySQLFaultTCPProxy(t, mysqlTarget)
	proxyHost, proxyPort, err := net.SplitHostPort(proxy.Addr())
	if err != nil {
		t.Fatal(err)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=1s&readTimeout=1s&writeTimeout=1s",
		cfg.MysqlConfig.User, cfg.MysqlConfig.Password, proxyHost, proxyPort, cfg.MysqlConfig.DatabaseName)
	faultDB, err := gorm.Open(mysql.Open(dsn), dao.NewGormConfig())
	if err != nil {
		t.Fatalf("open fault-proxied GORM DB: %v", err)
	}
	sqlDB, err := faultDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	now := time.Now().UnixNano()
	senderID := fmt.Sprintf("U%019d", now+10)
	receiverID := fmt.Sprintf("U%019d", now+11)
	cid1 := fmt.Sprintf("fault-mysql-cid1-%d", now)
	cid2 := fmt.Sprintf("fault-mysql-cid2-%d", now)
	convKey := model.ConversationKey(senderID, receiverID)

	t.Cleanup(func() {
		dao.GormDB.Where("conversation_key = ?", convKey).Delete(&model.Message{})
		dao.GormDB.Where("conversation_key = ?", convKey).Delete(&model.ConversationSequence{})
	})

	msg1Bytes, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S_FAULT_DB",
		ClientMsgId: cid1,
		Type:        message_type_enum.Text,
		Content:     "first message during mysql outage",
		SendId:      senderID,
		SendName:    "FaultSender",
		ReceiveId:   receiverID,
	})
	msg2Bytes, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S_FAULT_DB",
		ClientMsgId: cid2,
		Type:        message_type_enum.Text,
		Content:     "second message queued behind first",
		SendId:      senderID,
		SendName:    "FaultSender",
		ReceiveId:   receiverID,
	})
	writeFaultMessages(t, broker, topic, msg1Bytes, msg2Bytes)

	// Cut off MySQL connectivity BEFORE consumer processes the queued messages.
	proxy.SetAvailable(false)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	rawReader := newRealFaultReader(broker, topic, groupID)
	defer rawReader.Close()

	var failedAttempts atomic.Int32
	outageObserved := make(chan struct{})
	var outageOnce sync.Once
	allCommitted := make(chan struct{})

	reader := &notifyCommitReader{
		real: rawReader,
		onCommit: func(msg kafkago.Message) {
			if msg.Offset == 1 {
				close(allCommitted)
				cancel()
			}
		},
	}
	store := customDBMessageStore{db: faultDB}
	dir := fakeDirectory{clients: map[string]*Client{}}

	go consumeKafkaLoop(ctx, reader, func(data []byte) (processOutcome, error) {
		outcome, procErr := safeProcessChatMessageWith(data, dir, store, nil)
		if procErr != nil {
			if failedAttempts.Add(1) >= 3 {
				outageOnce.Do(func() { close(outageObserved) })
			}
		}
		return outcome, procErr
	}, 25*time.Millisecond, 100*time.Millisecond)

	select {
	case <-outageObserved:
	case <-time.After(12 * time.Second):
		t.Fatal("timed out waiting for consumer to hit real MySQL outage retries")
	}

	// While MySQL is down: neither offset 0 nor offset 1 may be committed in Kafka,
	// and zero rows may exist in MySQL.
	if committed := fetchPartition0CommittedOffset(t, broker, groupID, topic); committed > 0 {
		t.Fatalf("Kafka offset committed prematurely while MySQL was down: committed=%d", committed)
	}
	var countDuringOutage int64
	if err := dao.GormDB.Model(&model.Message{}).
		Where("conversation_key = ?", convKey).
		Count(&countDuringOutage).Error; err != nil || countDuringOutage != 0 {
		t.Fatalf("expected 0 rows in MySQL during outage, got count=%d err=%v", countDuringOutage, err)
	}

	// Restore MySQL connectivity: consumer must recover, persist msg1 then msg2, and commit both.
	proxy.SetAvailable(true)

	select {
	case <-allCommitted:
	case <-time.After(12 * time.Second):
		t.Fatal("timed out waiting for consumer to recover and commit both messages after MySQL restored")
	}

	var persisted []model.Message
	if err := dao.GormDB.Where("conversation_key = ?", convKey).Order("seq ASC").Find(&persisted).Error; err != nil {
		t.Fatal(err)
	}
	if len(persisted) != 2 {
		t.Fatalf("expected 2 persisted messages after MySQL recovery, got %d", len(persisted))
	}
	if persisted[0].ClientMsgIDValue() != cid1 || persisted[0].Seq != 1 ||
		persisted[1].ClientMsgIDValue() != cid2 || persisted[1].Seq != 2 {
		t.Fatalf("expected strict ordered persistence [cid1@seq1, cid2@seq2], got [%s@seq%d, %s@seq%d]",
			persisted[0].ClientMsgIDValue(), persisted[0].Seq,
			persisted[1].ClientMsgIDValue(), persisted[1].Seq)
	}
	if committed := fetchPartition0CommittedOffset(t, broker, groupID, topic); committed != 2 {
		t.Fatalf("expected Kafka committed offset=2 after recovery, got %d", committed)
	}
}

type customTopicDLQRecorder struct {
	writer *kafkago.Writer
}

func (r customTopicDLQRecorder) RecordDeadLetter(ctx context.Context, msg kafkago.Message, outcome processOutcome, cause error) (string, error) {
	return r.writer.Topic, r.writer.WriteMessages(ctx, kafkago.Message{
		Key:   msg.Key,
		Value: msg.Value,
		Headers: []kafkago.Header{
			{Key: "original_offset", Value: []byte(strconv.FormatInt(msg.Offset, 10))},
			{Key: "failure_reason", Value: []byte(cause.Error())},
			{Key: "client_msg_id", Value: []byte(outcome.ClientMsgID)},
		},
	})
}

// TestIntegrationKafkaUnrecoverableMessageDeadLetteredWithoutBlocking verifies
// against real Kafka and real MySQL that an unrecoverable message already in
// Kafka is recorded to a real DLQ topic (not silently dropped) and does not
// block subsequent valid messages in the same partition.
func TestIntegrationKafkaUnrecoverableMessageDeadLetteredWithoutBlocking(t *testing.T) {
	cfg := requireIsolatedFaultTestEnv(t)
	broker := cfg.KafkaConfig.HostPort
	topic := createSinglePartitionFaultTopic(t, broker, "chat_fault_dlq_main")
	dlqTopic := createSinglePartitionFaultTopic(t, broker, "chat_fault_dlq_dead")
	groupID := fmt.Sprintf("chat_fault_dlq_grp_%d", time.Now().UnixNano())

	now := time.Now().UnixNano()
	senderID := fmt.Sprintf("U%019d", now+20)
	receiverID := fmt.Sprintf("U%019d", now+21)
	badCID := fmt.Sprintf("fault-dlq-bad-%d", now)
	goodCID := fmt.Sprintf("fault-dlq-good-%d", now)
	convKey := model.ConversationKey(senderID, receiverID)

	t.Cleanup(func() {
		dao.GormDB.Where("conversation_key = ?", convKey).Delete(&model.Message{})
		dao.GormDB.Where("conversation_key = ?", convKey).Delete(&model.ConversationSequence{})
	})

	// Offset 0: unrecoverable message (file_type exceeds char(10) schema constraint).
	badBytes, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S_FAULT_DLQ",
		ClientMsgId: badCID,
		Type:        message_type_enum.File,
		Url:         "/static/files/a.pdf",
		FileType:    "application/vnd.unrecoverable-too-long",
		FileName:    "a.pdf",
		FileSize:    "10KB",
		SendId:      senderID,
		SendName:    "FaultSender",
		ReceiveId:   receiverID,
	})
	// Offset 1: valid chat message right behind offset 0 in the same partition.
	goodBytes, _ := json.Marshal(request.ChatMessageRequest{
		SessionId:   "S_FAULT_DLQ",
		ClientMsgId: goodCID,
		Type:        message_type_enum.Text,
		Content:     "valid message behind unrecoverable one",
		SendId:      senderID,
		SendName:    "FaultSender",
		ReceiveId:   receiverID,
	})
	writeFaultMessages(t, broker, topic, badBytes, goodBytes)

	dlqWriter := &kafkago.Writer{
		Addr:         kafkago.TCP(broker),
		Topic:        dlqTopic,
		Balancer:     &kafkago.LeastBytes{},
		RequiredAcks: kafkago.RequireAll,
		WriteTimeout: 5 * time.Second,
	}
	defer dlqWriter.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rawReader := newRealFaultReader(broker, topic, groupID)
	defer rawReader.Close()

	reader := &notifyCommitReader{
		real: rawReader,
		onCommit: func(msg kafkago.Message) {
			if msg.Offset == 1 {
				cancel()
			}
		},
	}
	dir := fakeDirectory{clients: map[string]*Client{}}
	consumeKafkaLoopWithDLQ(ctx, reader, customTopicDLQRecorder{writer: dlqWriter}, func(data []byte) (processOutcome, error) {
		return safeProcessChatMessageWith(data, dir, gormMessageStore{}, nil)
	}, 20*time.Millisecond, 50*time.Millisecond)

	// 1. Verify offset 1 was NOT blocked and was persisted to MySQL with seq=1.
	var saved []model.Message
	if err := dao.GormDB.Where("conversation_key = ?", convKey).Order("seq ASC").Find(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || saved[0].ClientMsgIDValue() != goodCID || saved[0].Seq != 1 {
		t.Fatalf("expected valid message behind poison pill to persist at seq=1, got %+v", saved)
	}

	// 2. Verify offset 0 was NOT silently dropped: read it back from the real DLQ topic.
	dlqReader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:     []string{broker},
		Topic:       dlqTopic,
		Partition:   0,
		StartOffset: kafkago.FirstOffset,
		MaxWait:     200 * time.Millisecond,
	})
	defer dlqReader.Close()

	dlqCtx, dlqCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer dlqCancel()
	dlqMsg, err := dlqReader.ReadMessage(dlqCtx)
	if err != nil {
		t.Fatalf("expected dead-lettered message in real DLQ topic %s: %v", dlqTopic, err)
	}
	if !strings.Contains(string(dlqMsg.Value), badCID) {
		t.Fatalf("unexpected DLQ payload: %s", string(dlqMsg.Value))
	}

	// 3. Verify main-topic committed offset advanced past both messages to 2.
	if committed := fetchPartition0CommittedOffset(t, broker, groupID, topic); committed != 2 {
		t.Fatalf("expected main topic committed offset=2, got %d", committed)
	}
}
