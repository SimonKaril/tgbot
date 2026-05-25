package botmenu

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/cache"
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
	companyId, agentId int64, tgBotCache cache.TgBotCache) error {

	clearWithdrawSessionForTopup(ctx, tgBotCache, tgUpdate.UserId)

	logx.WithContext(ctx).Infof("handleTopupMenu IN userId:%d, menuId:%d, menuName:%s, text:%s, chatId:%d",
		tgUpdate.UserId, menu.ID, menu.Name, tgUpdate.Text, tgUpdate.UserChatId)

	// 查询菜单下所有充值配置
	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupMenu FindByMenuID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}
	if len(configs) == 0 {
		return sendTopupI18nMsg(ctx, b, tgUpdate, userLang, i18nBundle, base.TopupRequireOneConfig)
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
		if cfg.WalletType == walletCurrency && cfg.Status == model.RechargeConfigStatusNormal {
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
	logx.WithContext(ctx).Infof("handleTopupChannelStep userLang: %+v,walletCurrency: %v, menuID: %v, channelType: %d", userLang, walletCurrency, menuID, channelType)
	// 查询该菜单下充值配置，按钱包币种 + 通道类型过滤

	configs, err := dBOperator.TgBotRechargeCfgDao.FindByMenuID(ctx, menuID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelStep FindByMenuID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	var filtered []*model.TgBotRechargeConfig
	for _, cfg := range configs {
		if cfg.WalletType == walletCurrency && cfg.ChannelType == channelType &&
			cfg.Status == model.RechargeConfigStatusNormal {
			filtered = append(filtered, cfg)
		}
	}

	if len(filtered) == 0 {
		return sendTopupI18nMsg(ctx, b, tgUpdate, userLang, i18nBundle, base.TopupNoChannel)
	}

	// 展示通道按钮：一行一个（AliasName 作为按钮文本）
	inlineButtons := make([][]models.InlineKeyboardButton, 0)
	lang := base.CorrectLangCashFlowType(userLang)
	for _, cfg := range filtered {
		callbackData := mustEncrypt(
			fmt.Sprintf("%schannel:%d:%s:%d", base.TopupCallbackPrefix, cfg.ID, walletCurrency, menuID),
			tgUpdate.UserChatId,
		)
		req := &cashFlow.GetDepositConfigRequest{Id: cfg.DepositConfigID}
		logx.WithContext(ctx).Infof("RPC GetDepositConfig req: %+v, userId: %d", req, tgUpdate.UserId)
		config, rpcErr := rpc.GetCashflowClient().GetDepositConfig(ctx, req)
		logx.WithContext(ctx).Infof("RPC GetDepositConfig resp: %+v, err: %v, userId: %d", config, rpcErr, tgUpdate.UserId)
		if rpcErr != nil {
			logx.WithContext(ctx).Errorf("handleTopupChannelStep GetDepositConfig err: %v, depositConfigID: %d, userId: %d", rpcErr, cfg.DepositConfigID, tgUpdate.UserId)
		} else if config != nil && config.DepositConfig != nil && config.DepositConfig.Extra != nil && config.DepositConfig.Disabled == false {
			names := config.DepositConfig.Extra.FrontendNames
			displayName, _ := names[lang]
			inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
				{Text: displayName, CallbackData: callbackData},
			})
		}

	}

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
	companyId, agentId int64, configID int64, walletCurrency string, menuID int64, tgBotCache cache.TgBotCache) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 查询充值配置
	config, err := dBOperator.TgBotRechargeCfgDao.FindByID(ctx, configID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback FindByID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	// 从 RPC 获取 depositConfig 的预设金额和限额
	var presetAmounts []int32
	var minAmount, maxAmount int64
	req := &cashFlow.GetDepositConfigRequest{Id: config.DepositConfigID}
	logx.WithContext(ctx).Infof("RPC GetDepositConfig req: %+v, userId: %d", req, tgUpdate.UserId)
	depositConfig, rpcErr := rpc.GetCashflowClient().GetDepositConfig(ctx, req)
	logx.WithContext(ctx).Infof("RPC GetDepositConfig resp: %+v, err: %v, userId: %d", depositConfig, rpcErr, tgUpdate.UserId)
	if rpcErr != nil {
		logx.WithContext(ctx).Errorf("handleTopupChannelCallback GetDepositConfig err: %v, depositConfigID: %d, userId: %d", rpcErr, config.DepositConfigID, tgUpdate.UserId)
	} else if depositConfig != nil && depositConfig.DepositConfig != nil && depositConfig.DepositConfig.Extra != nil {
		presetAmounts = depositConfig.DepositConfig.Extra.ShortcutAmountList
		minAmount = depositConfig.DepositConfig.Extra.LowestAmount
		maxAmount = depositConfig.DepositConfig.Extra.HighestAmount
	}

	// 构建金额选择提示文案
	selectAmountText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupSelectOrEnterAmount})
	if minAmount > 0 && maxAmount > 0 {
		limitText, _ := localizer.Localize(&i18n.LocalizeConfig{
			MessageID: base.TopupAmountLimit,
			TemplateData: map[string]interface{}{
				"Min":      minAmount,
				"Max":      maxAmount,
				"Currency": walletCurrency,
			},
		})
		selectAmountText = fmt.Sprintf("%s %s", selectAmountText, limitText)
	}

	// 构建金额按钮布局
	inlineButtons := buildAmountButtons(presetAmounts, configID, walletCurrency, menuID, tgUpdate.UserChatId)

	if tgBotCache != nil {
		if pendingErr := tgBotCache.SetTopupPending(ctx, tgUpdate.UserId, configID, walletCurrency, menuID); pendingErr != nil {
			logx.WithContext(ctx).Errorf("handleTopupChannelCallback SetTopupPending err: %v, userId: %d", pendingErr, tgUpdate.UserId)
		}
	}

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      tgUpdate.UserChatId,
		Text:        selectAmountText,
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
	})
	return err
}

// buildAmountButtons 根据预设金额构建按钮布局
// 1~3个:每行1个, 4个:2×2, 5个:5行×1列, 6个:2×3, 7个:7行×1列, 8个:4×2, 9个:3×3
func buildAmountButtons(amounts []int32, configID int64, walletCurrency string, menuID int64, chatID int64) [][]models.InlineKeyboardButton {
	if len(amounts) == 0 {
		return nil
	}

	cols := 1
	switch len(amounts) {
	case 4, 8:
		cols = 2
	case 6, 9:
		cols = 3
	}

	buttons := make([][]models.InlineKeyboardButton, 0)
	row := make([]models.InlineKeyboardButton, 0)

	for _, amount := range amounts {
		amountStr := strconv.FormatInt(int64(amount), 10)
		callbackData := mustEncrypt(
			fmt.Sprintf("%samount:%s:%d:%s:%d", base.TopupCallbackPrefix, amountStr, configID, walletCurrency, menuID),
			chatID,
		)
		row = append(row, models.InlineKeyboardButton{
			Text:         amountStr,
			CallbackData: callbackData,
		})

		if len(row) >= cols {
			buttons = append(buttons, row)
			row = make([]models.InlineKeyboardButton, 0)
		}
	}
	if len(row) > 0 {
		buttons = append(buttons, row)
	}

	return buttons
}

// HandleTopupAmountCallback 用户选择/输入金额后的处理（导出供 bothandler 调用）
func HandleTopupAmountCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, amount string, configID int64, walletCurrency string, menuID int64, tgBotCache cache.TgBotCache) error {

	return handleTopupAmountCallback(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
		companyId, agentId, amount, configID, walletCurrency, menuID, tgBotCache)
}

// handleTopupAmountCallback 用户选择/输入金额后的处理
func handleTopupAmountCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, amount string, configID int64, walletCurrency string, menuID int64, tgBotCache cache.TgBotCache) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 查询充值配置
	config, err := dBOperator.TgBotRechargeCfgDao.FindByID(ctx, configID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleTopupAmountCallback FindByID err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	// 从 RPC 获取限额信息进行校验
	req := &cashFlow.GetDepositConfigRequest{Id: config.DepositConfigID}
	logx.WithContext(ctx).Infof("RPC GetDepositConfig req: %+v, userId: %d", req, tgUpdate.UserId)
	depositConfig, rpcErr := rpc.GetCashflowClient().GetDepositConfig(ctx, req)
	logx.WithContext(ctx).Infof("RPC GetDepositConfig resp: %+v, err: %v, userId: %d", depositConfig, rpcErr, tgUpdate.UserId)
	if rpcErr != nil {
		logx.WithContext(ctx).Errorf("handleTopupAmountCallback GetDepositConfig err: %v, depositConfigID: %d, userId: %d", rpcErr, config.DepositConfigID, tgUpdate.UserId)
	}

	ok, errText := validateTopupAmount(amount, depositConfig, localizer)
	if !ok {
		_ = sendTopupAmountValidationError(ctx, b, tgUpdate.UserChatId, errText)
		return nil
	}

	clearTopupPending(ctx, tgBotCache, tgUpdate.UserId)

	// 根据通道类型处理
	switch config.ChannelType {
	case 1:
		return handleSelfOperatedChannel(ctx, b, tgUpdate, userLang, dBOperator, rpc, config, i18nBundle, companyId, amount)
	case 2:
		return handleThirdPartyChannel(ctx, b, tgUpdate, userLang, rpc, config, i18nBundle, companyId, amount)
	default:
		return fmt.Errorf("unknown channel type: %d", config.ChannelType)
	}
}

// ============================================================
// Step 6: 自营/三方处理
// ============================================================

// handleSelfOperatedChannel 自营通道 - 按菜单内容方式解析自营信息文案
func handleSelfOperatedChannel(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, rpc *rpcclient.RpcClient, config *model.TgBotRechargeConfig,
	i18nBundle *i18n.Bundle, companyId int64, amount string) error {

	// 获取菜单内容
	menuContent, err := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, config.MenuID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleSelfOperatedChannel FindByMenuID err: %v, menuID: %d, userId: %d", err, config.MenuID, tgUpdate.UserId)
		return err
	}

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	if menuContent == nil || len(menuContent.Content) == 0 {
		// 没有配置文案，发送默认信息
		text, _ := localizer.Localize(&i18n.LocalizeConfig{
			MessageID: base.TopupChannelInfo,
			TemplateData: map[string]interface{}{
				"Channel":  config.AliasName,
				"Currency": config.WalletType,
				"Amount":   amount,
			},
		})
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{ChatID: tgUpdate.UserChatId, Text: text})
		return err
	}

	// 获取 bot 信息（processTopupFunctionTemplate 需要）
	botInfo, err := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
	if err != nil || botInfo == nil {
		logx.WithContext(ctx).Errorf("handleSelfOperatedChannel FindByToken err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}
	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)
	userResp, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil || userResp == nil || userResp.BaseResp.Code != svcErr.Success || userResp.User == nil || userResp.User.Id == 0 {
		logx.WithContext(ctx).Errorf("handleSelfOperatedChannel getUserInfoByAccount error: %+v", err)
		return err
	}
	if abortIfUserBlockedBeforeCashflowOrder(ctx, rpc, b, tgUpdate.UserChatId, localizer, userResp.User.Id, false, false,
		"handleSelfOperatedChannel pre-check user status") {
		return nil
	}
	//创建充值订单
	req := &cashFlow.CreateDepositOrderRequest{
		Amount:          amount,
		UserId:          userResp.User.Id,
		DepositConfigId: config.DepositConfigID,
		Timezone:        "",
		CompanyId:       companyId,
		CreatorId:       userResp.User.Id,
		PayAmount:       amount,
		Currency:        config.WalletType,
		BankName:        "",
		ExRate:          "",
		UserAccountId:   0,
		BackUrl:         "",
		RealName:        "",
		DeviceType:      "",
	}
	logx.WithContext(ctx).Infof("CreateDepositOrderRequest (%v)", req)
	order, err := rpc.GetCashflowClient().CreateDepositOrder(ctx, req)
	logx.WithContext(ctx).Infof("CreateDepositOrderResp (%v)", order)
	code, shouldAbort := evaluateCashflowCreateOrderResult(order, err)
	if shouldAbort {
		handleCashflowCreateOrderFailure(ctx, b, tgUpdate.UserChatId, localizer, code, err,
			"handleSelfOperatedChannel CreateDepositOrder", false)
		return nil
	}
	// 遍历内容寻找用户语言对应的文本
	var text string
	for _, content := range menuContent.Content {
		langType := base.CorrectLangType(content.LangType)
		if langType == userLang {
			text = content.Text
			break
		}
	}

	// 处理模板中的功能标记 {{function_key}}（透传用户所选充值配置 ID）
	processed := processTopupFunctionTemplate(ctx, text, tgUpdate, dBOperator, companyId, rpc, i18nBundle, userLang, botInfo, config.DepositConfigID)
	caption, entities := makeStartLinkCopyable(processed.Text)
	return sendTopupMenuContent(ctx, b, tgUpdate.UserChatId, caption, entities, processed.TopupQRPNG)
}

// handleThirdPartyChannel 三方通道 - 打开 WebApp
func handleThirdPartyChannel(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, config *model.TgBotRechargeConfig, i18nBundle *i18n.Bundle, companyId int64, amount string) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	confirmText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupConfirm})
	redirectingText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupRedirecting})
	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)
	userResp, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil || userResp == nil || userResp.BaseResp.Code != svcErr.Success || userResp.User == nil || userResp.User.Id == 0 {
		logx.WithContext(ctx).Errorf("handleThirdPartyChannel getUserInfoByAccount error: %+v", err)
		return err
	}
	if abortIfUserBlockedBeforeCashflowOrder(ctx, rpc, b, tgUpdate.UserChatId, localizer, userResp.User.Id, false, false,
		"handleThirdPartyChannel pre-check user status") {
		return nil
	}
	req := &cashFlow.CreateDepositOrderRequest{
		Amount:          amount,
		UserId:          userResp.User.Id,
		DepositConfigId: config.DepositConfigID,
		Timezone:        "",
		CompanyId:       companyId,
		CreatorId:       userResp.User.Id,
		PayAmount:       amount,
		Currency:        config.WalletType,
		BankName:        "",
		ExRate:          "",
		UserAccountId:   0,
		BackUrl:         "",
		RealName:        "",
		DeviceType:      "",
	}
	logx.WithContext(ctx).Infof("CreateDepositOrderRequest (%v)", req)
	order, err := rpc.GetCashflowClient().CreateDepositOrder(ctx, req)
	logx.WithContext(ctx).Infof("CreateDepositOrder resp (%v)", order)
	code, shouldAbort := evaluateCashflowCreateOrderResult(order, err)
	if shouldAbort {
		handleCashflowCreateOrderFailure(ctx, b, tgUpdate.UserChatId, localizer, code, err,
			"handleThirdPartyChannel CreateDepositOrder", false)
		return nil
	}
	if order.DepositOrder == nil || order.DepositOrder.Extra == nil {
		logx.WithContext(ctx).Errorf("CreateDepositOrder missing deposit order extra, userId: %d", tgUpdate.UserId)
		return nil
	}
	url := order.DepositOrder.Extra.PayRedirectUrl

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   redirectingText,
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: confirmText, WebApp: &models.WebAppInfo{URL: url}}},
			},
		},
	})
	return err
}

// ============================================================
// 回调路由
// ============================================================

// HandleTopupCallback 处理充值相关的回调数据
func HandleTopupCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string, topupAction string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache) error {

	clearWithdrawSessionForTopup(ctx, tgBotCache, tgUpdate.UserId)

	logx.WithContext(ctx).Infof("HandleTopupCallback action: %s, userId: %d, userLang: %s", topupAction, tgUpdate.UserId, userLang)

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
		logx.WithContext(ctx).Infof("TopupParse walletCurrency: %s, menuID: %d, userId: %d", walletCurrency, menuID, tgUpdate.UserId)
		return handleTopupWalletCallback(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, walletCurrency, menuID)

	case "type":
		// type:{channelType}:{walletCurrency}:{menuID}
		if len(parts) < 4 {
			return fmt.Errorf("invalid type callback: %s", topupAction)
		}
		channelType, _ := strconv.ParseInt(parts[1], 10, 32)
		walletCurrency := parts[2]
		menuID, _ := strconv.ParseInt(parts[3], 10, 64)
		logx.WithContext(ctx).Infof("TopupParse channelType: %d, walletCurrency: %s, menuID: %d, userId: %d", channelType, walletCurrency, menuID, tgUpdate.UserId)
		return handleTopupTypeCallback(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, int32(channelType), walletCurrency, menuID)

	case "channel":
		// channel:{configID}:{walletCurrency}:{menuID}
		if len(parts) < 4 {
			return fmt.Errorf("invalid channel callback: %s", topupAction)
		}
		configID, _ := strconv.ParseInt(parts[1], 10, 64)
		walletCurrency := parts[2]
		menuID, _ := strconv.ParseInt(parts[3], 10, 64)
		logx.WithContext(ctx).Infof("TopupParse configID: %d, walletCurrency: %s, menuID: %d, userId: %d", configID, walletCurrency, menuID, tgUpdate.UserId)
		return handleTopupChannelCallback(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, configID, walletCurrency, menuID, tgBotCache)

	case "amount":
		// amount:{amount}:{configID}:{walletCurrency}:{menuID}
		if len(parts) < 5 {
			return fmt.Errorf("invalid amount callback: %s", topupAction)
		}
		amount := parts[1]
		configID, _ := strconv.ParseInt(parts[2], 10, 64)
		walletCurrency := parts[3]
		menuID, _ := strconv.ParseInt(parts[4], 10, 64)
		logx.WithContext(ctx).Infof("TopupParse amount: %s, configID: %d, walletCurrency: %s, menuID: %d, userId: %d", amount, configID, walletCurrency, menuID, tgUpdate.UserId)
		return handleTopupAmountCallback(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, amount, configID, walletCurrency, menuID, tgBotCache)

	case "back":
		// 忽略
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
		if cfg.Status != model.RechargeConfigStatusNormal {
			continue
		}
		if cfg.WalletType != "" && !seen[cfg.WalletType] {
			seen[cfg.WalletType] = true
			result = append(result, cfg.WalletType)
		}
	}
	return result
}

// sendTopupI18nMsg 发送充值流程多语言提示。
func sendTopupI18nMsg(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	i18nBundle *i18n.Bundle, messageID string) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: messageID})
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
