package config

import (
	"log"
	"sync"

	"github.com/caarlos0/env/v11"
)

var (
	once sync.Once
	cfg  Config
)

type (
	Config struct {
		GRPC GRPC `envPrefix:"GRPC_"`
		Log  Log  `envPrefix:"LOG_"`
		DB   DB   `envPrefix:"DB_"`
		RPC  RPC  `envPrefix:"RPC_"`
	}
	GRPC struct {
		Port string `env:"PORT" envDefault:":50051"`
	}
	Log struct {
		Level string `env:"LEVEL" envDefault:"info"`
	}
	DB struct {
		URL string `env:"URL,required"`
	}
	RPC struct {
		NotificationServiceURL string `env:"NOTIFICATION_SERVICE_URL" envDefault:"localhost:8080"`
	}
)

func Inst() *Config {
	once.Do(func() {
		err := env.Parse(&cfg)
		if err != nil {
			log.Fatalf("Failed to parse environment variables: %v", err)
		}
	})
	return &cfg
}
