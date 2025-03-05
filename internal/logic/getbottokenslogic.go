package logic

import (
	"context"

	"git.168tzi.com/cash/tgbot/tgbotclient"

	"github.com/zeromicro/go-zero/core/logx"

	"git.168tzi.com/cash/tgbot/internal/svc"
)

// GetBotTokensLogic 实现了GetBotTokens方法的逻辑
type GetBotTokensLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetBotTokensLogic 创建一个新的GetBotTokensLogic
func NewGetBotTokensLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotTokensLogic {
	return &GetBotTokensLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetBotTokens 获取Bot Token列表
func (l *GetBotTokensLogic) GetBotTokens(in *tgbotclient.GetBotTokensRequest) (*tgbotclient.GetBotTokensResponse, error) {
	tokens, err := l.svcCtx.BotTokenModel.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		l.Logger.Errorf("Failed to get xbot tokens: %v", err)
		return nil, err
	}

	// 将 model.BotToken 转换为 tgbot.BotToken
	botToken := &tgbotclient.BotToken{
		Id:        tokens.ID,
		CompanyId: tokens.CompanyID,
		BotToken:  tokens.BotToken,
		Status:    int32(tokens.Status),
	}

	return &tgbotclient.GetBotTokensResponse{
		Token: botToken,
	}, nil
}
