package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTokenLogic {
	return &UpdateTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建或更新Bot Token
func (l *UpdateTokenLogic) UpdateToken(in *tgbot.UpdateTokenRequest) (*tgbot.BaseResponse, error) {
	if in.BotToken == "" || in.CompanyId == 0 {
		l.Logger.Errorf("UpdateToken param err in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}
	// 先判断是否存在（根据 agentID 判断查询公司还是代理）
	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	if err != nil {
		l.Logger.Errorf("UpdateToken FindByCompanyIDAndAgentIDAndBotId err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	err = l.svcCtx.BotManager.UpdateToken(l.ctx, in.CompanyId, in.AgentId, botInfo.BotToken, in.BotToken, "")
	if err != nil {
		l.Logger.Errorf("UpdateToken UpdateToken err=%+v", err)
		return nil, err
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}
