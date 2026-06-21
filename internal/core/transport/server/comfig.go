package core_server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type ServerConfig struct {
	ADDR     string         `envconfig:"ADDR" required:"true"`
	TIMEZONE *time.Location `envconfig:"TIMEZONE" default:"UTC"`
	TIMEOUT  time.Duration  `envconfig:"TIMEOUT" default:"10s"`
}

func newServerConfig() (ServerConfig, error) {
	var conf ServerConfig
	if err := envconfig.Process("SERVER", &conf); err != nil {
		return ServerConfig{}, fmt.Errorf("error to read server config: %w", err)
	}

	return conf, nil
}

func MustNewServerConfig() ServerConfig {
	conf, err := newServerConfig()
	if err != nil {
		panic(err)
	}
	return conf
}
