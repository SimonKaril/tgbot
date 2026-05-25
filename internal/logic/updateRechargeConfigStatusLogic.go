package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateRechargeConfigStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateRechargeConfigStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRechargeConfigStatusLogic {
	return &UpdateRechargeConfigStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新充值配置状态: 1=正常 2=停用 3=删除
func (l *UpdateRechargeConfigStatusLogic) UpdateRechargeConfigStatus(in *tgbot.UpdateRechargeConfigStatusRequest) (*tgbot.BaseResponse, error) {
	if in == nil || in.Id <= 0 || in.OperatorId <= 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	switch in.Status {
	case model.RechargeConfigStatusNormal, model.RechargeConfigStatusDisabled, model.RechargeConfigStatusDeleted:
	default:
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	if _, err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.FindByID(l.ctx, in.Id); err != nil {
		l.Logger.Errorf("UpdateRechargeConfigStatus find failed, in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.UpdateStatus(l.ctx, in.Id, in.Status, in.OperatorId)
	if err != nil {
		l.Logger.Errorf("UpdateRechargeConfigStatus update failed, in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}
