package main

import (
	"be-beautiful-bot/config"
	"be-beautiful-bot/internal/handlers"
	"context"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		return
	}

	c := config.InitConfig()
	if c.TelegramBotToken == "" {
		log.Fatal("Токен Телеграм Бота Не Найден! Проверьте наличие токена в .env файле!")
	}

	b, err := bot.New(
		c.TelegramBotToken,
		bot.WithMiddlewares(loggingMiddleware),
		bot.WithDefaultHandler(handlers.DefaultHandler))
	if err != nil {
		log.Fatal("Ошибка создания Бота: ", err)
	}
	b.Start(context.Background())
	log.Println("[APP] Бот запущен!", b.ID())
}

func loggingMiddleware(next bot.HandlerFunc) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message != nil {
			log.Printf("Сообщение от %s: %s", update.Message.From.Username, update.Message.Text)
		}
		next(ctx, b, update) // передаём дальше по цепочке
	}
}
