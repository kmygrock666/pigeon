package telegramservice

import (
	"pigeon/internal/service/telegram_service/service"
	"strings"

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
		state = &UserState{Step: StepSelectStation, Params: make(map[string]string)}
		h.UserState[chatID] = state
	}
	return state
}

func (h *Handler) GetUserStateByMsg(msg *tgbotapi.Message) *UserState {
	if msg.Chat.IsGroup() || msg.Chat.IsSuperGroup() {
		key := GroupUserKey{GroupID: msg.Chat.ID, UserID: msg.From.ID}
		state, ok := h.GroupUserState[key]
		if !ok {
			state = &UserState{Step: StepSelectStation, Params: make(map[string]string)}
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
	text := msg.Text
	state := h.GetUserStateByMsg(msg)
	if strings.Contains(text, "help") {
		return Reply{Text: "請選擇站別：", Keyboard: GenStationMenu()}
	}
	// 先選站別
	if state.Step == StepSelectStation || state.Step == 0 && state.Station == nil {
		for _, opt := range stationOptions {
			if text == opt.Name {
				state.Station = &opt
				state.Step = StepSelectFunction
				return Reply{Text: "請選擇功能：", Keyboard: GenMainMenuWithIndia(opt.IsIndia)}
			}
		}
	}

	if state.Step == StepSelectFunction {
		if handler, exist := h.CommandHandlers[text]; exist {
			state.Function = text
			return handler(h, state, text)
		}
		return Reply{Text: "請選擇功能：", Keyboard: GenMainMenuWithIndia(state.Station.IsIndia)}
	}

	if handler, exist := h.CommandHandlers[state.Function]; exist {
		return handler(h, state, text)
	}

	return Reply{Text: "請輸入 help 以顯示功能選單。"}
}
