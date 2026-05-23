package logic

import (
	"context"
	"encoding/json"

	"git.168tzi.com/cash/common/mq/mqLogic"
	"git.168tzi.com/cash/common/mq/mqMsg"
	"git.168tzi.com/cash/common/protocol/opsLog"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"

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
	if in.CompanyId == 0 || in.Status == 0 || in.UserId == 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}

	tokenInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	if err != nil || tokenInfo == nil {
		l.Logger.Errorf("UpdateBotStatus failed to find xbot companyId(%d) agentId(%d) botId(%d) err(%+v)", in.CompanyId, in.AgentId, in.BotId, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	if tokenInfo.BotToken == "" {
		return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
	}

	userInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || userInfo == nil {
		logx.WithContext(l.ctx).Errorf("UpdateBotStatus userRegisterAndLogin get user info err: %+v", err)
		return nil, err
	}

	if err = l.svcCtx.DBOperator.TgBotTokensDao.UpdateStatus(l.ctx, tokenInfo.ID, int(in.Status), in.UserId, userInfo.User.Account); err != nil {
		l.Logger.Errorf("UpdateBotStatus failed to update xbot companyId(%d) status(%d) err(%+v)", in.CompanyId, in.Status, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	// 失效 bot info 缓存（status 已变更）
	if l.svcCtx.MenuCacheSync != nil {
		l.svcCtx.MenuCacheSync.InvalidateBotInfo(l.ctx, tokenInfo.BotToken)
	}

	updatedTokenInfo := *tokenInfo
	updatedTokenInfo.Status = in.Status
	updatedTokenInfo.UpdateBy = in.UserId
	go l.recordOperationLog(tokenInfo, &updatedTokenInfo, in.UserId)

	// 关闭bot
	if in.Status == base.Switch_Off {
		err = l.svcCtx.BotManager.DeleteBot(l.ctx, tokenInfo.BotToken)
		if err != nil {
			l.Logger.Errorf("UpdateBotStatus failed to delete xbot companyId(%d) token(%s) err(%+v)", in.CompanyId, base.MaskToken(tokenInfo.BotToken), err)
			return packageBaseResponse(svcErr.SvcErrorTgBotStopBotErr, svcErr.ErrorTgBotStopBotErrTxt), nil
		}
	} else {
		// 启动bot
		err = l.svcCtx.BotManager.AddBot(l.ctx, in.CompanyId, in.AgentId, tokenInfo.BotToken)
		if err != nil {
			l.Logger.Errorf("UpdateBotStatus failed to add xbot companyId(%d) token(%s) err(%+v)", in.CompanyId, base.MaskToken(tokenInfo.BotToken), err)
			return packageBaseResponse(svcErr.SvcErrorTgBotStartBotErr, svcErr.ErrorTgBotStartBotErrTxt), nil
		}
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

func (l *UpdateBotStatusLogic) recordOperationLog(original, updated *model.TgBotToken, targetUserId int64) {
	originalJson, _ := json.Marshal(original)
	updatedJson, _ := json.Marshal(updated)

	// 获取前后差异, 根据日志重要性, 选择是否处理error
	ori, udt, _ := FetchModelDiff(original, updated)

	// 记录操作日志
	params := &mqLogic.LogInfoParams{
		Ctx:               l.ctx,
		Bk:                l.svcCtx.Kafka,
		FirstModule:       int32(opsLog.FirstModule_OPERATION),
		SecondModule:      "飞机营销设置",
		ActionType:        int32(opsLog.ActionType_UPDATE),
		ActionContent:     "更新飞机营销状态",
		OriginJson:        ori,
		UpdatedJson:       udt,
		CrrRpcApi:         "tgbot.UpdateBotStatus",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: updatedJson},
	}

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("UpdateBotStatusLogic.UpdateBotStatus.RecordOperationLog err(%+v)", err)
	}
}
