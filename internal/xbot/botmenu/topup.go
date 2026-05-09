package botmenu

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"

	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// ============================================================
// Step 1: 充值入口 - 选择钱包
// ============================================================

// handleTopupMenu 充值菜单入口
// 规则：仅一种钱包→跳过选择直接进通道；两种钱包→展示选择
func handleTopupMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, menu *model.TgBotMenu, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle,
	companyId, agentId int64) error {

	// 查询菜单下所有充值配置
	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupMenu FindByMenuID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}
	if len(configs) == 0 {
		return sendNoChannelMsg(ctx, b, tgUpdate, userLang, i18nBundle)
	}

	// 收集配置中涉及的所有钱包币种（去重）
	configCurrencies := collectConfigCurrencies(configs)

	// 查询用户钱包
	//account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)
	//userResp, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{
	//	Account:   account,
	//	CompanyId: companyId,
	//})
	//if err != nil || userResp.BaseResp.Code != svcErr.Success || userResp.User.Id == 0 {
	//	logx.WithContext(ctx).Errorf("handleTopupMenu GetUserInfoByAccount err: %v, userId: %d", err, tgUpdate.UserId)
	//	return err
	//}
	//
	//// 取交集: 用户拥有的钱包 ∩ 配置中的钱包
	//availableCurrencies := intersectCurrencies(userResp.User.OpenCurrency, configCurrencies)
	//
	//if len(availableCurrencies) == 0 {
	//	return sendNoChannelMsg(ctx, b, tgUpdate, userLang, i18nBundle)
	//}

	// 若仅一种钱包，跳过选择直接进类型选择
	if len(configCurrencies) == 1 {
		return handleTopupWalletCallback(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, configCurrencies[0], menu.ID)
	}

	// 两种钱包，展示选择
	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	selectWalletText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupSelectWallet,
	})

	inlineButtons := make([][]models.InlineKeyboardButton, 0)
	row := make([]models.InlineKeyboardButton, 0)
	for i, currency := range configCurrencies {
		if i > 0 && i%2 == 0 {
			inlineButtons = append(inlineButtons, row)
			row = make([]models.InlineKeyboardButton, 0)
		}
		callbackData, _ := base.Encrypt(
			fmt.Sprintf("%swallet:%s:%d", base.TopupCallbackPrefix, currency, menu.ID),
			strconv.FormatInt(tgUpdate.UserChatId, 10),
		)
		row = append(row, models.InlineKeyboardButton{
			Text:         currency,
			CallbackData: callbackData,
		})
	}
	if len(row) > 0 {
		inlineButtons = append(inlineButtons, row)
	}

	// 返回按钮
	inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
		{Text: localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupBack}),
			CallbackData: mustEncrypt(fmt.Sprintf("%sback", base.TopupCallbackPrefix), tgUpdate.UserChatId)},
	})

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      tgUpdate.UserChatId,
		Text:        selectWalletText,
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
	})
	return err
}

// ============================================================
// Step 2: 选择支付类型（自营/三方）
// ============================================================

// handleTopupWalletCallback 用户选择钱包后展示支付类型按钮
func handleTopupWalletCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, walletCurrency string, menuID int64) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 查询该菜单下该钱包的充值配置，检查有哪些通道类型
	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menuID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupWalletCallback FindByMenuID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	// 收集该钱包下存在的通道类型（去重）
	typeSet := make(map[int32]bool)
	for _, cfg := range configs {
		if cfg.WalletType == walletCurrency && cfg.DeletedAt == 0 {
			typeSet[cfg.ChannelType] = true
		}
	}

	// 若仅一种通道类型，跳过选择直接进通道
	if len(typeSet) == 1 {
		var onlyType int32
		for t := range typeSet {
			onlyType = t
		}
		return handleTopupChannelStep(ctx, b, tgUpdate, userLang, dBOperator, rpc, i18nBundle,
			companyId, agentId, walletCurrency, menuID, onlyType)
	}

	// 多种通道类型，展示选择按钮
	selectTypeText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.TopupSelectType,
	})

	inlineButtons := make([][]models.InlineKeyboardButton, 0)

	if typeSet[1] {
		selfOpBtnText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupSelfOperated})
		callbackData := mustEncrypt(
			fmt.Sprintf("%stype:1:%s:%d", base.TopupCallbackPrefix, walletCurrency, menuID),
			tgUpdate.UserChatId,
		)
		inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
			{Text: selfOpBtnText, CallbackData: callbackData},
		})
	}
	if typeSet[2] {
		thirdPartyBtnText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupThirdParty})
		callbackData := mustEncrypt(
			fmt.Sprintf("%stype:2:%s:%d", base.TopupCallbackPrefix, walletCurrency, menuID),
			tgUpdate.UserChatId,
		)
		inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
			{Text: thirdPartyBtnText, CallbackData: callbackData},
		})
	}

	// 返回按钮
	inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
		{Text: localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupBack}),
			CallbackData: mustEncrypt(fmt.Sprintf("%sback", base.TopupCallbackPrefix), tgUpdate.UserChatId)},
	})

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      tgUpdate.UserChatId,
		Text:        selectTypeText,
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
	})
	return err
}

// handleTopupTypeCallback 用户选择支付类型后展示通道按钮
func handleTopupTypeCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, channelType int32, walletCurrency string, menuID int64) error {

	return handleTopupChannelStep(ctx, b, tgUpdate, userLang, dBOperator, rpc, i18nBundle,
		companyId, agentId, walletCurrency, menuID, channelType)
}

// ============================================================
// Step 4 选择充值通道（按钱包+类型过滤）
// ============================================================

// handleTopupChannelStep 展示通道按钮（一行一个，按 AliasName 显示）
func handleTopupChannelStep(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle,
	companyId, agentId int64, walletCurrency string, menuID int64, channelType int32) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 查询该菜单下充值配置，按钱包币种 + 通道类型过滤

	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menuID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelStep FindByMenuID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	var filtered []*model.TgBotRechargeConfig
	for _, cfg := range configs {
		if cfg.WalletType == walletCurrency && cfg.ChannelType == channelType && cfg.DeletedAt == 0 {
			filtered = append(filtered, cfg)
		}
	}

	if len(filtered) == 0 {
		return sendNoChannelMsg(ctx, b, tgUpdate, userLang, i18nBundle)
	}

	// 展示通道按钮：一行一个（AliasName 作为按钮文本）
	inlineButtons := make([][]models.InlineKeyboardButton, 0)
	for _, cfg := range filtered {
		callbackData := mustEncrypt(
			fmt.Sprintf("%schannel:%d:%s:%d", base.TopupCallbackPrefix, cfg.ID, walletCurrency, menuID),
			tgUpdate.UserChatId,
		)
		config, _ := rpc.GetCashflowClient().GetDepositConfig(ctx, &cashFlow.GetDepositConfigRequest{Id: cfg.DepositConfigID})
		var displayName string
		if config != nil && config.DepositConfig != nil && config.DepositConfig.Extra != nil {
			names := config.DepositConfig.Extra.FrontendNames
			// 获取名称，如果不存在则使用默认值
			if val, ok := names[userLang]; ok {
				displayName = val
			}
		}

		inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
			{Text: displayName, CallbackData: callbackData},
		})
	}

	// 返回按钮
	inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
		{Text: localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupBack}),
			CallbackData: mustEncrypt(fmt.Sprintf("%sback", base.TopupCallbackPrefix), tgUpdate.UserChatId)},
	})

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      tgUpdate.UserChatId,
		Text:        localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupSelectMethod}),
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
	})
	return err
}

// ============================================================
// Step 5: 选择/输入金额
// ============================================================

// handleTopupChannelCallback 用户选择通道后展示金额选择
func handleTopupChannelCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, configID int64, walletCurrency string, menuID int64) error {

	// 查询充值配置
	config, err := dBOperator.TgBotRechargeCfgDao.FindByID(ctx, configID)
	//	depositConfig, _ := rpc.GetCashflowClient().GetDepositConfig(ctx, &cashFlow.GetDepositConfigRequest{Id: config.DepositConfigID})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback FindByID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	// 根据通道类型处理
	switch config.ChannelType {
	case 1: // 自营通道 - 展示自营信息文案
		return handleSelfOperatedChannel(ctx, b, tgUpdate, userLang, dBOperator, rpc, config, i18nBundle, companyId)
	case 2: // 三方通道 - 打开 WebApp
		return handleThirdPartyChannel(ctx, b, tgUpdate, userLang, config, i18nBundle)
	default:
		return fmt.Errorf("unknown channel type: %d", config.ChannelType)
	}
}

// ============================================================
// Step 6: 自营/三方处理
// ============================================================

// handleSelfOperatedChannel 自营通道 - 展示配置的自营信息文案
func handleSelfOperatedChannel(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, rpc *rpcclient.RpcClient, config *model.TgBotRechargeConfig,
	i18nBundle *i18n.Bundle, companyId int64) error {

	// TODO: 从 RPC 获取 depositConfig 的详细支付信息（银行名/账号/地址/二维码等）
	// 目前先发送配置的基本信息
	text := fmt.Sprintf("充值通道: %s\n币种: %s", config.AliasName, config.WalletType)

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   text,
	})
	return err
}

// handleThirdPartyChannel 三方通道 - 打开 WebApp
func handleThirdPartyChannel(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	config *model.TgBotRechargeConfig, i18nBundle *i18n.Bundle) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	confirmText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupConfirm})

	// TODO: 替换为实际的 WebApp URL
	webAppURL := fmt.Sprintf("https://example.com/topup?config_id=%d", config.ID)

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   "正在跳转到三方充值页面...",
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: confirmText, WebApp: &models.WebAppInfo{URL: webAppURL}}},
			},
		},
	})
	return err
}

// ============================================================
// 回调路由
// ============================================================

// HandleTopupCallback 处理充值相关的回调数据
func HandleTopupCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, topupAction string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64) error {

	logx.WithContext(ctx).Infof("HandleTopupCallback action: %s, userId: %d", topupAction, tgUpdate.UserId)

	// 按冒号分割解析
	parts := strings.SplitN(topupAction, ":", -1)
	if len(parts) == 0 {
		return fmt.Errorf("empty topup action")
	}

	action := parts[0]

	switch action {
	case "wallet":
		// wallet:{currency}:{menuID}
		if len(parts) < 3 {
			return fmt.Errorf("invalid wallet callback: %s", topupAction)
		}
		walletCurrency := parts[1]
		menuID, _ := strconv.ParseInt(parts[2], 10, 64)
		return handleTopupWalletCallback(ctx, b, tgUpdate, tgUpdate.LangCode, rpc, dBOperator, i18nBundle,
			companyId, agentId, walletCurrency, menuID)

	case "type":
		// type:{channelType}:{walletCurrency}:{menuID}
		if len(parts) < 4 {
			return fmt.Errorf("invalid type callback: %s", topupAction)
		}
		channelType, _ := strconv.ParseInt(parts[1], 10, 32)
		walletCurrency := parts[2]
		menuID, _ := strconv.ParseInt(parts[3], 10, 64)
		return handleTopupTypeCallback(ctx, b, tgUpdate, tgUpdate.LangCode, rpc, dBOperator, i18nBundle,
			companyId, agentId, int32(channelType), walletCurrency, menuID)

	case "channel":
		// channel:{configID}:{walletCurrency}:{menuID}
		if len(parts) < 4 {
			return fmt.Errorf("invalid channel callback: %s", topupAction)
		}
		configID, _ := strconv.ParseInt(parts[1], 10, 64)
		walletCurrency := parts[2]
		menuID, _ := strconv.ParseInt(parts[3], 10, 64)
		return handleTopupChannelCallback(ctx, b, tgUpdate, tgUpdate.LangCode, rpc, dBOperator, i18nBundle,
			companyId, agentId, configID, walletCurrency, menuID)

	case "back":
		// 返回 - 不做处理，由前端/Telegram原生返回处理
		return nil

	default:
		logx.WithContext(ctx).Errorf("HandleTopupCallback unknown action: %s, userId: %d", action, tgUpdate.UserId)
		return fmt.Errorf("unknown topup action: %s", action)
	}
}

// ============================================================
// 工具函数
// ============================================================

// collectConfigCurrencies 收集充值配置中涉及的所有钱包币种（去重）
func collectConfigCurrencies(configs []*model.TgBotRechargeConfig) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, cfg := range configs {
		if cfg.WalletType != "" && !seen[cfg.WalletType] {
			seen[cfg.WalletType] = true
			result = append(result, cfg.WalletType)
		}
	}
	return result
}

// intersectCurrencies 取用户钱包与配置钱包的交集
func intersectCurrencies(userCurrencies []string, configCurrencies []string) []string {
	userSet := make(map[string]bool)
	for _, c := range userCurrencies {
		userSet[c] = true
	}
	result := make([]string, 0)
	for _, c := range configCurrencies {
		if userSet[c] {
			result = append(result, c)
		}
	}
	return result
}

// sendNoChannelMsg 发送无可用通道提示
func sendNoChannelMsg(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	i18nBundle *i18n.Bundle) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupRequireOneConfig})
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   text,
	})
	return err
}

// mustEncrypt 加密回调数据（忽略错误）
func mustEncrypt(data string, chatID int64) string {
	encrypted, _ := base.Encrypt(data, strconv.FormatInt(chatID, 10))
	return encrypted
}
