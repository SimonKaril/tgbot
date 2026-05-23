package workflows

import (
	"context"
	"fmt"
	"time"

	"git.168tzi.com/cash/common/protocol/reports"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/samber/lo"
	"github.com/zeromicro/go-zero/core/logx"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	BroadcastTgbotMessageWorkflowTaskQueue = "BroadcastTgbotMessageWorkflowTaskQueue"
)

func BroadcastTgbotMessageWorkflow(ctx workflow.Context, args *WorkflowArgs) error {
	retryPolicy := &temporal.RetryPolicy{
		InitialInterval:        time.Second,
		BackoffCoefficient:     2.0,
		MaximumInterval:        600 * time.Second,
		MaximumAttempts:        10,
		NonRetryableErrorTypes: []string{},
	}

	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
		RetryPolicy:         retryPolicy,
	}

	ctx = workflow.WithActivityOptions(ctx, options)
	traceId := GetTgbotPushTraceId(args.PushCycle, args.PushTimeZone, args.PushTime)
	traceCtx := GetTraceCtxFromTraceId("BroadcastTgbotMessageWorkflow " + traceId)
	logx.WithContext(traceCtx).Infof("BroadcastTgbotMessageWorkflow start")

	// 1. 获取tgbot列表
	botTokens := make([]*model.TgBotToken, 0)
	err := workflow.ExecuteActivity(ctx, GetTgbotListActivity, int32(model.BotTypePush)).Get(ctx, &botTokens)
	if err != nil {
		logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow get tgbot list err: %+v", err)
		return err
	}
	if len(botTokens) == 0 {
		logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow bot tokens is empty")
		return fmt.Errorf("bot tokens is empty")
	}
	botIds := lo.Map(botTokens, func(item *model.TgBotToken, _ int) int64 {
		return item.ID
	})

	botMap := lo.SliceToMap(botTokens, func(item *model.TgBotToken) (int64, *model.TgBotToken) {
		return item.ID, item
	})

	// 2. 获取push extra列表
	pushExtraMap := make(map[int64]*model.TgBotPushExtra)
	err = workflow.ExecuteActivity(ctx, GetPushExtraListActivity, botIds).Get(ctx, &pushExtraMap)
	if err != nil {
		logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow push extra list err: %+v", err)
		return err
	}
	if len(pushExtraMap) == 0 {
		logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow push extra map is empty")
		return fmt.Errorf("push extra map is empty")
	}

	// 2.1 过滤符合args.PushCycle和args.PushTimeZone的push extra
	receiverIdMap := make(map[int64][]int64)
	currentTimeZone := args.PushTimeZone
	if currentTimeZone == "N" {
		currentTimeZone = ""
	}
	for botId, pushExtra := range pushExtraMap {
		logx.WithContext(traceCtx).Infof("BroadcastTgbotMessageWorkflow botId: %d, push extra: %+v", botId, pushExtra)
		matchTimezone := pushExtra.PublishTimeZone == currentTimeZone
		if pushExtra.PushCycle == base.PushCycleHour {
			matchTimezone = true
		}
		if pushExtra.PushCycle == args.PushCycle && matchTimezone && pushExtra.PublishTime == args.PushTime {
			receiverIdList := make([]int64, 0)
			err := workflow.ExecuteActivity(ctx, GetReceiverIDListActivity, botId, []string(pushExtra.ReceiverIDs)).Get(ctx, &receiverIdList)
			if err != nil {
				logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow get receiver id list err, botId(%d), err(%+v)", botId, err)
				continue
			}
			receiverIdMap[botId] = receiverIdList
			continue
		}

		logx.WithContext(traceCtx).Infof("BroadcastTgbotMessageWorkflow push extra map: %+v, args: %+v", pushExtraMap, args)
		delete(pushExtraMap, botId)
	}

	if len(receiverIdMap) == 0 {
		logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow receiver id map is empty")
		return nil
	}

	//3 构建消息
	messageMap := make(map[int64]string)
	for botId, pushExtra := range pushExtraMap {
		operationData := &reports.GetOperationStatsForBotResponse{}
		botToken, err := svcCtx.DBOperator.TgBotTokensDao.FindOne(traceCtx, botId)
		if err != nil {
			logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow find bot token err, botId(%d), err(%+v)", botId, err)
			continue
		}

		if !checkCompanyTgBotIsOpen(traceCtx, botToken.CompanyID) {
			logx.WithContext(traceCtx).Infof("BroadcastTgbotMessageWorkflow company tg bot is not open, companyId(%d)", botToken.CompanyID)
			continue
		}

		if botToken.Status == base.Switch_Off {
			logx.WithContext(traceCtx).Infof("BroadcastTgbotMessageWorkflow bot token status is off, botId(%d)", botId)
			continue
		}

		err = workflow.ExecuteActivity(ctx, GetOperationDataActivity, botToken.CompanyID, botToken.AgentID, args.PushCycle).Get(ctx, &operationData)
		if err != nil {
			logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow get operation data err, botId(%d), err(%+v)", botId, err)
			continue
		}

		companyInfo := &users.User{}
		err = workflow.ExecuteActivity(ctx, GetCompanyInfoActivity, botToken.CompanyID).Get(ctx, &companyInfo)
		if err != nil {
			logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow get company info err, botId(%d), err(%+v)", botId, err)
			continue
		}

		userLang := botMap[botId].DefLang
		buildMessage := buildPushMessage(traceCtx, pushExtra, operationData, companyInfo.OpenCurrency, svcCtx.I18nBundle, userLang)
		messageMap[botId] = buildMessage
	}

	// 4. 广播tgbot消息
	for botId, receiverTGIDList := range receiverIdMap {
		for _, receiverTGID := range receiverTGIDList {
			botToken := botMap[botId].BotToken
			message, ok := messageMap[botId]
			if !ok || message == "" {
				continue
			}

			err := workflow.ExecuteActivity(ctx, BroadcastTgbotMessageWorkflowActivity, botToken, receiverTGID, message).Get(ctx, nil)
			if err != nil {
				logx.WithContext(traceCtx).Errorf("BroadcastTgbotMessageWorkflow broadcast tgbot message err, botToken(%s), receiverTGID(%d), err(%+v)", base.MaskToken(botToken), receiverTGID, err)
			}
		}
	}

	return nil
}

func BroadcastTgbotMessageWorkflowActivity(ctx context.Context, botToken string, receiverTGID int64, message string) error {
	if botToken == "" || len(botToken) < 10 {
		logx.WithContext(ctx).Infof("BroadcastTgbotMessageWorkflow bot token is empty, botToken(%s), receiverTGID(%d)", base.MaskToken(botToken), receiverTGID)
		return nil
	}
	if receiverTGID == 0 {
		logx.WithContext(ctx).Infof("BroadcastTgbotMessageWorkflow receiver tg id is empty, botToken(%s), receiverTGID(%d)", base.MaskToken(botToken), receiverTGID)
		return nil
	}
	if message == "" {
		logx.WithContext(ctx).Infof("BroadcastTgbotMessageWorkflow message is empty, botToken(%s), receiverTGID(%d)", base.MaskToken(botToken), receiverTGID)
		return nil
	}

	bot, ok := svcCtx.BotManager.GetBot(context.Background(), botToken)
	if !ok {
		logx.WithContext(ctx).Infof("BroadcastTgbotMessageWorkflow bot not found, botToken(%s), receiverTGID(%d)", base.MaskToken(botToken), receiverTGID)
		return nil
	}

	err := bot.SendMessage(ctx, receiverTGID, message)
	if err != nil {
		logx.WithContext(ctx).Errorf("BroadcastTgbotMessageWorkflow send message err, botToken(%s), receiverTGID(%d), err(%+v)", base.MaskToken(botToken), receiverTGID, err)
		return nil
	}
	return nil
}

func checkCompanyTgBotIsOpen(ctx context.Context, companyId int64) bool {
	logx.WithContext(ctx).Infof("checkCompanyTgBotIsOpen companyID(%d)", companyId)

	companyOtherInfo, err := svcCtx.RpcCli.GetSystemRpcClient().GetCompanyOtherInfo(ctx, &system.GetCompanyOtherInfoRequest{UserId: companyId})
	if err != nil {
		logx.WithContext(ctx).Errorf("checkCompanyTgBotStatus GetCompanyOtherInfo error: %v", err)
		return false
	}
	if companyOtherInfo == nil {
		logx.WithContext(ctx).Errorf("checkCompanyTgBotStatus companyID(%d) companyOtherInfo is nil", companyId)
		return false
	}

	if companyOtherInfo.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("checkCompanyTgBotStatus companyID(%d) companyOtherInfo.BaseResp.Code(%d)", companyId, companyOtherInfo.BaseResp.Code)
		return false
	}

	logx.WithContext(ctx).Infof("checkCompanyTgBotIsOpen companyOtherInfo(%+v)", companyOtherInfo)
	if companyOtherInfo.CompanyOtherInfo.TgBotSwitch == int32(system.SwitchStatus_ON) {
		return true
	}

	return false
}
