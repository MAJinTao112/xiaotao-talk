package chat

import (
	"context"
	"errors"
	"strconv"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/zlog"
)

type kafkaConsumer interface {
	FetchMessage(ctx context.Context) (kafkago.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafkago.Message) error
}

// deadLetterRecorder persists confirmed unrecoverable messages to a dead-letter
// destination before their main-topic offset is committed so they are neither
// retried forever nor silently discarded.
type deadLetterRecorder interface {
	RecordDeadLetter(ctx context.Context, msg kafkago.Message, outcome processOutcome, cause error) (destination string, err error)
}

type kafkaDeadLetterRecorder struct{}

func (kafkaDeadLetterRecorder) RecordDeadLetter(
	ctx context.Context,
	msg kafkago.Message,
	outcome processOutcome,
	cause error,
) (string, error) {
	writer := kafka.KafkaService.DLQWriter
	if writer == nil {
		return "", errors.New("Kafka DLQ writer is not initialized")
	}
	headers := []kafkago.Header{
		{Key: "original_topic", Value: []byte(msg.Topic)},
		{Key: "original_partition", Value: []byte(strconv.Itoa(msg.Partition))},
		{Key: "original_offset", Value: []byte(strconv.FormatInt(msg.Offset, 10))},
		{Key: "failure_reason", Value: []byte(cause.Error())},
		{Key: "failed_at", Value: []byte(time.Now().UTC().Format(time.RFC3339Nano))},
	}
	if outcome.SendID != "" {
		headers = append(headers, kafkago.Header{Key: "send_id", Value: []byte(outcome.SendID)})
	}
	if outcome.ReceiveID != "" {
		headers = append(headers, kafkago.Header{Key: "receive_id", Value: []byte(outcome.ReceiveID)})
	}
	if outcome.SessionID != "" {
		headers = append(headers, kafkago.Header{Key: "session_id", Value: []byte(outcome.SessionID)})
	}
	if outcome.ClientMsgID != "" {
		headers = append(headers, kafkago.Header{Key: "client_msg_id", Value: []byte(outcome.ClientMsgID)})
	}
	return writer.Topic, writer.WriteMessages(ctx, kafkago.Message{
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: headers,
	})
}

const (
	defaultKafkaRetryBase = 200 * time.Millisecond
	defaultKafkaRetryMax  = 5 * time.Second
)

// KafkaServer only owns consumption; both transports share the online hub.
type KafkaServer struct{}

var KafkaChatServer = &KafkaServer{}

// Start consumes chat messages using explicit manual commits:
// FetchMessage -> persist & deliver -> CommitMessages.
// Transient persistence failures are retried in-place without skipping the
// message or committing later offsets in the same partition. Confirmed
// unrecoverable messages are persisted to the DLQ topic, logged explicitly,
// and then committed so they cannot block subsequent messages.
func (*KafkaServer) Start(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	consumeKafkaLoopWithDLQ(
		ctx,
		kafka.KafkaService.ChatReader,
		kafkaDeadLetterRecorder{},
		func(data []byte) (processOutcome, error) {
			return safeProcessChatMessage(data, onlineClients)
		},
		defaultKafkaRetryBase,
		defaultKafkaRetryMax,
	)
}

func consumeKafkaLoop(
	ctx context.Context,
	reader kafkaConsumer,
	process func([]byte) (processOutcome, error),
	baseBackoff time.Duration,
	maxBackoff time.Duration,
) {
	consumeKafkaLoopWithDLQ(ctx, reader, nil, process, baseBackoff, maxBackoff)
}

func consumeKafkaLoopWithDLQ(
	ctx context.Context,
	reader kafkaConsumer,
	dlq deadLetterRecorder,
	process func([]byte) (processOutcome, error),
	baseBackoff time.Duration,
	maxBackoff time.Duration,
) {
	if baseBackoff <= 0 {
		baseBackoff = defaultKafkaRetryBase
	}
	if maxBackoff < baseBackoff {
		maxBackoff = baseBackoff
	}

	fetchBackoff := baseBackoff
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			zlog.Error("Kafka fetch failed",
				zap.String("event", "chat_kafka_fetch_failed"),
				zap.Error(err),
			)
			if !sleepWithContext(ctx, fetchBackoff) {
				return
			}
			fetchBackoff = nextBackoff(fetchBackoff, maxBackoff)
			continue
		}
		fetchBackoff = baseBackoff

		outcome, ok := processUntilReadyToCommit(ctx, msg, dlq, process, baseBackoff, maxBackoff)
		if !ok {
			return
		}
		if !commitWithRetry(ctx, reader, msg, outcome, baseBackoff, maxBackoff) {
			return
		}
	}
}

func processUntilReadyToCommit(
	ctx context.Context,
	msg kafkago.Message,
	dlq deadLetterRecorder,
	process func([]byte) (processOutcome, error),
	baseBackoff time.Duration,
	maxBackoff time.Duration,
) (processOutcome, bool) {
	backoff := baseBackoff
	for {
		outcome, err := process(msg.Value)
		if err == nil {
			return outcome, true
		}
		if isPermanentMessageError(err) {
			dlqDest, ok := recordDeadLetterWithRetry(ctx, dlq, msg, outcome, err, baseBackoff, maxBackoff)
			if !ok {
				return outcome, false
			}
			disposition := "logged_without_dlq"
			if dlq != nil {
				disposition = "dead_letter_topic"
			}
			zlog.Error("Kafka message permanently unrecoverable, recorded disposition and advancing offset",
				append(kafkaLogFields(msg, outcome),
					zap.String("event", "chat_msg_dead_lettered"),
					zap.String("disposition", disposition),
					zap.String("dlq_topic", dlqDest),
					zap.Error(err),
				)...,
			)
			return outcome, true
		}
		zlog.Error("Kafka message persistence failed, retrying without commit",
			append(kafkaLogFields(msg, outcome),
				zap.String("event", "chat_msg_consume_retry"),
				zap.Error(err),
			)...,
		)
		if !sleepWithContext(ctx, backoff) {
			return outcome, false
		}
		backoff = nextBackoff(backoff, maxBackoff)
	}
}

func recordDeadLetterWithRetry(
	ctx context.Context,
	dlq deadLetterRecorder,
	msg kafkago.Message,
	outcome processOutcome,
	cause error,
	baseBackoff time.Duration,
	maxBackoff time.Duration,
) (string, bool) {
	if dlq == nil {
		return "", true
	}
	backoff := baseBackoff
	for {
		if dest, err := dlq.RecordDeadLetter(ctx, msg, outcome, cause); err == nil {
			return dest, true
		} else {
			if ctx.Err() != nil {
				return "", false
			}
			zlog.Error("Kafka DLQ write failed, retrying before committing main offset",
				append(kafkaLogFields(msg, outcome),
					zap.String("event", "chat_msg_dlq_retry"),
					zap.Error(err),
				)...,
			)
			if !sleepWithContext(ctx, backoff) {
				return "", false
			}
			backoff = nextBackoff(backoff, maxBackoff)
		}
	}
}

func commitWithRetry(
	ctx context.Context,
	reader kafkaConsumer,
	msg kafkago.Message,
	outcome processOutcome,
	baseBackoff time.Duration,
	maxBackoff time.Duration,
) bool {
	backoff := baseBackoff
	for {
		if err := reader.CommitMessages(ctx, msg); err == nil {
			zlog.Info("chat message kafka offset committed",
				append(kafkaLogFields(msg, outcome),
					zap.String("event", "chat_msg_offset_committed"),
				)...,
			)
			return true
		} else {
			if ctx.Err() != nil {
				return false
			}
			zlog.Error("Kafka offset commit failed, retrying",
				append(kafkaLogFields(msg, outcome),
					zap.String("event", "chat_msg_offset_commit_retry"),
					zap.Error(err),
				)...,
			)
			if !sleepWithContext(ctx, backoff) {
				return false
			}
			backoff = nextBackoff(backoff, maxBackoff)
		}
	}
}

func kafkaLogFields(msg kafkago.Message, outcome processOutcome) []zap.Field {
	fields := []zap.Field{
		zap.Int("partition", msg.Partition),
		zap.Int64("offset", msg.Offset),
	}
	if outcome.SendID != "" {
		fields = append(fields, zap.String("send_id", outcome.SendID))
	}
	if outcome.ReceiveID != "" {
		fields = append(fields, zap.String("receive_id", outcome.ReceiveID))
	}
	if outcome.SessionID != "" {
		fields = append(fields, zap.String("session_id", outcome.SessionID))
	}
	if outcome.ConversationKey != "" {
		fields = append(fields, zap.String("conversation_key", outcome.ConversationKey))
	}
	if outcome.ClientMsgID != "" {
		fields = append(fields, zap.String("client_msg_id", outcome.ClientMsgID))
	}
	if outcome.MessageID != "" {
		fields = append(fields, zap.String("message_id", outcome.MessageID))
	}
	if outcome.Seq > 0 {
		fields = append(fields, zap.Int64("seq", outcome.Seq))
	}
	if outcome.Persisted {
		fields = append(fields,
			zap.Bool("persisted", outcome.Persisted),
			zap.Bool("duplicate", outcome.Duplicate),
		)
	}
	return fields
}

func nextBackoff(current, max time.Duration) time.Duration {
	next := current * 2
	if next > max {
		return max
	}
	return next
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
