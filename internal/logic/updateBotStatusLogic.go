package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateBotStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateBotStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBotStatusLogic {
	return &UpdateBotStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 启用/禁用Bot
func (l *UpdateBotStatusLogic) UpdateBotStatus(in *tgbot.UpdateBotStatusRequest) (*tgbot.UpdateBotStatusResponse, error) {
	if in.BotToken == "" || in.Status == 0 {
		return &tgbot.UpdateBotStatusResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}

	err := l.svcCtx.BotManager.UpdateBotStatus(l.ctx, in.BotToken, int(in.Status))
	if err != nil {
		return &tgbot.UpdateBotStatusResponse{
			Code:    svcErr.SvcErrorMysql,
			Message: svcErr.ErrorMysqlTxt,
		}, nil
	}

	return &tgbot.UpdateBotStatusResponse{
		Code:    svcErr.Success,
		Message: svcErr.SuccessTxt,
	}, nil
}
