package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string) *Producer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{writer: writer}
}

func (p *Producer) SendMessage(topic string, key, value []byte) error {
	msg := kafka.Message{
		Topic: topic,
		Key:   key,
		Value: value,
	}
	err := p.writer.WriteMessages(context.Background(), msg)
	if err != nil {
		return err
	}
	log.Printf("Message sent to topic %s: %s=%s", topic, string(key), string(value))
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
