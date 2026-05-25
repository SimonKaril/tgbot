package botmenu

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/protocol/sms"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/dao/cache"
	"git.168tzi.com/cash/tgbot/internal/dao/cacheSync"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"

	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// ============================================================
// Step 1: 提款入口
// ============================================================

// handleWithdrawMenu 提款菜单入口
func handleWithdrawMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, menu *model.TgBotMenu, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	clearTopupPendingForWithdraw(ctx, tgBotCache, tgUpdate.UserId)

	logx.WithContext(ctx).Infof("handleWithdrawMenu IN userId:%d, menuId:%d, menuName:%s, text:%s, chatId:%d",
		tgUpdate.UserId, menu.ID, menu.Name, tgUpdate.Text, tgUpdate.UserChatId)

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)

	// 获取用户信息
	reqGetUserByAccount := &users.AccountRequest{
		Account:   account,
		CompanyId: companyId,
	}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByAccount req: %+v, userId: %d", reqGetUserByAccount, tgUpdate.UserId)
	userResp, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, reqGetUserByAccount)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByAccount resp: %+v, err: %v, userId: %d", userResp, err, tgUpdate.UserId)
	if err != nil || userResp.BaseResp.Code != svcErr.Success || userResp.User.Id == 0 {
		logx.WithContext(ctx).Errorf("handleWithdrawMenu GetUserInfoByAccount err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	userId := userResp.User.Id

	// Step 2: 手机号校验（受 phoneConfigEnabled 开关控制）
	var phoneConfigEnabled int32
	if dBOperator != nil {
		menuContent, mcErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menu.ID)
		if mcErr == nil && menuContent != nil {
			phoneConfigEnabled = menuContent.PhoneConfigEnabled
		}
	}
	userResp, _ = rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	phoneStatus := userResp.User.PhoneStatus

	if phoneConfigEnabled == 1 {

		if phoneStatus != int32(users.PhoneStatus_Verify) {
			// 未绑定手机号，创建会话并进入手机号输入
			session := &cache.WithdrawSession{
				Step:      base.WithdrawStepPhone,
				MenuID:    menu.ID,
				CreatedAt: time.Now().Unix(),
			}
			tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

			phoneText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawBindPhone})
			_, err = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: tgUpdate.UserChatId,
				Text:   phoneText,
			})
			return err
		}
	}

	// 手机号已绑定（或开关关闭跳过），继续检测支付密码
	return handleWithdrawCheckPassword(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
		companyId, agentId, tgBotCache, userId, menu.ID, companyUrls, menuCacheSync)
}

// ============================================================
// Step 2-4: 手机号 + 支付密码校验
// ============================================================

// handleWithdrawCheckPassword 检测支付密码
func handleWithdrawCheckPassword(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, userId int64, withdrawMenuID int64,
	companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)
	userResp, _ := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	//pdw 是否为空判断设置密码 name是否为空判断实名
	// 检测支付密码是否已设置
	if userResp != nil && userResp.User != nil && userResp.User.PayPwd != "" {
		// 已设置支付密码，继续检测实名
		return handleWithdrawCheckRealName(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, tgBotCache, userId, withdrawMenuID, companyUrls, menuCacheSync)
	}

	// 未设置支付密码，进入设置流程
	session := &cache.WithdrawSession{
		Step:      base.WithdrawStepPassword1,
		MenuID:    withdrawMenuID,
		CreatedAt: time.Now().Unix(),
	}
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	pwdText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterPayPassword})
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   pwdText,
	})
	return nil
}

// ============================================================
// Step 5: 实名认证
// ============================================================

// handleWithdrawCheckRealName 检测实名认证
func handleWithdrawCheckRealName(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, userId int64, withdrawMenuID int64,
	companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)
	userResp, _ := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	// nickName birthday gender 都有值则为实名状态
	if userResp != nil && userResp.User != nil && userResp.User.NickName != "" && userResp.User.Birthday != "" && userResp.User.Gender != 0 {
		// 已实名认证，进入提款
		return handleWithdrawShowPage(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, tgBotCache, userId, withdrawMenuID)
	}

	menuID := withdrawMenuID
	if menuID == 0 {
		if sess, sErr := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId); sErr == nil && sess != nil {
			menuID = sess.MenuID
		}
	}

	realNameText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSetRealName})
	btnTextFallback := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSetRealNameButton})
	callbackData := mustEncrypt(
		fmt.Sprintf("%srealname_input", base.WithdrawCallbackPrefix),
		tgUpdate.UserChatId,
	)
	callbackKeyboard := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: btnTextFallback, CallbackData: callbackData}},
		},
	}

	var menuContent *model.TgBotMenuContent
	if menuID > 0 && (menuCacheSync != nil || dBOperator != nil) {
		if menuCacheSync != nil {
			if item, mErr := menuCacheSync.GetMenuItem(ctx, menuID); mErr == nil && item != nil && item.Content != nil {
				menuContent = item.Content
			}
		}
		if menuContent == nil && dBOperator != nil {
			if mc, dbErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menuID); dbErr == nil {
				menuContent = mc
			}
		}
	}

	var url string
	if menuContent != nil {
		for _, content := range menuContent.Content {
			if base.CorrectLangType(content.LangType) == userLang {
				url = strings.TrimSpace(content.Url)
				break
			}
		}
		if url == "" && len(menuContent.Content) > 0 {
			url = strings.TrimSpace(menuContent.Content[0].Url)
		}
		if url == "" {
			url = strings.TrimSpace(menuContent.Url)
		}
	}

	//btnLabel := btnTextFallback

	if url != "" {
		if menuID > 0 {
			_ = tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, &cache.WithdrawSession{
				MenuID:    menuID,
				CreatedAt: time.Now().Unix(),
			})
		}
		url = finalizeWebJumpURLForCompany(ctx, url, tgUpdate, companyId, agentId, companyUrls)
		clickBelow := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.ClickButtonBelow})
		webRealNameBtnLabel := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawRealNameWebButton})
		var inlineButton models.InlineKeyboardButton
		if strings.HasPrefix(url, "https://t.me/") {
			inlineButton = models.InlineKeyboardButton{Text: webRealNameBtnLabel, URL: url}
		} else {
			inlineButton = models.InlineKeyboardButton{Text: webRealNameBtnLabel, WebApp: &models.WebAppInfo{URL: url}}
		}
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   clickBelow,
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: [][]models.InlineKeyboardButton{{inlineButton}},
			},
		})
		return err
	}

	if menuID > 0 {
		_ = tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, &cache.WithdrawSession{
			MenuID:    menuID,
			CreatedAt: time.Now().Unix(),
		})
	}

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      tgUpdate.UserChatId,
		Text:        realNameText,
		ReplyMarkup: callbackKeyboard,
	})
	return err
}

// resolveWithdrawMenuID 解析提款流程关联的菜单 ID（内存 session → Redis → 调用方传入）。
func resolveWithdrawMenuID(ctx context.Context, tgBotCache cache.TgBotCache, tgUserID int64, session *cache.WithdrawSession, fallback int64) int64 {
	if session != nil && session.MenuID > 0 {
		return session.MenuID
	}
	if fallback > 0 {
		return fallback
	}
	if sess, err := tgBotCache.GetWithdrawSession(ctx, tgUserID); err == nil && sess != nil && sess.MenuID > 0 {
		return sess.MenuID
	}
	return 0
}

// ============================================================
// Step 6: 显示提款页面
// ============================================================

// handleWithdrawShowPage 显示提款说明，并进入「选币种 → 选地址 → 输入金额」流程
func handleWithdrawShowPage(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, userId int64, withdrawMenuID int64) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	session, _ := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId)
	menuID := resolveWithdrawMenuID(ctx, tgBotCache, tgUpdate.UserId, session, withdrawMenuID)

	defaultCurrency := ""
	reqGetUserInfoByUserId2 := &users.GetUserInfoByUserIdRequest{UserId: userId}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId req: %+v, userId: %d", reqGetUserInfoByUserId2, userId)
	userInfoResp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId2)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId resp: %+v, err: %v, userId: %d", userInfoResp, err, userId)
	if err == nil && userInfoResp.BaseResp.Code == svcErr.Success && userInfoResp.User != nil {
		defaultCurrency = userInfoResp.User.DefaultCurrency
	}

	balance := "0"
	financeWalletType := finance.WalletType_Cash
	if defaultCurrency != "" {
		financeWalletType = resolveFinanceWalletTypeByCurrency(ctx, rpc, userId, defaultCurrency)
		reqGetUserWalletBalances := &finance.GetUserWalletBalancesRequest{
			UserId:   userId,
			Currency: defaultCurrency,
			Type:     financeWalletType,
		}
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances req: %+v, userId: %d", reqGetUserWalletBalances, userId)
		walletResp, rpcErr := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, reqGetUserWalletBalances)
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances resp: %+v, err: %v, userId: %d", walletResp, rpcErr, userId)
		if rpcErr == nil && walletResp.BaseResp.Code == svcErr.Success && len(walletResp.WalletList) > 0 {
			balance = walletResp.WalletList[0].Amount
		}
	}

	withdrawText := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.WithdrawPromptDefault,
		TemplateData: map[string]interface{}{
			"Balance":  balance,
			"Currency": defaultCurrency,
		},
	})

	if menuID > 0 && dBOperator != nil {
		menuContent, contentErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menuID)
		if contentErr == nil && menuContent != nil && len(menuContent.Content) > 0 {
			for _, content := range menuContent.Content {
				langType := base.CorrectLangType(content.LangType)
				if langType == userLang && content.Text != "" {
					withdrawText = content.Text
					break
				}
			}
			botInfo, botErr := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
			if botErr == nil && botInfo != nil {
				withdrawText = processFunctionTemplate(ctx, withdrawText, tgUpdate, dBOperator, companyId, rpc, i18nBundle, userLang, botInfo)
			}
		}
	}

	selectable := config.WithdrawSelectableCurrencies()
	if len(selectable) == 0 {
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawNoSelectableCurrency}),
		})
		return err
	}

	withdrawSession := &cache.WithdrawSession{
		MenuID:    menuID,
		CreatedAt: time.Now().Unix(),
	}

	if _, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   withdrawText,
	}); err != nil {
		return err
	}

	withdrawSession.Step = base.WithdrawStepCurrency
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, withdrawSession)

	selectText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSelectWalletCurrency})
	inlineButtons := make([][]models.InlineKeyboardButton, 0, len(selectable))
	for _, cur := range selectable {
		inner := fmt.Sprintf("%scurrency:%s", base.WithdrawCallbackPrefix, cur)
		cb := mustEncrypt(inner, tgUpdate.UserChatId)
		inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
			{Text: cur, CallbackData: cb},
		})
	}
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      tgUpdate.UserChatId,
		Text:        selectText,
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
	})
	return err
}

// ============================================================
// HandleWithdrawTextInput 处理提款流程中的文本输入
// ============================================================

// HandleWithdrawTextInput 处理提款流程中的文本输入（由 bothandler 调用）
func HandleWithdrawTextInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	// 获取会话
	session, err := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId)
	if err != nil || session == nil {
		return fmt.Errorf("no withdraw session for userId: %d", tgUpdate.UserId)
	}

	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)

	// 获取用户ID
	reqGetUserInfoByAccount2 := &users.AccountRequest{
		Account:   account,
		CompanyId: companyId,
	}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByAccount req: %+v, userId: %d", reqGetUserInfoByAccount2, tgUpdate.UserId)
	userResp, rpcErr := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, reqGetUserInfoByAccount2)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByAccount resp: %+v, err: %v, userId: %d", userResp, rpcErr, tgUpdate.UserId)
	if rpcErr != nil || userResp.BaseResp.Code != svcErr.Success || userResp.User.Id == 0 {
		logx.WithContext(ctx).Errorf("HandleWithdrawTextInput GetUserInfoByAccount err: %v, userId: %d", rpcErr, tgUpdate.UserId)
		return rpcErr
	}
	userId := userResp.User.Id

	// 仅支付密码相关步骤删除用户输入（手机号、金额、地址等保留聊天记录）
	if withdrawStepIsPasswordInput(session.Step) {
		b.DeleteMessage(ctx, &bot.DeleteMessageParams{
			ChatID:    tgUpdate.UserChatId,
			MessageID: tgUpdate.MessageID,
		})
	}

	logx.WithContext(ctx).Infof("HandleWithdrawTextInput step: %s, userId: %d, input: %s", session.Step, tgUpdate.UserId, tgUpdate.Text)

	switch session.Step {
	case base.WithdrawStepPhone:
		return handleWithdrawPhoneInput(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, agentId, tgBotCache, userId, session, companyUrls, menuCacheSync)

	case base.WithdrawStepPhoneCode:
		return handleWithdrawPhoneCodeInput(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, agentId, tgBotCache, userId, session, companyUrls, menuCacheSync)

	case base.WithdrawStepPassword1:
		return handleWithdrawPassword1Input(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepPassword2:
		return handleWithdrawPassword2Input(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle, companyId, agentId, tgBotCache, userId, session, companyUrls, menuCacheSync)

	case base.WithdrawStepRealName:
		return handleWithdrawRealNameInput(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle, companyId, agentId, tgBotCache, userId, session)

	case base.WithdrawStepCurrency:
		localizer := i18n.NewLocalizer(i18nBundle, userLang)
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawUseButtonSelectCurrency}))
		return nil

	case base.WithdrawStepAmount:
		return handleWithdrawAmountInput(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepAddress:
		return handleWithdrawAddressInput(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepPasswordVerify:
		return handleWithdrawPasswordVerifyInput(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle, companyId, tgBotCache, userId, session)

	default:
		return fmt.Errorf("unknown withdraw step: %s", session.Step)
	}
}

// Step 2: 手机号输入
func handleWithdrawPhoneInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId, agentId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession,
	companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	phone, normOK := normalizeWithdrawPhoneInput(tgUpdate.Text)
	if !normOK || phone == "" {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneInvalidFormat}))
		return nil
	}

	regionLimits, err := loadWithdrawPhoneRegionLimits(ctx, rpc)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPhoneInput ListCountryPhoneCodeInfo err: %v, userId: %d", err, tgUpdate.UserId)
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError}))
		return nil
	}

	formatted, unsupported, invalid := validateWithdrawPhone(phone, regionLimits)
	switch {
	case invalid:
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneInvalidFormat}))
		return nil
	case unsupported:
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneRegionNotSupported}))
		return nil
	}

	smsCli := rpc.GetSmsRpcClient()
	if smsCli == nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPhoneInput sms rpc client nil, userId: %d", tgUpdate.UserId)
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSmsSendFail}))
		return nil
	}

	smsReq := &sms.SmsRequest{Mobile: formatted, Method: sms.SendMethod_SMS}
	logx.WithContext(ctx).Infof("RPC SendSmsCode req: %+v, userId: %d", smsReq, userId)
	smsResp, err := smsCli.SendSmsCode(ctx, smsReq)
	logx.WithContext(ctx).Infof("RPC SendSmsCode resp: %+v, err: %v, userId: %d", smsResp, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPhoneInput SendSmsCode err: %v, userId: %d", err, userId)
		return err
	}
	if smsResp == nil || smsResp.GetCode() != svcErr.Success {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: withdrawSmsSendFailMessageID(smsResp)}))
		return nil
	}

	session.Phone = formatted
	session.Step = base.WithdrawStepPhoneCode
	if err = tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session); err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPhoneInput SetWithdrawSession err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}

	withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
		localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterSmsCode}))
	return nil
}

// Step 2b: 短信验证码输入
func handleWithdrawPhoneCodeInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId, agentId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession,
	companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	if session.Phone == "" {
		session.Step = base.WithdrawStepPhone
		_ = tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawBindPhone}))
		return nil
	}

	code := strings.TrimSpace(tgUpdate.Text)
	if !isWithdrawSmsCodeValid(code) {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSmsCodeInvalid}))
		return nil
	}

	reqPutMemberPhone := &users.PutMemberPhoneRequest{
		UserId:       userId,
		Phone:        session.Phone,
		VerifyCode:   code,
		IsVerifyCode: true,
	}
	logx.WithContext(ctx).Infof("RPC PutMemberPhone req: %+v, userId: %d", reqPutMemberPhone, userId)
	phoneResp, err := rpc.GetUserRpcClient().PutMemberPhone(ctx, reqPutMemberPhone)
	logx.WithContext(ctx).Infof("RPC PutMemberPhone resp: %+v, err: %v, userId: %d", phoneResp, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPhoneCodeInput PutMemberPhone err: %v, userId: %d", err, userId)
		return err
	}
	if phoneResp == nil || phoneResp.GetCode() != svcErr.Success {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: withdrawPutMemberPhoneFailMessageID(phoneResp)}))
		return nil
	}

	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneSetSuccess})
	withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, successText)

	return handleWithdrawCheckPassword(ctx, b, tgUpdate, userLang, rpc, nil, i18nBundle,
		companyId, agentId, tgBotCache, userId, session.MenuID, companyUrls, menuCacheSync)
}

func isWithdrawSmsCodeValid(code string) bool {
	if len(code) < 4 || len(code) > 8 || !isNumericOnly(code) {
		return false
	}
	return true
}

func withdrawSmsSendFailMessageID(resp *sms.BaseResponse) string {
	if resp == nil {
		return base.WithdrawSmsSendFail
	}
	switch resp.GetCode() {
	case svcErr.SvcErrorTeleSmsSendCooldown, svcErr.SvcErrorSmsPeriodLimit:
		return base.WithdrawSmsSendCooldown
	case svcErr.SvcErrorSendSmsFail, svcErr.SvcErrorSmsNotOn:
		return base.WithdrawSmsSendFail
	default:
		return base.WithdrawFormatError
	}
}

func withdrawPutMemberPhoneFailMessageID(resp *users.BaseResponse) string {
	if resp == nil {
		return base.WithdrawFormatError
	}
	switch resp.GetCode() {
	case svcErr.SvcErrorInvalidCode, svcErr.SvcErrorInvalidCodeExpire, svcErr.SvcErrorCodeAlreadyVerified:
		return base.WithdrawSmsVerifyFail
	default:
		return base.WithdrawFormatError
	}
}

// Step 3: 第一次输入支付密码
func handleWithdrawPassword1Input(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	password := strings.TrimSpace(tgUpdate.Text)

	// 校验：6位数字
	if len(password) != 6 || !isNumericOnly(password) {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError}))
		return nil
	}

	// 保存第一次密码，进入第二次输入
	session.Password = password
	session.Step = base.WithdrawStepPassword2
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	// 显示"请再次输入支付密码！"
	text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawReenterPayPassword})
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   text,
	})
	return nil
}

// Step 4: 再次输入支付密码
func handleWithdrawPassword2Input(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId, agentId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession,
	companyUrls []string, menuCacheSync *cacheSync.MenuCacheSync) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	password := strings.TrimSpace(tgUpdate.Text)

	// 校验一致性
	if password != session.Password {
		sendPayPasswordWrongHint(ctx, b, tgUpdate.UserChatId, localizer)
		return nil
	}

	// 设置支付密码
	reqPutMemberPayPassword := &users.MemberPayPasswordRequest{
		UserId: userId,
		PayPwd: password,
	}
	logx.WithContext(ctx).Infof("RPC PutMemberPayPassword req: %+v, userId: %d", reqPutMemberPayPassword, userId)
	pwdResp, err := rpc.GetUserRpcClient().PutMemberPayPassword(ctx, reqPutMemberPayPassword)
	logx.WithContext(ctx).Infof("RPC PutMemberPayPassword resp: %+v, err: %v, userId: %d", pwdResp, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPassword2Input PutMemberPayPassword err: %v, userId: %d", err, userId)
		return err
	}

	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPayPasswordSuccess})
	withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, successText)

	// 进入实名认证检测
	return handleWithdrawCheckRealName(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
		companyId, agentId, tgBotCache, userId, session.MenuID, companyUrls, menuCacheSync)
}

// Step 5: 实名认证输入
func handleWithdrawRealNameInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId, agentId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	realName := strings.TrimSpace(tgUpdate.Text)
	if realName == "" {
		return nil
	}

	// 调用 RPC 保存真实姓名（NickName 字段）
	reqPutMemberBasicInfo := &users.PutMemberBasicInfoRequest{
		UserId:   userId,
		NickName: realName,
	}
	logx.WithContext(ctx).Infof("RPC PutMemberBasicInfo req: %+v, userId: %d", reqPutMemberBasicInfo, userId)
	basicInfoResp, err := rpc.GetUserRpcClient().PutMemberBasicInfo(ctx, reqPutMemberBasicInfo)
	logx.WithContext(ctx).Infof("RPC PutMemberBasicInfo resp: %+v, err: %v, userId: %d", basicInfoResp, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawRealNameInput PutMemberBasicInfo err: %v, userId: %d", err, userId)
		return err
	}

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneSetSuccess})
	withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, successText)

	// 进入提款页面
	withdrawMenuID := resolveWithdrawMenuID(ctx, tgBotCache, tgUpdate.UserId, session, 0)
	return handleWithdrawShowPage(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
		companyId, agentId, tgBotCache, userId, withdrawMenuID)
}

// Step 7: 金额输入（地址与币种已选定）
func handleWithdrawAmountInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	text := strings.TrimSpace(tgUpdate.Text)

	amount, err := parseWithdrawAmountNumeric(text)
	if err != nil {
		errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError})
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, errText)
		return nil
	}

	amountFloat, parseFloatErr := strconv.ParseFloat(amount, 64)
	if parseFloatErr != nil || amountFloat <= 0 {
		errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawInvalidAmount})
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, errText)
		return nil
	}

	withdrawCurrency := strings.TrimSpace(session.WithdrawCurrency)
	if withdrawCurrency == "" {
		reqGetUserInfoByUserId3 := &users.GetUserInfoByUserIdRequest{UserId: userId}
		userInfoResp, rpcErr := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId3)
		if rpcErr == nil && userInfoResp.BaseResp.Code == svcErr.Success && userInfoResp.User != nil {
			withdrawCurrency = strings.TrimSpace(userInfoResp.User.DefaultCurrency)
		}
	}

	if withdrawCurrency != "" {
		wt := finance.WalletType_Cash
		if session.FinanceWalletType != 0 {
			wt = finance.WalletType(session.FinanceWalletType)
		} else {
			wt = resolveFinanceWalletTypeByCurrency(ctx, rpc, userId, withdrawCurrency)
			session.FinanceWalletType = int32(wt)
			tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)
		}
		reqGetUserWalletBalances2 := &finance.GetUserWalletBalancesRequest{
			UserId:   userId,
			Currency: withdrawCurrency,
			Type:     wt,
		}
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances req: %+v, userId: %d", reqGetUserWalletBalances2, userId)
		walletResp, wErr := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, reqGetUserWalletBalances2)
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances resp: %+v, err: %v, userId: %d", walletResp, wErr, userId)
		if wErr == nil && walletResp.BaseResp.Code == svcErr.Success && len(walletResp.WalletList) > 0 {
			balanceFloat, _ := strconv.ParseFloat(walletResp.WalletList[0].Amount, 64)
			if amountFloat > balanceFloat {
				errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawInsufficientBalance})
				withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, errText)
				return nil
			}
		}
	}

	if withdrawCurrency != "" {
		reqGetGlobalWithdrawSetting := &cashFlow.GetGlobalWithdrawSettingRequest{UserId: userId}
		logx.WithContext(ctx).Infof("RPC GetGlobalWithdrawSetting req: %+v, userId: %d", reqGetGlobalWithdrawSetting, userId)
		gwsResp, gwsErr := rpc.GetCashflowClient().GetGlobalWithdrawSetting(ctx, reqGetGlobalWithdrawSetting)
		logx.WithContext(ctx).Infof("RPC GetGlobalWithdrawSetting resp: %+v, err: %v, userId: %d", gwsResp, gwsErr, userId)
		if gwsErr == nil && gwsResp.BaseResp.Code == 0 && gwsResp.Setting != nil && gwsResp.Setting.Extra != nil {
			for _, cs := range gwsResp.Setting.Extra.CurrencyWithdrawSettingList {
				logx.WithContext(ctx).Infof("strings.EqualFold Currency(%v) withdrawCurrency(%v)", cs.Currency, withdrawCurrency)
				if strings.EqualFold(cs.Currency, withdrawCurrency) {
					if cs.HighestAmount > 0 && amountFloat > float64(cs.HighestAmount) {
						errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawAmountExceedLimit})
						withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, errText)
						return nil
					}
					if cs.LowestAmount > 0 && amountFloat < float64(cs.LowestAmount) {
						errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawInvalidAmount})
						withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId, errText)
						return nil
					}
					break
				}
			}
		}
	}

	session.Amount = amount
	session.Step = base.WithdrawStepPasswordVerify
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	pwdText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterPayPassword})
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   pwdText,
	})
	return nil
}

// withdrawCryptoAccountAliasFromBot 新建收款账户别名：当前处理请求的机器人展示名（FirstName），否则 Username，失败或皆空则 "wallet"。
func withdrawCryptoAccountAliasFromBot(ctx context.Context, b *bot.Bot) string {
	me, err := b.GetMe(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("withdrawCryptoAccountAliasFromBot GetMe err: %v", err)
		return "wallet"
	}
	if me == nil {
		return "wallet"
	}
	if s := strings.TrimSpace(me.FirstName); s != "" {
		return s
	}
	if s := strings.TrimSpace(me.Username); s != "" {
		return s
	}
	return "wallet"
}

// Step 8: 地址输入（文本）— 仅当该币种无已保存地址时允许；新地址通过 CreateUserAccount 保存到 C 端
func handleWithdrawAddressInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	address := withdrawSanitizeCryptoAddressInput(tgUpdate.Text)
	if address == "" {
		return nil
	}

	withdrawCurrency := strings.TrimSpace(session.WithdrawCurrency)
	if withdrawCurrency == "" {
		reqUser := &users.GetUserInfoByUserIdRequest{UserId: userId}
		userInfoResp, rpcErr := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqUser)
		if rpcErr == nil && userInfoResp.BaseResp.Code == svcErr.Success && userInfoResp.User != nil {
			withdrawCurrency = strings.TrimSpace(userInfoResp.User.DefaultCurrency)
		}
	}
	if withdrawCurrency == "" {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError}))
		return nil
	}

	saved := listWithdrawCryptoUserAccountsForCurrency(ctx, rpc, userId, companyId, withdrawCurrency)
	if len(saved) > 0 {
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawAddressTextDisabled}))
		return nil
	}

	alias := normalizeWithdrawCryptoAccountAlias(withdrawCryptoAccountAliasFromBot(ctx, b))
	accID, err := saveWithdrawCryptoUserAccount(ctx, rpc, userId, companyId, withdrawCurrency, address, alias)
	logx.WithContext(ctx).Infof("saveWithdrawCryptoUserAccount get id(%v)", accID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawAddressInput saveWithdrawCryptoUserAccount err: %v, userId: %d", err, userId)
		withdrawSendPhoneHint(ctx, b, tgUpdate.UserChatId,
			localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError}))
		return nil
	}

	session.Address = address
	session.AddressName = alias
	session.UserAccountId = accID
	session.Step = base.WithdrawStepAmount
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	return sendWithdrawAmountPrompt(ctx, b, tgUpdate, userLang, rpc, i18nBundle, userId, session, tgBotCache)
}

// Step 9: 密码验证
func handleWithdrawPasswordVerifyInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	password := strings.TrimSpace(tgUpdate.Text)

	logx.WithContext(ctx).Infof("RPC VerifyPayPassword userId: %d", userId)
	ok, err := verifyMemberPayPassword(ctx, rpc, userId, password)
	logx.WithContext(ctx).Infof("RPC VerifyPayPassword ok: %v, err: %v, userId: %d", ok, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPasswordVerifyInput VerifyPayPassword err: %v, userId: %d", err, tgUpdate.UserId)
		return err
	}
	if !ok {
		sendPayPasswordWrongHint(ctx, b, tgUpdate.UserChatId, localizer)
		return nil
	}

	// Step 10: 提交提款
	return handleWithdrawSubmit(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
		companyId, tgBotCache, userId, session)
}

// ============================================================
// Step 10: 提交提款
// ============================================================

func handleWithdrawSubmit(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	defaultCurrency := ""
	reqGetUserInfoByUserId4 := &users.GetUserInfoByUserIdRequest{UserId: userId}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId req: %+v, userId: %d", reqGetUserInfoByUserId4, userId)
	userInfoResp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId4)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId resp: %+v, err: %v, userId: %d", userInfoResp, err, userId)
	if err != nil || userInfoResp == nil || userInfoResp.BaseResp.Code != svcErr.Success || userInfoResp.User == nil {
		blockCode := int32(0)
		if userInfoResp != nil && userInfoResp.BaseResp != nil {
			blockCode = userInfoResp.BaseResp.Code
		}
		handleCashflowCreateOrderFailure(ctx, b, tgUpdate.UserChatId, localizer, blockCode, err,
			"handleWithdrawSubmit GetUserInfoByUserId", true)
		return nil
	}
	if blockCode, blocked := cashflowUserStatusBlockCode(userInfoResp.User.Status, true); blocked {
		handleCashflowCreateOrderFailure(ctx, b, tgUpdate.UserChatId, localizer, blockCode, nil,
			"handleWithdrawSubmit pre-check user status", true)
		return nil
	}
	defaultCurrency = strings.TrimSpace(userInfoResp.User.DefaultCurrency)

	orderCurrency := strings.TrimSpace(session.WithdrawCurrency)
	if orderCurrency == "" {
		orderCurrency = defaultCurrency
	}

	submitWalletType := finance.WalletType_Cash
	if orderCurrency != "" {
		if session.FinanceWalletType != 0 {
			submitWalletType = finance.WalletType(session.FinanceWalletType)
		} else {
			submitWalletType = resolveFinanceWalletTypeByCurrency(ctx, rpc, userId, orderCurrency)
		}
	}
	//查询提款配置
	resp, _ := rpc.GetCashflowClient().GetGlobalWithdrawSetting(ctx, &cashFlow.GetGlobalWithdrawSettingRequest{UserId: companyId})
	//查询公司时区
	companyResp, _ := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, &users.GetUserInfoByUserIdRequest{UserId: companyId})
	logx.WithContext(ctx).Infof("GetGlobalWithdrawSetting resp(%v)", resp)
	logx.WithContext(ctx).Infof("GetUserInfoByUserId resp(%v)", companyResp)

	// 调用 cashflow CreateWithdrawOrder 提交提款
	reqCreateWithdrawOrder := &cashFlow.CreateWithdrawOrderRequest{
		Amount:                  session.Amount,
		UserId:                  userId,
		WalletType:              cashFlow.WalletType(submitWalletType),
		Currency:                orderCurrency,
		CompanyId:               companyId,
		UserAccountId:           session.UserAccountId,
		GlobalWithdrawSettingId: resp.Setting.Id,
		Timezone:                companyResp.CompanyExtra.Timezone,
		CreatorId:               userId,
		PayAmount:               session.Amount,
	}
	logx.WithContext(ctx).Infof("RPC CreateWithdrawOrder req: %+v, userId: %d", reqCreateWithdrawOrder, userId)
	withdrawResp, err := rpc.GetCashflowClient().CreateWithdrawOrder(ctx, reqCreateWithdrawOrder)
	logx.WithContext(ctx).Infof("RPC CreateWithdrawOrder resp: %+v, err: %v, userId: %d", withdrawResp, err, userId)
	code, shouldAbort := evaluateCashflowCreateOrderResult(withdrawResp, err)
	if shouldAbort {
		handleCashflowCreateOrderFailure(ctx, b, tgUpdate.UserChatId, localizer, code, err,
			"handleWithdrawSubmit CreateWithdrawOrder", true)
		return nil
	}

	withdrawMenuID := resolveWithdrawMenuID(ctx, tgBotCache, tgUpdate.UserId, session, 0)

	// 清除会话
	tgBotCache.DeleteWithdrawSession(ctx, tgUpdate.UserId)

	// 读取完成信息（ExtraContent）：与信息菜单同一套解析（多语言 + 模板 + makeStartLinkCopyable）
	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSubmitResult})
	var msgEntities []models.MessageEntity
	fromMenuExtra := false
	if withdrawMenuID > 0 && dBOperator != nil {
		menuContent, contentErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, withdrawMenuID)
		logx.WithContext(ctx).Infof("FindByMenuID menuContent(%v)", menuContent)
		if contentErr == nil && menuContent != nil && len(menuContent.ExtraContent) > 0 {
			botInfo, _ := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
			if t, ents := formatMenuContentDetailForSend(ctx, menuContent.ExtraContent, userLang, companyId, tgUpdate, dBOperator, rpc, i18nBundle, botInfo); t != "" {
				successText = t
				msgEntities = ents
				fromMenuExtra = true
			}
		}
	}
	if !fromMenuExtra {
		successText, msgEntities = makeStartLinkCopyable(successText)
	}
	sendParams := &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   successText,
	}
	if len(msgEntities) > 0 {
		sendParams.Entities = msgEntities
	}
	_, err = b.SendMessage(ctx, sendParams)
	return nil
}

// ============================================================
// HandleWithdrawCallback 处理提款回调
// ============================================================

func HandleWithdrawCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string, topupAction string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache) error {

	clearTopupPendingForWithdraw(ctx, tgBotCache, tgUpdate.UserId)

	logx.WithContext(ctx).Infof("HandleWithdrawCallback action: %s, userId: %d, userLang: %s", topupAction, tgUpdate.UserId, userLang)

	parts := strings.SplitN(topupAction, ":", -1)
	if len(parts) == 0 {
		return fmt.Errorf("empty withdraw action")
	}

	action := parts[0]

	switch action {
	case "realname_input":
		// 进入实名输入流程（保留菜单 ID，供提交成功后 ExtraContent 使用）
		menuID := int64(0)
		if prev, pErr := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId); pErr == nil && prev != nil {
			menuID = prev.MenuID
		}
		session := &cache.WithdrawSession{
			Step:      base.WithdrawStepRealName,
			MenuID:    menuID,
			CreatedAt: time.Now().Unix(),
		}
		tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

		// 删除提示消息
		if tgUpdate.MessageID != 0 {
			b.DeleteMessage(ctx, &bot.DeleteMessageParams{
				ChatID:    tgUpdate.UserChatId,
				MessageID: tgUpdate.MessageID,
			})
		}

		localizer := i18n.NewLocalizer(i18nBundle, userLang)
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterRealName}),
		})
		return err

	case "address_select":
		userAccountID, addr, alias, ok := parseWithdrawAddressSelectCallback(parts)
		if !ok {
			return nil
		}
		session, err := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId)
		if err != nil || session == nil {
			return nil
		}
		userId, uErr := withdrawResolveUserID(ctx, rpc, companyId, tgUpdate.UserId)
		if uErr != nil || userId == 0 {
			logx.WithContext(ctx).Errorf("HandleWithdrawCallback address_select withdrawResolveUserID err: %v", uErr)
			return nil
		}
		if strings.TrimSpace(addr) == "" && userAccountID > 0 {
			addr, alias = lookupWithdrawCryptoAccountByID(ctx, rpc, userId, companyId, session.WithdrawCurrency, userAccountID)
		}
		if strings.TrimSpace(addr) == "" {
			logx.WithContext(ctx).Errorf("HandleWithdrawCallback address_select empty addr, accountId: %d, userId: %d", userAccountID, userId)
			return nil
		}
		session.UserAccountId = userAccountID
		session.Address = addr
		session.AddressName = alias
		session.Step = base.WithdrawStepAmount
		tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

		return sendWithdrawAmountPrompt(ctx, b, tgUpdate, userLang, rpc, i18nBundle, userId, session, tgBotCache)

	case "currency":
		if len(parts) < 2 {
			return nil
		}
		picked := strings.TrimSpace(strings.ToUpper(parts[1]))
		if picked == "" {
			return nil
		}
		userId, uErr := withdrawResolveUserID(ctx, rpc, companyId, tgUpdate.UserId)
		if uErr != nil || userId == 0 {
			logx.WithContext(ctx).Errorf("HandleWithdrawCallback currency withdrawResolveUserID err: %v", uErr)
			return nil
		}
		if !withdrawCurrencyInList(picked, config.WithdrawSelectableCurrencies()) {
			logx.WithContext(ctx).Infof("HandleWithdrawCallback currency invalid: %s", picked)
			return nil
		}
		session, err := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId)
		if err != nil || session == nil {
			return nil
		}
		wt := resolveFinanceWalletTypeByCurrency(ctx, rpc, userId, picked)
		session.WithdrawCurrency = picked
		session.FinanceWalletType = int32(wt)
		session.Step = base.WithdrawStepAddress
		tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

		return sendWithdrawAddressStep(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, userId, session, tgBotCache)

	default:
		return fmt.Errorf("unknown withdraw action: %s", action)
	}
}

func withdrawResolveUserID(ctx context.Context, rpc *rpcclient.RpcClient, companyId, tgUserId int64) (int64, error) {
	account := "tg" + strconv.FormatInt(tgUserId, 10)
	resp, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil || resp == nil || resp.BaseResp.Code != svcErr.Success || resp.User == nil || resp.User.Id == 0 {
		return 0, fmt.Errorf("no user")
	}
	return resp.User.Id, nil
}

func withdrawCurrencyInList(picked string, list []string) bool {
	p := strings.TrimSpace(strings.ToUpper(picked))
	for _, c := range list {
		if strings.EqualFold(strings.TrimSpace(c), p) {
			return true
		}
	}
	return false
}

// sendWithdrawAddressStep 在已选定 WithdrawCurrency 后，发送地址选择或手输提示。
func sendWithdrawAddressStep(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId, userId int64, session *cache.WithdrawSession, tgBotCache cache.TgBotCache) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	cur := strings.TrimSpace(session.WithdrawCurrency)
	if cur == "" {
		return nil
	}

	session.Step = base.WithdrawStepAddress
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	cryptoAccounts := listWithdrawCryptoUserAccountsForCurrency(ctx, rpc, userId, companyId, cur)
	logx.WithContext(ctx).Infof("withdraw saved crypto accounts count=%d, userId: %d, currency: %s", len(cryptoAccounts), userId, cur)
	if len(cryptoAccounts) > 0 {
		inlineButtons := make([][]models.InlineKeyboardButton, 0, len(cryptoAccounts))
		for _, account := range cryptoAccounts {
			addr := withdrawUserAccountCoinsURL(account)
			if addr == "" {
				continue
			}
			btnText := withdrawCryptoAccountButtonLabel(account.Alias, addr)
			inner := fmt.Sprintf("%saddress_select:%d", base.WithdrawCallbackPrefix, account.GetId())
			callbackData := mustEncrypt(inner, tgUpdate.UserChatId)
			inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
				{Text: btnText, CallbackData: callbackData},
			})
		}
		if len(inlineButtons) > 0 {
			pickText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSelectCryptoAddress})
			_, err := b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:      tgUpdate.UserChatId,
				Text:        pickText,
				ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
			})
			if err != nil {
				logx.WithContext(ctx).Errorf("sendWithdrawAddressStep SendMessage with buttons err: %v, userId: %d", err, tgUpdate.UserId)
			}
			return err
		}
	}

	enterText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterCryptoAddress})
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   enterText,
	})
	return err
}

// sendWithdrawAmountPrompt 在地址选定后，提示输入提现金额（固定 i18n，不使用菜单 content）。
func sendWithdrawAmountPrompt(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, userId int64, session *cache.WithdrawSession, tgBotCache cache.TgBotCache) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	cur := strings.TrimSpace(session.WithdrawCurrency)
	if cur == "" {
		req := &users.GetUserInfoByUserIdRequest{UserId: userId}
		resp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, req)
		if err == nil && resp != nil && resp.BaseResp.Code == svcErr.Success && resp.User != nil {
			cur = strings.TrimSpace(resp.User.DefaultCurrency)
		}
	}
	if cur == "" {
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError}),
		})
		return err
	}

	wt := finance.WalletType_Cash
	if session.FinanceWalletType != 0 {
		wt = finance.WalletType(session.FinanceWalletType)
	} else {
		wt = resolveFinanceWalletTypeByCurrency(ctx, rpc, userId, cur)
		session.FinanceWalletType = int32(wt)
	}

	balance := "0"
	reqBal := &finance.GetUserWalletBalancesRequest{UserId: userId, Currency: cur, Type: wt}
	walletResp, rpcErr := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, reqBal)
	if rpcErr == nil && walletResp != nil && walletResp.BaseResp.Code == svcErr.Success && len(walletResp.WalletList) > 0 {
		balance = walletResp.WalletList[0].Amount
	}

	prompt, promptEntities := makeStartLinkCopyable(localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.WithdrawPromptDefault,
		TemplateData: map[string]interface{}{
			"Balance":  balance,
			"Currency": cur,
		},
	}))

	session.Step = base.WithdrawStepAmount
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	sendParams := &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   prompt,
	}
	if len(promptEntities) > 0 {
		sendParams.Entities = promptEntities
	}
	_, err := b.SendMessage(ctx, sendParams)
	return err
}

// ============================================================
// 工具函数
// ============================================================

// parseWithdrawAmountNumeric 提款金额步仅允许数字及至多一个小数点。
func parseWithdrawAmountNumeric(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("empty")
	}
	dots := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
		case r == '.':
			dots++
			if dots > 1 {
				return "", fmt.Errorf("multiple dots")
			}
		default:
			return "", fmt.Errorf("invalid character")
		}
	}
	if s == "." {
		return "", fmt.Errorf("invalid")
	}
	return s, nil
}

// withdrawStepIsPasswordInput 是否为支付密码输入步骤（仅此步骤删除用户消息）。
func withdrawStepIsPasswordInput(step string) bool {
	switch step {
	case base.WithdrawStepPassword1, base.WithdrawStepPassword2, base.WithdrawStepPasswordVerify:
		return true
	default:
		return false
	}
}

// isNumericOnly 判断字符串是否为纯数字
func isNumericOnly(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// sendPayPasswordWrongHint 支付密码校验失败时向用户发送多语言提示（文本消息，非 callback 弹窗）。
func sendPayPasswordWrongHint(ctx context.Context, b *bot.Bot, chatID int64, localizer *i18n.Localizer) {
	text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.PayPasswordWrong})
	withdrawSendPhoneHint(ctx, b, chatID, text)
}

// verifyMemberPayPassword 校验会员支付密码；RPC 成功且业务码为 Success 时返回 true。
func verifyMemberPayPassword(ctx context.Context, rpc *rpcclient.RpcClient, userId int64, password string) (bool, error) {
	resp, err := rpc.GetUserRpcClient().VerifyPayPassword(ctx, &users.VerifyPayPasswordRequest{
		UserId:   userId,
		Password: password,
	})
	if err != nil {
		return false, err
	}
	if resp == nil || resp.BaseResp == nil {
		return false, nil
	}
	return resp.BaseResp.Code == svcErr.Success, nil
}
