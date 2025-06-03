package telegramservice

import (
	"encoding/json"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramBot struct {
	Name      string
	Bot       *tgbotapi.BotAPI
	ChatID    []string
	UserState map[int64]*UserState
	Handler   *Handler // 指令管理層
}

// 初始化單一 bot
func NewTelegramBot(name, token string, chatID []string, handler *Handler) (*TelegramBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	return &TelegramBot{
		Name:      name,
		Bot:       bot,
		ChatID:    chatID,
		UserState: make(map[int64]*UserState, 0),
		Handler:   handler,
	}, nil
}

// 發送訊息
func (t *TelegramBot) SendMessage(chatID int64, text string, keyboard tgbotapi.ReplyKeyboardMarkup, parseMode string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if parseMode == "" || parseMode == "Markdown" {
		msg.ParseMode = "Markdown"
	} else {
		msg.ParseMode = parseMode
	}

	if len(keyboard.Keyboard) == 0 {
		msg.ReplyMarkup = tgbotapi.ReplyKeyboardRemove{RemoveKeyboard: true}
	} else {
		msg.ReplyMarkup = keyboard
	}

	_, err := t.Bot.Send(msg)
	if err != nil {
		fmt.Println("發送訊息錯誤", err)
	}
}

// 啟動 polling
func (t *TelegramBot) StartPolling() {
	go func() {
		u := tgbotapi.NewUpdate(0)
		u.Timeout = 60
		updates := t.Bot.GetUpdatesChan(u)
		for update := range updates {
			if update.Message != nil {
				chatID := update.Message.Chat.ID
				// 交給 handler 處理
				reply := t.Handler.HandleMessage(update.Message)
				t.SendMessage(chatID, reply.Text, reply.Keyboard, reply.ParseMode)
			}
		}
	}()
}

// callback 處理
func (t *TelegramBot) HandleCallback(merchantCallbackItem MerchantCallbackItem) {
	resultJSON, _ := json.Marshal(merchantCallbackItem)
	for key, v := range t.Handler.GroupUserState {
		if v.Step == StepWaitCallback && v.Merchant == merchantCallbackItem.Account {
			v.reset()
			t.SendMessage(key.GroupID, string(resultJSON), tgbotapi.ReplyKeyboardMarkup{}, "Markdown")
		}
	}

	for key, v := range t.Handler.UserState {
		if v.Step == StepWaitCallback && v.Merchant == merchantCallbackItem.Account {
			v.reset()
			t.SendMessage(key, string(resultJSON), tgbotapi.ReplyKeyboardMarkup{}, "Markdown")
		}
	}
}
