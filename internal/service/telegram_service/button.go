package telegramservice

import (
	"pigeon/internal/di"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func GenMainMenu() tgbotapi.ReplyKeyboardMarkup {
	container := di.GetGlobalContainer()
	cfg := container.GetConfig()
	rows := []tgbotapi.KeyboardButton{
		tgbotapi.NewKeyboardButton("指定商戶發送代收單"),
		tgbotapi.NewKeyboardButton("指定商戶發送代付單"),
	}
	row2 := []tgbotapi.KeyboardButton{
		tgbotapi.NewKeyboardButton("指定商戶查詢餘額"),
		tgbotapi.NewKeyboardButton("指定商戶查詢訂單"),
		tgbotapi.NewKeyboardButton("綁定商戶列表"),
	}
	keyboardRows := [][]tgbotapi.KeyboardButton{
		rows,
		row2,
	}
	if cfg.Service.Env == "inr" || strings.Contains(cfg.Service.Env, "inr") {
		keyboardRows = append(keyboardRows, tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("簡訊發送"),
		))
	}
	keyboardRows = append(keyboardRows, tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("取消"),
	))
	return tgbotapi.NewReplyKeyboard(keyboardRows...)
}

func GetSignTypeKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("SHA3"),
			tgbotapi.NewKeyboardButton("SHA256"),
		),
	)
}

// 系列選單 1:銀行卡 2:支付寶 3:微信 4:數字人民幣 5:虛擬貨幣 6:雲閃付
func GetSeriesKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("銀行卡"),
			tgbotapi.NewKeyboardButton("支付寶"),
			tgbotapi.NewKeyboardButton("微信"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("數字人民幣"),
			tgbotapi.NewKeyboardButton("虛擬貨幣"),
			tgbotapi.NewKeyboardButton("雲閃付"),
		),
	)
}

func GenMainMenuReply() Reply {
	return Reply{Text: "請選擇功能：", Keyboard: GenMainMenu()}
}
