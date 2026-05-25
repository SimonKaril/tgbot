package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/zeromicro/go-zero/core/logx"
)

type ListRechargeConfigsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRechargeConfigsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRechargeConfigsLogic {
	return &ListRechargeConfigsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取充值配置列表
func (l *ListRechargeConfigsLogic) ListRechargeConfigs(in *tgbot.ListRechargeConfigsRequest) (*tgbot.ListRechargeConfigsResponse, error) {
	if in == nil || in.CompanyId <= 0 {
		return &tgbot.ListRechargeConfigsResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}

	list, err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.FindList(l.ctx, in.CompanyId, in.BotId)
	if err != nil {
		l.Logger.Errorf("ListRechargeConfigs find list failed, in(%+v), err(%+v)", in, err)
		return &tgbot.ListRechargeConfigsResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}

	result := make([]*tgbot.RechargeConfig, 0, len(list))
	for _, item := range list {
		result = append(result, &tgbot.RechargeConfig{
			Id:              item.ID,
			BotId:           item.BotID,
			CompanyId:       item.CompanyID,
			WalletType:      item.WalletType,
			ChannelType:     item.ChannelType,
			DepositConfigId: item.DepositConfigID,
			PayMode:         item.PayMode,
			AliasName:       item.AliasName,
			SortOrder:       item.SortOrder,
			Status:          item.Status,
		})
	}

	return &tgbot.ListRechargeConfigsResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		List:         result,
	}, nil
}
