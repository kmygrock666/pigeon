package telegramservice

import (
	"pigeon/internal/di"
	"pigeon/internal/model"
	httpservice "pigeon/internal/service/http_service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type StationOption struct {
	Name    string
	IsIndia bool
}

var stationOptions = []StationOption{
	{"86開發", false},
	{"印度開發", true},
	{"86正式", false},
	{"印度正式", true},
	{"86demo", false},
	{"印度demo", true},
	{"86測試", false},
}

func GetStationCurlClient(name string) *httpservice.HttpClientWrapper {
	container := di.GetGlobalContainer()
	switch name {
	case "86開發":
		return container.GetHttpClient("beckham_dev")
	case "印度開發":
		return container.GetHttpClient("beckham_dev_inr")
	case "86測試":
		return container.GetHttpClient("beckham_test")
	case "86正式":
		return container.GetHttpClient("beckham_prod")
	case "印度正式":
		return container.GetHttpClient("beckham_prod_inr")
	case "86demo":
		return container.GetHttpClient("beckham_demo")
	case "印度demo":
		return container.GetHttpClient("beckham_demo_inr")
	default:
		return nil
	}
}

func StationToDBStation(station string) model.Station {
	switch station {
	case "86開發":
		return model.Station86開發
	case "印度開發":
		return model.Station印度開發
	case "86測試":
		return model.Station86測試
	case "86正式":
		return model.Station86正式
	case "印度正式":
		return model.Station印度正式
	case "86demo":
		return model.Station86demo
	case "印度demo":
		return model.Station印度demo
	}

	return model.Station86開發
}

func GenStationMenu() tgbotapi.ReplyKeyboardMarkup {
	var rows [][]tgbotapi.KeyboardButton
	for i := 0; i < len(stationOptions); i += 2 {
		row := []tgbotapi.KeyboardButton{
			tgbotapi.NewKeyboardButton(stationOptions[i].Name),
		}
		if i+1 < len(stationOptions) {
			row = append(row, tgbotapi.NewKeyboardButton(stationOptions[i+1].Name))
		}
		rows = append(rows, row)
	}
	return tgbotapi.NewReplyKeyboard(rows...)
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

func GenMainMenuWithIndia(isIndia bool) tgbotapi.ReplyKeyboardMarkup {
	rows := []tgbotapi.KeyboardButton{
		tgbotapi.NewKeyboardButton("指定商戶發送代收單"),
		tgbotapi.NewKeyboardButton("指定商戶發送代付單"),
	}
	row2 := []tgbotapi.KeyboardButton{
		tgbotapi.NewKeyboardButton("指定商戶查詢餘額"),
		tgbotapi.NewKeyboardButton("指定商戶查詢訂單"),
	}
	row3 := []tgbotapi.KeyboardButton{
		tgbotapi.NewKeyboardButton("綁定商戶"),
		tgbotapi.NewKeyboardButton("查詢綁定商戶列表"),
		tgbotapi.NewKeyboardButton("刪除綁定商戶"),
	}
	keyboardRows := [][]tgbotapi.KeyboardButton{
		rows,
		row2,
		row3,
	}
	if isIndia {
		keyboardRows = append(keyboardRows, tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("簡訊發送"),
		))
	}
	keyboardRows = append(keyboardRows, tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("取消"),
	))
	return tgbotapi.NewReplyKeyboard(keyboardRows...)
}
