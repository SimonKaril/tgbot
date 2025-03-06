package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddBotLogic {
	return &AddBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 添加Bot
func (l *AddBotLogic) AddBot(in *tgbot.AddBotRequest) (*tgbot.UpdateBotStatusResponse, error) {
	if in.BotToken == "" || in.CompanyId == 0 {
		return &tgbot.UpdateBotStatusResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}

	if err := l.svcCtx.BotManager.CreateOrUpdateToken(l.ctx, in.CompanyId, in.BotToken); err != nil {
		return &tgbot.UpdateBotStatusResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}

	return &tgbot.UpdateBotStatusResponse{
		Code:    svcErr.Success,
		Message: svcErr.SuccessTxt,
	}, nil
}
