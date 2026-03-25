package infra

import (
    "context"

    "github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
    writer *kafka.Writer
}

func NewKafkaProducer(brokers []string) *KafkaProducer {
    return &KafkaProducer{
        writer: &kafka.Writer{
            Addr:     kafka.TCP(brokers...),
            Topic:    "order.created",
            Balancer: &kafka.LeastBytes{},
        },
    }
}

func (k *KafkaProducer) Publish(ctx context.Context, key, value []byte) error {
    return k.writer.WriteMessages(ctx, kafka.Message{
        Key:   key,
        Value: value,
    })
}