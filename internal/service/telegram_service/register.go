package telegramservice

func RegisterAllCommands(h *Handler) {
	commands := NewCommands()
	h.RegisterCommand("指定商戶發送代收單", commands.CollectHandler)
	h.RegisterCommand("指定商戶發送代付單", commands.PayHandler)
	h.RegisterCommand("指定商戶查詢餘額", commands.BalanceHandler)
	h.RegisterCommand("指定商戶查詢訂單", commands.OrderHandler)
	h.RegisterCommand("綁定商戶", commands.BindMerchantHandler)
	h.RegisterCommand("查詢綁定商戶列表", commands.BindMerchantListHandler)
	h.RegisterCommand("刪除綁定商戶", commands.DeleteBindMerchantHandler)
	h.RegisterCommand("取消", commands.CancelHandler)
	h.RegisterCommand("簡訊發送", commands.SMSHandler)
	// 未來可在這裡集中註冊
}
