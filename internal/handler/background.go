package handler

import (
	"context"
	"pigeon/internal/di"
	telegramservice "pigeon/internal/service/telegram_service"
)

func Background(ctx context.Context) {
	RunTelegramBot(ctx)
}

func RunTelegramBot(ctx context.Context) {
	container := di.GetGlobalContainer()
	telegramBots := container.GetServices(di.TelegramBots)
	if p, ok := telegramBots.(map[string]*telegramservice.TelegramBot)["pigeon"]; ok {
		p.StartPolling()
	}
}
