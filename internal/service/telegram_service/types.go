package telegramservice

import (
	"pigeon/internal/service/telegram_service/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type UserStep int

const (
	StepSelectFunction UserStep = iota
	StepSelectMerchant
	StepInputAmount
	StepInputOrderID
	StepSelectShaType
	StepInputSalt
	StepWaitCallback
	StepInputHallID
	StepInputUUID
	StepInputMark
)

type UserState struct {
	Step     UserStep
	Function string
	Merchant string
	Params   map[string]string
}

type Reply struct {
	Text      string
	Keyboard  tgbotapi.ReplyKeyboardMarkup
	ParseMode string
}

type HandlerInterface interface {
	GetUserState(chatID int64) *UserState
	GenMainMenu() tgbotapi.ReplyKeyboardMarkup
	// GenMerchantKeyboard() tgbotapi.ReplyKeyboardMarkup
	GetService() *service.Service
}

type CommandHandler func(h HandlerInterface, chatID int64, text string) Reply

type MerchantCallbackItem struct {
	Account         string `json:"account" validate:"required"`
	Amount          int    `json:"amount" validate:"required"`
	FixAmount       string `json:"fixAmount" validate:"required"`
	ReceiveType     string `json:"receiveType" validate:"required"`
	SignedMsg       string `json:"signedMsg" validate:"required"`
	Status          string `json:"status" validate:"required"`
	StoreOrderCode  string `json:"storeOrderCode" validate:"required"`
	SystemOrderCode string `json:"systemOrderCode" validate:"required"`
}

type GroupUserKey struct {
	GroupID int64
	UserID  int64
}

func (s *UserState) reset() {
	s.Step = StepSelectFunction
	s.Function = ""
	s.Merchant = ""
	s.Params = make(map[string]string)
}
