package config

import "os"

type Config struct {
	Port        string
	AuthBaseURL string
	RedisAddr   string
	LogLevel    string
}

func Load() Config {
	port := os.Getenv("TASKS_PORT")
	if port == "" {
		port = "8082"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	return Config{
		Port:        port,
		AuthBaseURL: os.Getenv("AUTH_BASE_URL"),
		RedisAddr:   os.Getenv("REDIS_ADDR"),
		LogLevel:    logLevel,
	}
}
