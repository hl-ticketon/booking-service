package config

import (
	"log"
	"sync"
	"time"

	"github.com/caarlos0/env/v11"
)

var (
	once sync.Once
	cfg  Config
)

type (
	Config struct {
		GRPC          GRPC          `envPrefix:"GRPC_"`
		Log           Log           `envPrefix:"LOG_"`
		DB            DB            `envPrefix:"DB_"`
		RPC           RPC           `envPrefix:"RPC_"`
		Kafka         KafkaConfig   `envPrefix:"KAFKA_"`
		BookingExpiry time.Duration `env:"BOOKING_EXPIRY" envDefault:"10m"`
		Payment       Payment       `envPrefix:"PAYMENT_"`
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
		UserServiceURL         string `env:"USER_SERVICE_URL" envDefault:"localhost:50051"`
		OrganizationServiceURL string `env:"ORGANIZATION_SERVICE_URL" envDefault:"localhost:50051"`
		EventServiceURL        string `env:"EVENT_SERVICE_URL" envDefault:"localhost:50051"`
	}
	KafkaConfig struct {
		ProducerBrokers []string `env:"PRODUCER_BROKERS" envSeparator:","`
		ProducerTopic   string   `env:"PRODUCER_TOPIC" envDefault:"event-events"`
		ConsumerBrokers []string `env:"CONSUMER_BROKERS" envSeparator:","`
		ConsumerTopic   string   `env:"CONSUMER_TOPIC" envDefault:"event-events"`
		ConsumerGroup   string   `env:"CONSUMER_GROUP" envDefault:"booking-service-group"`
	}
	Payment struct {
		StripeAPIKey string `env:"STRIPE_API_KEY,required"`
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
