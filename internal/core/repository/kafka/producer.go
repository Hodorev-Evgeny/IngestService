package core_kafka

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type Producer interface {
	Produce(topic string, msg []byte) error
	Close()
}

type KafkaProducer struct {
	producer *kafka.Producer
	cfg      ProducerKafkaConfig
}

func NewKafkaProducer(
	cfg ProducerKafkaConfig,
) (*KafkaProducer, error) {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": cfg.ADDRESS,
	})

	if err != nil {
		return nil, fmt.Errorf("error creating kafka producer: %w", err)
	}

	return &KafkaProducer{
		producer: producer,
		cfg:      cfg,
	}, nil
}

func (p *KafkaProducer) Produce(topic string, msg []byte) error {
	kafkaMsg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic: &topic,
		},
		Value: msg,
	}
	if err := p.producer.Produce(kafkaMsg, nil); err != nil {
		return fmt.Errorf("error sending message to kafka: %w", err)
	}

	ch := make(chan kafka.Event)

	e := <-ch
	switch e.(type) {
	case *kafka.Message:
		return nil
	case kafka.Error:
		return e.(kafka.Error)
	default:
		return UnknownError
	}
}

func (p *KafkaProducer) Close() {
	p.producer.Flush(p.cfg.FLASHTIMEOUT)
	p.producer.Close()
}
