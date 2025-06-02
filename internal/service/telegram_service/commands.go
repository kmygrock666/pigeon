package telegramservice

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Commands struct {
}

func NewCommands() *Commands {
	return &Commands{}
}

func EmptyKeyboard() tgbotapi.ReplyKeyboardRemove {
	return tgbotapi.ReplyKeyboardRemove{RemoveKeyboard: true}
}

// CollectHandler 處理收款
func (c *Commands) CollectHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("SHA3"),
				tgbotapi.NewKeyboardButton("SHA256"),
			),
		)}
	case StepSelectShaType:
		if text == "SHA3" {
			state.Params["shaType"] = "0"
		} else {
			state.Params["shaType"] = "1"
		}
		state.Step = StepSelectMerchant
		return Reply{Text: "請輸入商戶："}
	case StepSelectMerchant:
		if !h.GetService().IsValidMerchant(text) {
			return Reply{Text: "商戶格式錯誤，請重新輸入："}
		}
		state.Merchant = text
		state.Step = StepInputSalt
		return Reply{Text: "請輸入MD5："}
	case StepInputSalt:
		if !h.GetService().IsValidSalt(text) {
			return Reply{Text: "鹽值格式錯誤，請重新輸入："}
		}
		state.Params["salt"] = text
		state.Step = StepInputAmount
		return Reply{Text: "請輸入金額："}
	case StepInputAmount:
		if !h.GetService().IsValidAmount(text) {
			return Reply{Text: "金額格式錯誤，請重新輸入："}
		}
		state.Params["amount"] = text
		// result := h.GetService().Collect.SendOrder(state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"])
		result := h.GetService().Collect.SendOrderByGRPC(context.Background(), state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"])
		//TODO: 回調
		state.Step = StepSelectFunction

		return Reply{Text: result}
	case StepWaitCallback:
		return Reply{Text: "請等待回調"}
	}

	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}

// PayHandler 處理付款
func (c *Commands) PayHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("SHA3"),
				tgbotapi.NewKeyboardButton("SHA256"),
			),
		)}
	case StepSelectShaType:
		if text == "SHA3" {
			state.Params["shaType"] = "0"
		} else {
			state.Params["shaType"] = "1"
		}
		state.Step = StepSelectMerchant
		return Reply{Text: "請輸入商戶："}
	case StepSelectMerchant:
		if !h.GetService().IsValidMerchant(text) {
			return Reply{Text: "商戶格式錯誤，請重新輸入："}
		}
		state.Merchant = text
		state.Step = StepInputSalt
		return Reply{Text: "請輸入MD5："}
	case StepInputSalt:
		if !h.GetService().IsValidSalt(text) {
			return Reply{Text: "鹽值格式錯誤，請重新輸入："}
		}
		state.Params["salt"] = text
		state.Step = StepInputAmount
		return Reply{Text: "請輸入金額："}
	case StepInputAmount:
		if !h.GetService().IsValidAmount(text) {
			return Reply{Text: "金額格式錯誤，請重新輸入："}
		}
		state.Params["amount"] = text
		// result := h.GetService().Pay.SendPay(state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"])
		result := h.GetService().Pay.SendPayByGRPC(context.Background(), state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"])
		state.Step = StepWaitCallback
		return Reply{Text: result}
	case StepWaitCallback:
		return Reply{Text: "請等待回調"}
	}

	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}

// BalanceHandler 處理餘額查詢
func (c *Commands) BalanceHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("SHA3"),
				tgbotapi.NewKeyboardButton("SHA256"),
			),
		)}
	case StepSelectShaType:
		if text == "SHA3" {
			state.Params["shaType"] = "0"
		} else {
			state.Params["shaType"] = "1"
		}
		state.Step = StepSelectMerchant
		return Reply{Text: "請輸入商戶："}
	case StepSelectMerchant:
		if !h.GetService().IsValidMerchant(text) {
			return Reply{Text: "商戶格式錯誤，請重新輸入："}
		}
		state.Merchant = text
		state.Step = StepInputSalt
		return Reply{Text: "請輸入MD5："}
	case StepInputSalt:
		if !h.GetService().IsValidSalt(text) {
			return Reply{Text: "鹽值格式錯誤，請重新輸入："}
		}
		state.Params["salt"] = text
		// result := h.GetService().Balance.QueryBalance(state.Merchant, state.Params["salt"], state.Params["shaType"])
		result := h.GetService().Balance.QueryBalanceByGRPC(context.Background(), state.Merchant, state.Params["salt"], state.Params["shaType"])
		state.reset()
		return Reply{Text: result}
	}
	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}

// OrderHandler 處理訂單查詢
func (c *Commands) OrderHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("SHA3"),
				tgbotapi.NewKeyboardButton("SHA256"),
			),
		)}
	case StepSelectShaType:
		if text == "SHA3" {
			state.Params["shaType"] = "0"
		} else {
			state.Params["shaType"] = "1"
		}
		state.Step = StepSelectMerchant
		return Reply{Text: "請輸入商戶："}
	case StepSelectMerchant:
		if !h.GetService().IsValidMerchant(text) {
			return Reply{Text: "商戶格式錯誤，請重新輸入："}
		}
		state.Merchant = text
		state.Step = StepInputSalt
		return Reply{Text: "請輸入MD5："}
	case StepInputSalt:
		if !h.GetService().IsValidSalt(text) {
			return Reply{Text: "鹽值格式錯誤，請重新輸入："}
		}
		state.Params["salt"] = text
		// result := h.GetService().Order.QueryOrder(state.Merchant, state.Params["salt"], state.Params["shaType"])
		result := h.GetService().Order.QueryOrderByGRPC(context.Background(), state.Merchant, state.Params["salt"], state.Params["shaType"])
		state.reset()
		return Reply{Text: result}
	}
	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}

// BindMerchantListHandler 處理綁定商戶列表
func (c *Commands) BindMerchantListHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	switch state.Step {
	case StepSelectFunction:
		result, err := h.GetService().MerchantList.GetMerchantRecordList()
		if err != nil {
			return Reply{Text: "取得商戶記錄列表失敗：" + err.Error()}
		}
		state.reset()
		return Reply{Text: result}
	}
	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}

// CancelHandler 處理取消
func (c *Commands) CancelHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	state.reset()
	return Reply{Text: "取消成功"}
}

// SMSHandler 處理簡訊
func (c *Commands) SMSHandler(h HandlerInterface, chatID int64, text string) Reply {
	state := h.GetUserState(chatID)
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepInputHallID
		return Reply{Text: "請輸入廳號："}
	case StepInputHallID:
		if !h.GetService().IsValidHallID(text) {
			return Reply{Text: "廳號格式錯誤，請重新輸入："}
		}
		state.Params["hallID"] = text
		state.Step = StepInputUUID
		return Reply{Text: "請輸入UUID："}
	case StepInputUUID:
		if !h.GetService().IsValidUUID(text) {
			return Reply{Text: "UUID格式錯誤，請重新輸入："}
		}
		state.Params["uuid"] = text
		state.Step = StepInputMark
		return Reply{Text: "請輸入簡訊內容："}
	case StepInputMark:
		state.Params["mark"] = text
		// result := h.GetService().SMS.AsyncSMSRequest(context.Background(), state.Params["hallID"], state.Params["uuid"], state.Params["mark"])
		result := h.GetService().SMS.AsyncSMSRequestByGRPC(context.Background(), state.Params["hallID"], state.Params["uuid"], state.Params["mark"])
		state.reset()
		return Reply{Text: result}
	}
	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}
