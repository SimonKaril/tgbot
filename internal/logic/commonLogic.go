package logic

import "git.168tzi.com/cash/tgbot/types/tgbot"

func packageBaseResponse(code int32, msg string) *tgbot.BaseResponse {
	return &tgbot.BaseResponse{
		Code:    code,
		Message: msg,
	}
}
