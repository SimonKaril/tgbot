package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteRechargeConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteRechargeConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRechargeConfigLogic {
	return &DeleteRechargeConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除充值配置
func (l *DeleteRechargeConfigLogic) DeleteRechargeConfig(in *tgbot.DeleteRechargeConfigRequest) (*tgbot.BaseResponse, error) {
	if in == nil || in.Id <= 0 || in.OperatorId <= 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.SoftDeleteByID(l.ctx, in.Id, in.OperatorId)
	if err != nil {
		l.Logger.Errorf("DeleteRechargeConfig soft delete failed, in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}
