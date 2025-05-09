package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBotNameLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBotNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotNameLogic {
	return &GetBotNameLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// todo: 系统应该设计为允许in.BotToken为空, 允许in,BotToken无效, 允许其照常入库, 并且表需要设置token为唯一索引
// 获取bot name
func (l *GetBotNameLogic) GetBotName(in *tgbot.GetBotNameRequest) (*tgbot.GetBotNameResponse, error) {
	if in.BotToken == "" {
		l.Logger.Errorf("GetBotName param err in(%+v)", in)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorTgBotTokenIllegal, svcErr.ErrorTgBotTokenIllegalTxt),
		}, nil
	}

	name, err := l.svcCtx.BotManager.GetName(l.ctx, in.BotToken)
	if err != nil {
		l.Logger.Errorf("GetBotName GetName err in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
		}, nil
	}
	if name == "" {
		l.Logger.Errorf("GetBotName GetName err name nil in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotNameResponse{
			// todo: 需修改为新的错误码(无效apitoken)
			BaseResponse: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
		}, nil
	}

	return &tgbot.GetBotNameResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		Name:         name,
	}, nil
}
