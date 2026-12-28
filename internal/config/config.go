package config

import "github.com/fandevtianldiii/GoBlog/internal/env"

type Config struct {
	Server interface{}
	DB     DBConfig
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	DBUrl    string
}

func LoadConfig() (*Config, error) {
	return &Config{
		DB: DBConfig{
			Host:     env.GetStringValue("DB_HOST", "localhost"),
			Port:     env.GetIntValue("DB_PORT", 5432),
			User:     env.GetStringValue("DB_USER", "user"),
			Password: env.GetStringValue("DB_PASSWORD", "password"),
			DBName:   env.GetStringValue("DB_NAME", "testdb"),
			DBUrl:    env.GetStringValue("DB_URL", "sqlite:///testdb.db"),
		},
	}, nil
}
