package handler

import (
	"context"
	"pigeon/internal/di"
	telegramservice "pigeon/internal/service/telegram_service"
)

func Background(ctx context.Context) {
	container := di.GetGlobalContainer()
	telegramBots := container.GetServices(di.TelegramBots)
	telegramBots.(map[string]*telegramservice.TelegramBot)["pigeon"].StartPolling()
}
