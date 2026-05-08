package botmenu

import (
	"context"
	"fmt"
	"strconv"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"

	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// handleTopupMenu 充值菜单入口 - 显示【自营】【三方】【返回】按钮
func handleTopupMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, menu *model.TgBotMenu, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle,
	companyId, agentId int64) error {

	// 检查是否有可用的充值配置（按菜单ID查询）
	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupMenu failed to get recharge configs: %v", err)
		return err
	}

	if configs == nil || len(configs) == 0 {
		// 没有配置充值通道
		localizer := i18n.NewLocalizer(i18nBundle, userLang)
		noChannelText := localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.TopupNoChannel,
		})
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   noChannelText,
		})
		return err
	}

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	selectTypeText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupSelectType,
	})

	// 构建按钮：自营 / 三方 / 返回
	selfOpBtnText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupSelfOperated,
	})
	thirdPartyBtnText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupThirdParty,
	})
	backBtnText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupBack,
	})

	// 加密回调数据（包含 menuID 用于后续查询）
	selfOpData, _ := base.Encrypt(
		fmt.Sprintf("%s%s%s:%d", base.TopupCallbackPrefix, "type:", base.TopupTypeSelfOp, menu.ID),
		strconv.FormatInt(tgUpdate.UserChatId, 10),
	)
	thirdPartyData, _ := base.Encrypt(
		fmt.Sprintf("%s%s%s:%d", base.TopupCallbackPrefix, "type:", base.TopupTypeThirdParty, menu.ID),
		strconv.FormatInt(tgUpdate.UserChatId, 10),
	)
	backData, _ := base.Encrypt(
		fmt.Sprintf("%s%s", base.TopupCallbackPrefix, "back"),
		strconv.FormatInt(tgUpdate.UserChatId, 10),
	)

	inlineButtons := [][]models.InlineKeyboardButton{
		{
			{Text: selfOpBtnText, CallbackData: selfOpData},
			{Text: thirdPartyBtnText, CallbackData: thirdPartyData},
		},
		{
			{Text: backBtnText, CallbackData: backData},
		},
	}

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   selectTypeText,
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: inlineButtons,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupMenu failed to send message: %v", err)
		return err
	}

	return nil
}

// handleTopupTypeCallback 用户选择自营/三方后，显示具体通道按钮
func handleTopupTypeCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, channelType string, menuID int64) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 查询该菜单下的充值配置
	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menuID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupTypeCallback failed to get recharge configs: %v", err)
		return err
	}

	// 过滤指定通道类型
	channelTypeInt, _ := strconv.ParseInt(channelType, 10, 32)
	var filteredConfigs []model.TgBotRechargeConfig
	for _, cfg := range configs {
		if cfg.ChannelType == int32(channelTypeInt) && cfg.DeletedAt == 0 {
			filteredConfigs = append(filteredConfigs, *cfg)
		}
	}

	if len(filteredConfigs) == 0 {
		noChannelText := localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.TopupNoChannel,
		})
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   noChannelText,
		})
		return err
	}

	selectMethodText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupSelectMethod,
	})
	backBtnText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupBack,
	})

	// 构建通道按钮
	inlineButtons := make([][]models.InlineKeyboardButton, 0)
	row := make([]models.InlineKeyboardButton, 0)

	for i, cfg := range filteredConfigs {
		// 每行最多2个按钮
		if i > 0 && i%2 == 0 {
			inlineButtons = append(inlineButtons, row)
			row = make([]models.InlineKeyboardButton, 0)
		}

		callbackData, _ := base.Encrypt(
			fmt.Sprintf("%schannel:%d:%d", base.TopupCallbackPrefix, cfg.ID, menuID),
			strconv.FormatInt(tgUpdate.UserChatId, 10),
		)

		row = append(row, models.InlineKeyboardButton{
			Text:         cfg.AliasName,
			CallbackData: callbackData,
		})
	}
	if len(row) > 0 {
		inlineButtons = append(inlineButtons, row)
	}

	// 添加返回按钮
	backData, _ := base.Encrypt(
		fmt.Sprintf("%s%s", base.TopupCallbackPrefix, "back"),
		strconv.FormatInt(tgUpdate.UserChatId, 10),
	)
	inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
		{Text: backBtnText, CallbackData: backData},
	})

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   selectMethodText,
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: inlineButtons,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupTypeCallback failed to send message: %v", err)
		return err
	}

	return nil
}

// handleTopupChannelCallback 用户选择具体通道后的处理
func handleTopupChannelCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, configId string) error {

	// 查询充值配置
	configIdInt, err := strconv.ParseInt(configId, 10, 64)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback invalid configId: %v", err)
		return err
	}

	configs, err := dBOperator.TgBotRechargeCfgDao.FindList(ctx, companyId, 0)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback failed to get recharge configs: %v", err)
		return err
	}

	var selectedConfig *model.TgBotRechargeConfig
	for _, cfg := range configs {
		if cfg.ID == configIdInt {
			selectedConfig = cfg
			break
		}
	}

	if selectedConfig == nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback config not found: %d", configIdInt)
		return fmt.Errorf("config not found: %d", configIdInt)
	}

	// 根据通道类型处理
	switch selectedConfig.ChannelType {
	case 1: // 自营通道 - 发送信息文案
		return handleSelfOperatedChannel(ctx, b, tgUpdate, userLang, dBOperator, selectedConfig, i18nBundle, companyId)
	case 2: // 三方通道 - 打开 WebApp
		return handleThirdPartyChannel(ctx, b, tgUpdate, userLang, selectedConfig, i18nBundle)
	default:
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback unknown channel type: %d", selectedConfig.ChannelType)
		return fmt.Errorf("unknown channel type: %d", selectedConfig.ChannelType)
	}
}

// handleSelfOperatedChannel 自营通道 - 发送充值信息
func handleSelfOperatedChannel(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, config *model.TgBotRechargeConfig, i18nBundle *i18n.Bundle,
	companyId int64) error {

	// TODO: 从 Cashflow RPC 或配置中获取详细的支付信息（银行名/账号/地址等）
	// 目前先发送配置的基本信息

	text := fmt.Sprintf("充值通道: %s\n币种: %s\n支付模式: %s",
		config.AliasName,
		config.WalletType,
		config.PayMode,
	)

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   text,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleSelfOperatedChannel failed to send message: %v", err)
		return err
	}

	return nil
}

// handleThirdPartyChannel 三方通道 - 打开 WebApp
func handleThirdPartyChannel(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	config *model.TgBotRechargeConfig, i18nBundle *i18n.Bundle) error {

	// TODO: 获取三方通道的 WebApp URL
	// 目前先发送提示信息

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	confirmText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupConfirm,
	})

	// TODO: 替换为实际的 WebApp URL
	webAppURL := fmt.Sprintf("https://example.com/topup?config_id=%d", config.ID)

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   fmt.Sprintf("正在跳转到三方充值页面..."),
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{
					{
						Text:   confirmText,
						WebApp: &models.WebAppInfo{URL: webAppURL},
					},
				},
			},
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleThirdPartyChannel failed to send message: %v", err)
		return err
	}

	return nil
}

// HandleTopupCallback 处理充值相关的回调数据
func HandleTopupCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, topupAction string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64) error {

	logx.WithContext(ctx).Infof("HandleTopupCallback action: %s", topupAction)

	// 解析回调动作
	// 格式: "type:1:123" (type:channelType:menuID) / "channel:123:456" (channel:configID:menuID) / "back"
	var action, param, menuIDStr string
	if n, _ := fmt.Sscanf(topupAction, "%s:%s:%s", &action, &param, &menuIDStr); n < 2 {
		// 尝试只解析两个参数
		if n, _ = fmt.Sscanf(topupAction, "%s:%s", &action, &param); n < 1 {
			action = topupAction
		}
	}

	menuID, _ := strconv.ParseInt(menuIDStr, 10, 64)

	switch action {
	case "type":
		// 用户选择通道类型（自营/三方）
		return handleTopupTypeCallback(ctx, b, tgUpdate, tgUpdate.LangCode, rpc, dBOperator, i18nBundle, companyId, agentId, param, menuID)
	case "channel":
		// 用户选择具体通道
		return handleTopupChannelCallback(ctx, b, tgUpdate, tgUpdate.LangCode, rpc, dBOperator, i18nBundle, companyId, agentId, param)
	case "back":
		// 返回 - 重新显示充值菜单
		// 需要获取当前菜单信息
		return nil
	default:
		logx.WithContext(ctx).Errorf("HandleTopupCallback unknown action: %s", action)
		return fmt.Errorf("unknown topup action: %s", action)
	}
}
