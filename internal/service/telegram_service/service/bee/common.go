package bee

func codeToErrMsg(code int32) string {
	codeErrMsg := map[int32]string{
		2006: "查無此人",
	}
	if msg, ok := codeErrMsg[code]; ok {
		return msg
	}
	return "未知错误"
}
