package config

import (
	"fmt"

	wbfconfig "github.com/wb-go/wbf/config"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	HTTP     HTTPConfig     `mapstructure:"http"`
	Postgres PostgresConfig `mapstructure:"postgres"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Logger   LoggerConfig   `mapstructure:"logger"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"`
}

type HTTPConfig struct {
	Port    string `mapstructure:"port"`
	BaseURL string `mapstructure:"base_url"`
}

type PostgresConfig struct {
	DSN         string `mapstructure:"dsn"`
	MaxPoolSize int32  `mapstructure:"max_pool_size"`
}

type RedisConfig struct {
	Address  string `mapstructure:"address"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	TTL      int    `mapstructure:"ttl_seconds"`
}

type LoggerConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

func Load(path string) (*Config, error) {
	cfg := wbfconfig.New()

	if err := cfg.LoadConfigFiles(path); err != nil {
		return nil, fmt.Errorf("load config file: %w", err)
	}

	cfg.EnableEnv("APP")

	var c Config
	if err := cfg.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if c.HTTP.Port == "" {
		c.HTTP.Port = "8080"
	}
	if c.HTTP.BaseURL == "" {
		c.HTTP.BaseURL = fmt.Sprintf("http://localhost:%s", c.HTTP.Port)
	}
	if c.Redis.TTL == 0 {
		c.Redis.TTL = 300
	}
	if c.Logger.Level == "" {
		c.Logger.Level = "info"
	}

	return &c, nil
}
