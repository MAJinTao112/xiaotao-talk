package kafka

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"

	myconfig "xiaotao-talk/internal/config"
	"xiaotao-talk/pkg/zlog"
)

type kafkaService struct {
	ChatWriter *kafka.Writer
	ChatReader *kafka.Reader
	DLQWriter  *kafka.Writer
	DLQTopic   string
}

var KafkaService = new(kafkaService)

// KafkaInit 初始化kafka
func (k *kafkaService) KafkaInit() error {
	kafkaConfig := myconfig.GetConfig().KafkaConfig
	if err := prepareChatTopic(kafkaConfig.HostPort, kafkaConfig.ChatTopic); err != nil {
		return err
	}
	dlqTopic := kafkaConfig.ChatTopic + "_dlq"
	if err := prepareChatTopic(kafkaConfig.HostPort, dlqTopic); err != nil {
		return err
	}
	k.DLQTopic = dlqTopic
	k.ChatWriter = &kafka.Writer{
		Addr:                   kafka.TCP(kafkaConfig.HostPort),
		Topic:                  kafkaConfig.ChatTopic,
		Balancer:               &kafka.Hash{},
		WriteTimeout:           kafkaConfig.Timeout * time.Second,
		RequiredAcks:           kafka.RequireAll,
		AllowAutoTopicCreation: true,
	}
	k.DLQWriter = &kafka.Writer{
		Addr:                   kafka.TCP(kafkaConfig.HostPort),
		Topic:                  dlqTopic,
		Balancer:               &kafka.LeastBytes{},
		WriteTimeout:           kafkaConfig.Timeout * time.Second,
		RequiredAcks:           kafka.RequireAll,
		AllowAutoTopicCreation: true,
	}
	k.ChatReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:               []string{kafkaConfig.HostPort},
		Topic:                 kafkaConfig.ChatTopic,
		CommitInterval:        0, // synchronous explicit CommitMessages only after persistence succeeds
		GroupID:               "chat",
		WatchPartitionChanges: true,
		// Keep messages published before a new group completes its first join.
		// Partitions with committed offsets continue from those offsets.
		StartOffset: kafka.FirstOffset,
	})
	return nil
}

// A consumer must see the chat partitions before joining its group. Relying on
// the first write to create the topic can leave kafka-go assigned zero partitions.
func prepareChatTopic(address, topic string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	client := &kafka.Client{Addr: kafka.TCP(address)}
	request := &kafka.MetadataRequest{Topics: []string{topic}}
	metadata, err := client.Metadata(ctx, request)
	if err != nil {
		return fmt.Errorf("read Kafka topic %q: %w", topic, err)
	}
	if ready, err := chatTopicReady(metadata, topic); ready || err != nil {
		return err
	}

	controller := client.Addr
	if broker := metadata.Controller; broker.Host != "" {
		controller = kafka.TCP(net.JoinHostPort(broker.Host, strconv.Itoa(broker.Port)))
	}
	created, err := client.CreateTopics(ctx, &kafka.CreateTopicsRequest{
		Addr: controller,
		Topics: []kafka.TopicConfig{{
			Topic: topic, NumPartitions: -1, ReplicationFactor: -1, // use broker defaults
		}},
	})
	if err == nil {
		err = created.Errors[topic]
	}
	if err != nil && !errors.Is(err, kafka.TopicAlreadyExists) {
		return fmt.Errorf("create Kafka topic %q: %w", topic, err)
	}

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for Kafka topic %q partitions: %w", topic, ctx.Err())
		case <-ticker.C:
			metadata, err = client.Metadata(ctx, request)
			if err == nil {
				if ready, topicErr := chatTopicReady(metadata, topic); ready || topicErr != nil {
					return topicErr
				}
			}
		}
	}
}

func chatTopicReady(metadata *kafka.MetadataResponse, topic string) (bool, error) {
	for _, item := range metadata.Topics {
		if item.Name != topic || errors.Is(item.Error, kafka.UnknownTopicOrPartition) {
			continue
		}
		if item.Error != nil {
			return false, fmt.Errorf("Kafka topic %q: %w", topic, item.Error)
		}
		for _, partition := range item.Partitions {
			if partition.Error != nil || partition.Leader.Host == "" {
				return false, nil
			}
		}
		return len(item.Partitions) > 0, nil
	}
	return false, nil
}

func (k *kafkaService) KafkaClose() {
	if k.ChatWriter != nil {
		if err := k.ChatWriter.Close(); err != nil {
			zlog.Error(err.Error())
		}
	}
	if k.DLQWriter != nil {
		if err := k.DLQWriter.Close(); err != nil {
			zlog.Error(err.Error())
		}
	}
	if k.ChatReader != nil {
		if err := k.ChatReader.Close(); err != nil {
			zlog.Error(err.Error())
		}
	}
}
