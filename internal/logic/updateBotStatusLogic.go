package logic

import (
	"context"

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
	// todo: add your logic here and delete this line

	panic("implement me")
}
