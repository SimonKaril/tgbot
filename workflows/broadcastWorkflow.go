package workflows

import (
	"context"
	"fmt"
	"time"

	"git.168tzi.com/cash/common/protocol/reports"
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
	traceCtx := GetTraceCtxFromTraceId(traceId)
	logx.WithContext(traceCtx).Infof("DepositPromotionWorkflow start")

	// 1. 获取tgbot列表
	botTokens := make([]*model.TgBotToken, 0)
	err := workflow.ExecuteActivity(ctx, GetTgbotListActivity, int32(model.BotTypePush)).Get(ctx, &botTokens)
	if err != nil {
		logx.WithContext(traceCtx).Errorf("get tgbot list err: %+v", err)
		return err
	}
	if len(botTokens) == 0 {
		logx.WithContext(traceCtx).Errorf("bot tokens is empty")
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
		logx.WithContext(traceCtx).Errorf("get push extra list err: %+v", err)
		return err
	}
	if len(pushExtraMap) == 0 {
		logx.WithContext(traceCtx).Errorf("push extra map is empty")
		return fmt.Errorf("push extra map is empty")
	}

	// 2.1 过滤符合args.PushCycle和args.PushTimeZone的push extra
	receiverIdMap := make(map[int64][]int64)
	for botId, pushExtra := range pushExtraMap {
		if pushExtra.PushCycle == args.PushCycle && pushExtra.PublishTimeZone == args.PushTimeZone && pushExtra.PublishTime == args.PushTime {
			receiverIdList := make([]int64, 0)
			err := workflow.ExecuteActivity(ctx, GetReceiverIDListActivity, botId, []string(pushExtra.ReceiverIDs)).Get(ctx, &receiverIdList)
			if err != nil {
				return err
			}
			receiverIdMap[botId] = receiverIdList
		}
		delete(pushExtraMap, botId)
	}

	if len(receiverIdMap) == 0 {
		logx.WithContext(traceCtx).Errorf("receiver id map is empty")
		return nil
	}

	//3 构建消息
	messageMap := make(map[int64]string)
	for botId, pushExtra := range pushExtraMap {
		operationData := &reports.GetOperationStatsForBotResponse{}
		err := workflow.ExecuteActivity(ctx, GetOperationDataActivity, botId).Get(ctx, &operationData)
		if err != nil {
			return err
		}

		userLang := botMap[botId].DefLang
		buildMessage := buildPushMessage(traceCtx, pushExtra, operationData, svcCtx.I18nBundle, userLang)
		messageMap[botId] = buildMessage
	}

	// 4. 广播tgbot消息
	for botId, receiverTGIDList := range receiverIdMap {
		for _, receiverTGID := range receiverTGIDList {
			botToken := botMap[botId].BotToken
			message := messageMap[botId]
			err := workflow.ExecuteActivity(ctx, BroadcastTgbotMessageWorkflowActivity, botToken, receiverTGID, message).Get(ctx, nil)
			if err != nil {
				logx.WithContext(traceCtx).Errorf("broadcast tgbot message err, botToken(%s), receiverTGID(%d), err(%+v)", botToken, receiverTGID, err)
			}
		}
	}

	return nil
}

func BroadcastTgbotMessageWorkflowActivity(ctx context.Context, botToken string, receiverTGID int64, message string) error {
	if botToken == "" {
		return fmt.Errorf("bot token is empty")
	}
	if receiverTGID == 0 {
		return fmt.Errorf("receiver tg id is empty")
	}
	if message == "" {
		return fmt.Errorf("message is empty")
	}

	bot, ok := svcCtx.BotManager.GetBot(context.Background(), botToken)
	if !ok {
		return fmt.Errorf("bot not found")
	}

	return bot.SendMessage(ctx, receiverTGID, message)
}
