package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	LogLevel  string        `yaml:"log_level" env:"LOG_LEVEL" env-default:"DEBUG"`
	Address   string        `yaml:"auth_address" env:"AUTH_ADDRESS" env-default:":28084"`
	DBAddress string        `yaml:"db_address" env:"DB_ADDRESS" env-default:"postgres://postgres:password@postgres:5432/postgres"`
	TokenTTL  time.Duration `yaml:"token_ttl" env:"TOKEN_TTL" env-default:"2m"`
	Admin     AdminConfig   `yaml:"admin"`
	JWT       JWTConfig     `yaml:"jwt"`
}

type AdminConfig struct {
	Username string `yaml:"admin_user" env:"ADMIN_USER" env-default:"admin"`
	Password string `yaml:"admin_password" env:"ADMIN_PASSWORD"`
}

type JWTConfig struct {
	SecretKey string `yaml:"jwt_secret_key" env:"JWT_SECRET_KEY"`
	Issuer    string `yaml:"jwt_issuer" env:"JWT_ISSUER" env-default:"yadro-course-api"`
}

func MustLoad(configPath string) Config {
	var cfg Config

	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			log.Printf("cannot read config %q: %s", configPath, err)
		}
		return cfg
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("error reading environment variables: %v", err)
	}

	return cfg
}
