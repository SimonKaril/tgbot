package workflows

import (
	"context"
	"errors"
	"fmt"

	"git.168tzi.com/cash/common/protocol/reports"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/samber/lo"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// 广播tgbot消息
func BroadcastTgbotMessageActivity(ctx context.Context, token string, receiverTGID int64, message string) error {
	bot, ok := svcCtx.BotManager.GetBot(ctx, token)
	if !ok {
		return fmt.Errorf("bot not found")
	}

	return bot.SendMessage(ctx, receiverTGID, message)
}

// 从数据库获取tgbot列表
func GetTgbotListActivity(ctx context.Context, botType int32) ([]*model.TgBotToken, error) {
	botTokens, err := svcCtx.DBOperator.TgBotTokensDao.FindByBotType(ctx, botType)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find by bot type err: %w", err)
	}

	enabledBotTokens := make([]*model.TgBotToken, 0)
	for _, botToken := range botTokens {
		if botToken.Status == base.Switch_On {
			enabledBotTokens = append(enabledBotTokens, botToken)
		}
	}

	return enabledBotTokens, nil
}

// 获取push extra列表
func GetPushExtraListActivity(ctx context.Context, botIds []int64) (map[int64]*model.TgBotPushExtra, error) {
	pushExtra, err := svcCtx.DBOperator.TgBotPushExtraDao.FindByBotIDList(ctx, botIds)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find by bot id list err: %w", err)
	}

	pushExtraMap := lo.SliceToMap(pushExtra, func(item *model.TgBotPushExtra) (int64, *model.TgBotPushExtra) {
		return item.BotID, item
	})

	return pushExtraMap, nil
}

// 获取receiverid列表
func GetReceiverIDListActivity(ctx context.Context, botId int64, receiverUserNameList []string) ([]int64, error) {
	logx.WithContext(ctx).Infof("GetReceiverIDListActivity botId: %d, receiverUserNameList: %+v", botId, receiverUserNameList)

	pushExtra, err := svcCtx.DBOperator.TgBotPushExtraDao.FindByBotID(ctx, botId)
	if err != nil {
		return nil, fmt.Errorf("find by bot id err: %w", err)
	}

	if pushExtra == nil {
		return nil, fmt.Errorf("push extra not found")
	}

	logx.WithContext(ctx).Infof("GetReceiverIDListActivity push extra: %+v", pushExtra)

	receiverList, err := svcCtx.DBOperator.TgBotPushReceiversDao.FindByReceiverNameList(ctx, pushExtra.ReceiverIDs)
	if err != nil {
		return nil, fmt.Errorf("find by receiver name list err: %w", err)
	}

	logx.WithContext(ctx).Infof("GetReceiverIDListActivity receiver list: %+v", receiverList)

	receiverTGIDList := make([]int64, len(receiverList))
	for _, receiver := range receiverList {
		if !lo.Contains(receiverUserNameList, receiver.ReceiverName) {
			continue
		}
		receiverTGIDList = append(receiverTGIDList, receiver.ReceiverTGID)
	}

	return receiverTGIDList, nil
}

// 从reports服务获取运营数据
func GetOperationDataActivity(ctx context.Context, companyID int64, agentID int64, pushCycle int32) (*reports.GetOperationStatsForBotResponse, error) {
	response, err := svcCtx.RpcCli.GetReportsRpcClient().GetOperationStatsForBot(ctx, &reports.GetOperationStatsForBotRequest{
		CompanyId: companyID,
		AgentId:   agentID,
		PushCycle: pushCycle,
	})

	if err != nil {
		return nil, fmt.Errorf("get operation stats for bot err: %w", err)
	}

	if response.BaseResp.Code != svcErr.Success {
		return nil, fmt.Errorf("get operation stats for bot err: %s", response.BaseResp.Message)
	}

	return response, nil
}

func GetCompanyInfoActivity(ctx context.Context, companyID int64) (*users.User, error) {
	user, err := svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(ctx, &users.GetUserInfoByUserIdRequest{UserId: companyID})
	if err != nil {
		return nil, fmt.Errorf("get user info by user id err: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	if user.BaseResp.Code != svcErr.Success {
		return nil, fmt.Errorf("get user info by user id err: %s", user.BaseResp.Message)
	}

	return user.User, nil
}
