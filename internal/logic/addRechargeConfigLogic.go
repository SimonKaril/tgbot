package logic

import (
	"context"
	"strings"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/zeromicro/go-zero/core/logx"
)

type AddRechargeConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddRechargeConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddRechargeConfigLogic {
	return &AddRechargeConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 新增充值配置
func (l *AddRechargeConfigLogic) AddRechargeConfig(in *tgbot.AddRechargeConfigRequest) (*tgbot.BaseResponse, error) {
	if in == nil || in.BotId <= 0 || in.CompanyId <= 0 || in.OperatorId <= 0 ||
		strings.TrimSpace(in.WalletType) == "" || strings.TrimSpace(in.PayMode) == "" || strings.TrimSpace(in.AliasName) == "" ||
		in.ChannelType <= 0 || in.DepositConfigId <= 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	data := model.TgBotRechargeConfig{
		BotID:           in.BotId,
		CompanyID:       in.CompanyId,
		WalletType:      strings.TrimSpace(in.WalletType),
		ChannelType:     in.ChannelType,
		DepositConfigID: in.DepositConfigId,
		PayMode:         strings.TrimSpace(in.PayMode),
		AliasName:       strings.TrimSpace(in.AliasName),
		SortOrder:       in.SortOrder,
		Status:          model.RechargeConfigStatusNormal,
		OperatorID:      in.OperatorId,
		CreateBy:        in.OperatorId,
	}

	_, err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.Create(l.ctx, data)
	if err != nil {
		l.Logger.Errorf("AddRechargeConfig create failed, in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}
