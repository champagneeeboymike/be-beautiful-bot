package config

import "os"

type Config struct {
	TelegramBotToken string
	TelegramUsername string
}

func InitConfig() *Config {
	return &Config{
		TelegramBotToken: os.Getenv("TG_BOT_TOKEN"),
		TelegramUsername: os.Getenv("TG_USERNAME"),
	}
}
