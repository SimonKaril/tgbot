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
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBotLogic {
	return &DeleteBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除bot
func (l *DeleteBotLogic) DeleteBot(in *tgbot.DeleteBotRequest) (*tgbot.BaseResponse, error) {
	if in.CompanyId == 0 || in.UserId == 0 {
		l.Logger.Errorf("AddBot param err in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}

	// 先判断是否存在
	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorf("DeleteBotLogic.DeleteBot FindByCompanyIDAndAgentIDAndBotId err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	if botInfo == nil || botInfo.BotToken == "" {
		return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
	}

	if err = l.svcCtx.BotManager.DeleteBot(l.ctx, botInfo.BotToken); err != nil {
		l.Logger.Errorf("DeleteBot failed to delete xbot companyId(%d) token(%s) err(%+v)", in.CompanyId, base.MaskToken(botInfo.BotToken), err)
		return packageBaseResponse(svcErr.SvcErrorTgBotStopBotErr, svcErr.ErrorTgBotStopBotErrTxt), nil
	}

	userInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || userInfo == nil {
		logx.WithContext(l.ctx).Errorf("UpdateBotStatus userRegisterAndLogin get user info err: %+v", err)
		return nil, err
	}

	updateBotTokenInfo := *botInfo
	updateBotTokenInfo.BotToken = ""
	updateBotTokenInfo.BotName = ""
	updateBotTokenInfo.UpdateBy = in.UserId
	updateBotTokenInfo.UpdateByAccount = userInfo.User.Account
	updateBotTokenInfo.AgentID = in.AgentId
	updateBotTokenInfo.ID = in.BotId

	if err = l.svcCtx.DBOperator.TgBotTokensDao.UpdateToken(l.ctx, updateBotTokenInfo); err != nil {
		l.Logger.Errorf("DeleteBotLogic.DeleteBot UpdateToken err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	// 失效 bot info 缓存（旧 token 已被清空）
	if l.svcCtx.MenuCacheSync != nil {
		l.svcCtx.MenuCacheSync.InvalidateBotInfo(l.ctx, botInfo.BotToken)
	}

	go l.recordOperationLog(botInfo, &updateBotTokenInfo, in.UserId)

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

func (l *DeleteBotLogic) recordOperationLog(original, updated *model.TgBotToken, targetUserId int64) {
	originalJson, _ := json.Marshal(original)
	updatedJson, _ := json.Marshal(updated)

	ori, udt, _ := FetchModelDiff(original, updated)

	// 记录操作日志
	params := &mqLogic.LogInfoParams{
		Ctx:               l.ctx,
		Bk:                l.svcCtx.Kafka,
		FirstModule:       int32(opsLog.FirstModule_OPERATION),
		SecondModule:      "飞机营销设置",
		ActionType:        int32(opsLog.ActionType_DELETE),
		ActionContent:     "删除Bot",
		OriginJson:        ori,
		UpdatedJson:       udt,
		CrrRpcApi:         "tgbot.DeleteBot",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: updatedJson},
	}

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("DeleteBotLogic.DeleteBot.RecordOperationLog err(%+v)", err)
	}
}
