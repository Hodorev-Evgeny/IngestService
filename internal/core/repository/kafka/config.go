package core_kafka

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type ProducerKafkaConfig struct {
	ADDRESS      string `envconfig:"ADDRESS" required:"true"`
	FLASHTIMEOUT int    `envconfig:"FLASHT_TIMEOUT" required:"true"`
}

func NewProducerKafkaConfig() (ProducerKafkaConfig, error) {
	var config ProducerKafkaConfig
	if envconfig.Process("KAFKA", &config) != nil {
		return config, fmt.Errorf("error when try get environment variables")
	}

	return config, nil
}

func MustProducerKafkaConfig() ProducerKafkaConfig {
	config, err := NewProducerKafkaConfig()
	if err != nil {
		panic(err)
	}

	return config
}
