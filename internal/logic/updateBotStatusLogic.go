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
func (l *UpdateBotStatusLogic) UpdateBotStatus(in *tgbot.UpdateBotStatusRequest) (*tgbot.BaseResponse, error) {
	if in.CompanyId == 0 || in.Status == 0 {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}

	tokenInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil || tokenInfo == nil {
		logx.WithContext(l.ctx).Errorf("UpdateBotStatus failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorMysql,
			Message: svcErr.ErrorMysqlTxt,
		}, nil
	}

	if err = l.svcCtx.DBOperator.TgBotTokensDao.UpdateStatus(l.ctx, tokenInfo.ID, int(in.Status)); err != nil {
		logx.WithContext(l.ctx).Errorf("UpdateBotStatus failed to update xbot companyId(%d) status(%d) err(%+v)", in.CompanyId, in.Status, err)
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorMysql,
			Message: svcErr.ErrorMysqlTxt,
		}, nil
	}

	return &tgbot.BaseResponse{
		Code:    svcErr.Success,
		Message: svcErr.SuccessTxt,
	}, nil
}
