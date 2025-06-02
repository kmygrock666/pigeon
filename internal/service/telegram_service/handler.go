package telegramservice

import (
	"pigeon/internal/service/telegram_service/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	UserState       map[int64]*UserState
	GroupUserState  map[GroupUserKey]*UserState
	Service         *service.Service
	CommandHandlers map[string]CommandHandler
}

func NewHandler(serviceInst *service.Service) *Handler {
	h := &Handler{
		UserState:       make(map[int64]*UserState),
		GroupUserState:  make(map[GroupUserKey]*UserState),
		Service:         serviceInst,
		CommandHandlers: make(map[string]CommandHandler),
	}
	RegisterAllCommands(h)
	return h
}

func (h *Handler) RegisterCommand(cmd string, handler CommandHandler) {
	h.CommandHandlers[cmd] = handler
}

func (h *Handler) GetUserState(chatID int64) *UserState {
	state, ok := h.UserState[chatID]
	if !ok {
		state = &UserState{Step: StepSelectFunction, Params: make(map[string]string)}
		h.UserState[chatID] = state
	}
	return state
}

func (h *Handler) GetUserStateByMsg(msg *tgbotapi.Message) *UserState {
	if msg.Chat.IsGroup() || msg.Chat.IsSuperGroup() {
		key := GroupUserKey{GroupID: msg.Chat.ID, UserID: msg.From.ID}
		state, ok := h.GroupUserState[key]
		if !ok {
			state = &UserState{Step: StepSelectFunction, Params: make(map[string]string)}
			h.GroupUserState[key] = state
		}
		return state
	} else {
		return h.GetUserState(msg.Chat.ID)
	}
}

func (h *Handler) GetService() *service.Service {
	return h.Service
}

func (h *Handler) HandleMessage(msg *tgbotapi.Message) Reply {
	chatID := msg.Chat.ID
	text := msg.Text
	state := h.GetUserStateByMsg(msg)

	// 只有輸入 help 時才顯示主選單
	if text == "help" {
		return h.GenMainMenuReply()
	}

	// 只在 StepSelectFunction 時分派 command
	if state.Step == StepSelectFunction {
		if handler, exist := h.CommandHandlers[text]; exist {
			state.Function = text
			return handler(h, chatID, text)
		}
		return Reply{Text: "請輸入 help 以顯示功能選單。"}
	}
	// 其餘步驟可根據 state.Function 分派
	if handler, exist := h.CommandHandlers[state.Function]; exist {
		return handler(h, chatID, text)
	}

	return Reply{Text: "請輸入 help 以顯示功能選單。"}
}

func (h *Handler) GenMainMenu() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("指定商戶發送代收單"),
			tgbotapi.NewKeyboardButton("指定商戶發送代付單"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("指定商戶查詢餘額"),
			tgbotapi.NewKeyboardButton("指定商戶查詢訂單"),
			tgbotapi.NewKeyboardButton("綁定商戶列表"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("簡訊發送"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("取消"),
		),
	)
}

func (h *Handler) GenMainMenuReply() Reply {
	return Reply{Text: "請選擇功能：", Keyboard: h.GenMainMenu()}
}
