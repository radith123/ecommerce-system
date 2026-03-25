package infra

import (
	"encoding/json"
	"github.com/segmentio/kafka-go"
)

func NewKafkaReader() *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "order.created",
		GroupID: "inventory-group",
	})
}

func NewDLQProducer() *kafka.Writer {
	return &kafka.Writer{
		Addr:  kafka.TCP("localhost:9092"),
		Topic: "order.failed",
	}
}

func KafkaMessage(key, value []byte) kafka.Message {
	return kafka.Message{
		Key:   key,
		Value: value,
	}
}

func Decode(data []byte, v any) error {
	return json.Unmarshal(data, v)
}