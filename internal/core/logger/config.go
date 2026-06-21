package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type LoggerConfig struct {
	FOLDER string `envconfig:"FOLDER" required:"true"`
	LEVEL  string `envconfig:"LEVEL" default:"DEBUG"`
}

func newLoggerConfig() (LoggerConfig, error) {
	var conf LoggerConfig
	if err := envconfig.Process("LOGGER", &conf); err != nil {
		return LoggerConfig{}, fmt.Errorf("failed to read env logger: %w", err)
	}

	return conf, nil
}

func MustNewLoggerConfig() LoggerConfig {
	conf, err := newLoggerConfig()
	if err != nil {
		panic(err)
	}

	return conf
}
