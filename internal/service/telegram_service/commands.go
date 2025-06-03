package telegramservice

import (
	"pigeon/internal/model"
	"strconv"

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
func (c *Commands) CollectHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: GetSignTypeKeyboard()}
	case StepSelectShaType:
		if text == "SHA3" {
			state.Params["shaType"] = "0"
		} else {
			state.Params["shaType"] = "1"
		}
		state.Step = StepSelectSeries
		return Reply{Text: "請選擇系列：", Keyboard: GetSeriesKeyboard()}
	case StepSelectSeries:
		state.Params["series"] = text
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
		curlClient := GetStationCurlClient(state.Station.Name)
		result := h.GetService().Collect.SendOrder(curlClient, state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"], state.Params["series"])
		// result := h.GetService().Collect.SendOrderByGRPC(context.Background(), state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"], state.Params["series"])
		//TODO: 回調
		state.Step = StepSelectFunction

		return Reply{Text: result}
	case StepWaitCallback:
		return Reply{Text: "請等待回調"}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// PayHandler 處理付款
func (c *Commands) PayHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: GetSignTypeKeyboard()}
	case StepSelectShaType:
		if text == "SHA3" {
			state.Params["shaType"] = "0"
		} else {
			state.Params["shaType"] = "1"
		}
		state.Step = StepSelectSeries
		return Reply{Text: "請選擇系列：", Keyboard: GetSeriesKeyboard()}
	case StepSelectSeries:
		state.Params["series"] = h.GetService().SeriesToInt(text)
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
		curlClient := GetStationCurlClient(state.Station.Name)
		result := h.GetService().Pay.SendPay(curlClient, state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"], state.Params["series"])
		// result := h.GetService().Pay.SendPayByGRPC(context.Background(), state.Function, state.Merchant, state.Params["salt"], state.Params["amount"], state.Params["shaType"], state.Params["series"])
		state.Step = StepWaitCallback
		return Reply{Text: result}
	case StepWaitCallback:
		return Reply{Text: "請等待回調"}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// BalanceHandler 處理餘額查詢
func (c *Commands) BalanceHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: GetSignTypeKeyboard()}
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
		curlClient := GetStationCurlClient(state.Station.Name)
		result := h.GetService().Balance.QueryBalance(curlClient, state.Merchant, state.Params["salt"], state.Params["shaType"])
		// result := h.GetService().Balance.QueryBalanceByGRPC(context.Background(), state.Merchant, state.Params["salt"], state.Params["shaType"])
		state.reset()
		return Reply{Text: result}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// OrderHandler 處理訂單查詢
func (c *Commands) OrderHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepSelectShaType
		return Reply{Text: "請選擇簽名類型：", Keyboard: GetSignTypeKeyboard()}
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
		curlClient := GetStationCurlClient(state.Station.Name)
		result := h.GetService().Order.QueryOrder(curlClient, state.Merchant, state.Params["salt"], state.Params["shaType"])
		// result := h.GetService().Order.QueryOrderByGRPC(context.Background(), state.Merchant, state.Params["salt"], state.Params["shaType"])
		state.reset()
		return Reply{Text: result}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// BindMerchantHandler 處理綁定商戶
func (c *Commands) BindMerchantHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepInputJSON
		text := "請輸入JSON資料，站別：\n"
		text += "86開發： " + strconv.Itoa(int(model.Station86開發)) + ",\n"
		text += "印度開發： " + strconv.Itoa(int(model.Station印度開發)) + ",\n"
		text += "86測試： " + strconv.Itoa(int(model.Station86測試)) + ",\n"
		text += "86正式： " + strconv.Itoa(int(model.Station86正式)) + ",\n"
		text += "印度正式： " + strconv.Itoa(int(model.Station印度正式)) + ",\n"
		text += "86demo： " + strconv.Itoa(int(model.Station86demo)) + ",\n"
		text += "印度demo： " + strconv.Itoa(int(model.Station印度demo)) + ",\n"
		text += "JSON範例：\n"
		text += "```json\n"
		text += "{\"uuid\":\"3d8ce45\",\"account\":\"CQ99AAAA\",\"hall_id\":9605966,\"md5\":\"36865842ab10e1852c7b9c8650b10e05\",\"pay_ip\":[\"123.240.20.194\"],\"api_ip\":[\"123.240.20.194\"],\"station\":1}\n"
		text += "```"
		return Reply{Text: text, ParseMode: "MarkdownV2"}
	case StepInputJSON:
		state.Params["json"] = text
		result := h.GetService().MerchantOperator.BindMerchant(state.Params["json"])
		state.reset()
		return Reply{Text: result}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// BindMerchantListHandler 處理綁定商戶列表
func (c *Commands) BindMerchantListHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		// result, err := h.GetService().MerchantList.GetMerchantRecordList()
		result, err := h.GetService().MerchantList.GetMerchantRecordListFromDBByStation(StationToDBStation(state.Station.Name))
		if err != nil {
			return Reply{Text: "取得商戶記錄列表失敗：" + err.Error()}
		}
		state.reset()
		return Reply{Text: result}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// CancelHandler 處理取消
func (c *Commands) CancelHandler(h HandlerInterface, state *UserState, text string) Reply {
	state.reset()
	return Reply{Text: "取消成功"}
}

// SMSHandler 處理簡訊
func (c *Commands) SMSHandler(h HandlerInterface, state *UserState, text string) Reply {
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
		curlClient := GetStationCurlClient(state.Station.Name)
		result := h.GetService().SMS.AsyncSMSRequest(curlClient, state.Params["hallID"], state.Params["uuid"], state.Params["mark"])
		// result := h.GetService().SMS.AsyncSMSRequestByGRPC(context.Background(), state.Params["hallID"], state.Params["uuid"], state.Params["mark"])
		state.reset()
		return Reply{Text: result}
	}

	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}

// 刪除綁定商戶流程
func (c *Commands) DeleteBindMerchantHandler(h HandlerInterface, state *UserState, text string) Reply {
	switch state.Step {
	case StepSelectFunction:
		state.Step = StepInputUUID
		return Reply{Text: "請輸入要刪除的商戶UUID："}
	case StepInputUUID:
		err := h.GetService().MerchantOperator.DeleteMerchant(text)
		state.reset()
		if err != nil {
			return Reply{Text: "刪除失敗：" + err.Error()}
		}
		return Reply{Text: "刪除成功"}
	}
	state.reset()
	return Reply{Text: "發生錯誤，請重新選擇"}
}
