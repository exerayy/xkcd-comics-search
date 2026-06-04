package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPConfig struct {
	Address string        `yaml:"address" env:"API_ADDRESS" env-default:"localhost:28080"`
	Timeout time.Duration `yaml:"timeout" env:"API_TIMEOUT" env-default:"5s"`
}

type Config struct {
	LogLevel          string     `yaml:"log_level" env:"LOG_LEVEL" env-default:"DEBUG"`
	SearchConcurrency int        `yaml:"search_concurrency" env:"SEARCH_CONCURRENCY" env-default:"10"`
	SearchRate        int        `yaml:"search_rate" env:"SEARCH_RATE" env-default:"100"`
	HTTPConfig        HTTPConfig `yaml:"api_server"`
	WordsAddress      string     `yaml:"words_address" env:"WORDS_ADDRESS" env-default:"words:28081"`
	UpdateAddress     string     `yaml:"update_address" env:"UPDATE_ADDRESS" env-default:"update:28082"`
	SearchAddress     string     `yaml:"search_address" env:"SEARCH_ADDRESS" env-default:"search:28083"`
	AuthAddress       string     `yaml:"auth_address" env:"AUTH_ADDRESS" env-default:"auth:28084"`
}

func MustLoad(configPath string) Config {
	var cfg Config

	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			log.Fatalf("cannot read config %q: %s", configPath, err)
		}
		return cfg
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("error reading environment variables: %v", err)
	}
	return cfg
}
