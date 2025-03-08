package logic

import (
	"context"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"

	"git.168tzi.com/cash/tgbot/internal/svc"
)

// CreateOrUpdateTokenLogic 实现了CreateOrUpdateToken方法的逻辑
type CreateOrUpdateTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreateOrUpdateTokenLogic 创建一个新的CreateOrUpdateTokenLogic
func NewCreateOrUpdateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateOrUpdateTokenLogic {
	return &CreateOrUpdateTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CreateOrUpdateToken 创建或更新Bot Token
func (l *CreateOrUpdateTokenLogic) CreateOrUpdateToken(in *tgbot.CreateOrUpdateTokenRequest) (*tgbot.CreateOrUpdateTokenResponse, error) {
	err := l.svcCtx.BotManager.CreateOrUpdateToken(l.ctx, in.CompanyId, in.BotToken)
	if err != nil {

		logx.WithContext(l.ctx).Errorf("CreateOrUpdateToken err=%+v", err)
		return nil, err
	}

	panic("implement me")
}
