package kafka

import (
	"errors"
	"testing"

	"github.com/segmentio/kafka-go"
)

func TestChatTopicReady(t *testing.T) {
	const name = "chat_message"
	partition := kafka.Partition{Leader: kafka.Broker{Host: "broker", Port: 9092}}
	cases := []struct {
		name  string
		topic kafka.Topic
		ready bool
		err   error
	}{
		{name: "missing", topic: kafka.Topic{Name: name, Error: kafka.UnknownTopicOrPartition}},
		{name: "no partitions", topic: kafka.Topic{Name: name}},
		{name: "leader unassigned", topic: kafka.Topic{Name: name, Partitions: []kafka.Partition{{}}}},
		{name: "ready", topic: kafka.Topic{Name: name, Partitions: []kafka.Partition{partition}}, ready: true},
		{name: "authorization failure", topic: kafka.Topic{Name: name, Error: kafka.TopicAuthorizationFailed}, err: kafka.TopicAuthorizationFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ready, err := chatTopicReady(&kafka.MetadataResponse{Topics: []kafka.Topic{tc.topic}}, name)
			if ready != tc.ready || !errors.Is(err, tc.err) {
				t.Fatalf("chatTopicReady() = %t, %v; want %t, %v", ready, err, tc.ready, tc.err)
			}
		})
	}
}
