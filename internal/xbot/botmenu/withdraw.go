package botmenu

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/protocol/finance"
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
// Step 1: 提款入口
// ============================================================

// handleWithdrawMenu 提款菜单入口
func handleWithdrawMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, menu *model.TgBotMenu, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache) error {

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
	phoneConfigEnabled := false
	if dBOperator != nil {
		menuContent, mcErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menu.ID)
		if mcErr == nil && menuContent != nil {
			phoneConfigEnabled = menuContent.PhoneConfigEnabled == 1
		}
	}

	if phoneConfigEnabled {
		reqCheckUserBindPhone := &users.AccountVerifyRequest{
			Account:   account,
			CompanyId: companyId,
		}
		logx.WithContext(ctx).Infof("RPC CheckUserBindPhone req: %+v, userId: %d", reqCheckUserBindPhone, tgUpdate.UserId)
		phoneResp, err := rpc.GetUserRpcClient().CheckUserBindPhone(ctx, reqCheckUserBindPhone)
		logx.WithContext(ctx).Infof("RPC CheckUserBindPhone resp: %+v, err: %v, userId: %d", phoneResp, err, tgUpdate.UserId)
		if err != nil {
			logx.WithContext(ctx).Errorf("handleWithdrawMenu CheckUserBindPhone err: %v, userId: %d", err, tgUpdate.UserId)
			return err
		}

		if phoneResp.Code != svcErr.Success {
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
		companyId, agentId, tgBotCache, userId)
}

// ============================================================
// Step 2-4: 手机号 + 支付密码校验
// ============================================================

// handleWithdrawCheckPassword 检测支付密码
func handleWithdrawCheckPassword(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, userId int64) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 检测支付密码是否已设置
	reqVerifyPayPassword := &users.VerifyPayPasswordRequest{
		UserId:   userId,
		Password: "check_placeholder",
	}
	logx.WithContext(ctx).Infof("RPC VerifyPayPassword req: %+v, userId: %d", reqVerifyPayPassword, userId)
	pwdResp, err := rpc.GetUserRpcClient().VerifyPayPassword(ctx, reqVerifyPayPassword)
	logx.WithContext(ctx).Infof("RPC VerifyPayPassword resp: %+v, err: %v, userId: %d", pwdResp, err, userId)
	if err == nil && pwdResp.BaseResp.Code == svcErr.Success {
		// 已设置支付密码，继续检测实名
		return handleWithdrawCheckRealName(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, tgBotCache, userId)
	}

	// 未设置支付密码，进入设置流程
	session := &cache.WithdrawSession{
		Step:      base.WithdrawStepPassword1,
		CreatedAt: time.Now().Unix(),
	}
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	pwdText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterPayPassword})
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   pwdText,
	})
	return err
}

// ============================================================
// Step 5: 实名认证
// ============================================================

// handleWithdrawCheckRealName 检测实名认证
func handleWithdrawCheckRealName(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, userId int64) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)

	// 查询用户实名信息（通过 phone 字段判断）
	reqGetUserInfoByUserId := &users.GetUserInfoByUserIdRequest{
		UserId: userId,
	}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId req: %+v, userId: %d", reqGetUserInfoByUserId, userId)
	userInfoResp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId resp: %+v, err: %v, userId: %d", userInfoResp, err, userId)
	if err != nil || userInfoResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("handleWithdrawCheckRealName GetUserInfoByUserId err: %v, userId: %d", err, userId)
		return err
	}

	// 已实名认证（以 Phone 非空作为已认证判断），进入提款
	if userInfoResp.User.Phone != "" {
		return handleWithdrawShowPage(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
			companyId, agentId, tgBotCache, userId)
	}

	// 未实名，显示提示+按钮
	realNameText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSetRealName})
	btnText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSetRealNameButton})

	callbackData := mustEncrypt(
		fmt.Sprintf("%srealname_input", base.WithdrawCallbackPrefix),
		tgUpdate.UserChatId,
	)

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   realNameText,
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: btnText, CallbackData: callbackData}},
			},
		},
	})
	return err
}

// ============================================================
// Step 6: 显示提款页面
// ============================================================

// handleWithdrawShowPage 显示提款页面（余额+钱包提示）
func handleWithdrawShowPage(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache, userId int64) error {

	// 获取会话中的菜单ID
	session, _ := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId)
	var menuID int64
	if session != nil {
		menuID = session.MenuID
	}

	// 查询用户余额
	defaultCurrency := ""
	reqGetUserInfoByUserId2 := &users.GetUserInfoByUserIdRequest{
		UserId: userId,
	}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId req: %+v, userId: %d", reqGetUserInfoByUserId2, userId)
	userInfoResp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId2)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId resp: %+v, err: %v, userId: %d", userInfoResp, err, userId)
	if err == nil && userInfoResp.BaseResp.Code == svcErr.Success {
		defaultCurrency = userInfoResp.User.DefaultCurrency
	}

	balance := "0"
	if defaultCurrency != "" {
		reqGetUserWalletBalances := &finance.GetUserWalletBalancesRequest{
			UserId:   userId,
			Currency: defaultCurrency,
			Type:     1, // 现金钱包
		}
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances req: %+v, userId: %d", reqGetUserWalletBalances, userId)
		walletResp, rpcErr := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, reqGetUserWalletBalances)
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances resp: %+v, err: %v, userId: %d", walletResp, rpcErr, userId)
		if rpcErr == nil && walletResp.BaseResp.Code == svcErr.Success && len(walletResp.WalletList) > 0 {
			balance = walletResp.WalletList[0].Amount
		}
	}

	// 获取菜单内容（提现信息）
	withdrawText := fmt.Sprintf("账户余额：%s %s\n请输入您需要提现的金额和地址\n例如：提现 200 %s",
		balance, defaultCurrency, defaultCurrency)

	if menuID > 0 && dBOperator != nil {
		menuContent, contentErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menuID)
		if contentErr == nil && menuContent != nil && len(menuContent.Content) > 0 {
			// 按语言匹配提现信息文案
			for _, content := range menuContent.Content {
				langType := base.CorrectLangType(content.LangType)
				if langType == userLang && content.Text != "" {
					withdrawText = content.Text
					break
				}
			}
			// 处理模板 {{function_key}}
			botInfo, botErr := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
			if botErr == nil && botInfo != nil {
				withdrawText = processFunctionTemplate(ctx, withdrawText, tgUpdate, dBOperator, companyId, rpc, i18nBundle, userLang, botInfo)
			}
		}
	}

	// 创建会话，进入金额输入
	withdrawSession := &cache.WithdrawSession{
		Step:      base.WithdrawStepAmount,
		MenuID:    menuID,
		CreatedAt: time.Now().Unix(),
	}
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, withdrawSession)

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   withdrawText,
	})
	return err
}

// ============================================================
// HandleWithdrawTextInput 处理提款流程中的文本输入
// ============================================================

// HandleWithdrawTextInput 处理提款流程中的文本输入（由 bothandler 调用）
func HandleWithdrawTextInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache) error {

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

	// 删除用户输入的敏感消息
	b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    tgUpdate.UserChatId,
		MessageID: tgUpdate.MessageID,
	})

	logx.WithContext(ctx).Infof("HandleWithdrawTextInput step: %s, userId: %d, input: %s", session.Step, tgUpdate.UserId, tgUpdate.Text)

	switch session.Step {
	case base.WithdrawStepPhone:
		return handleWithdrawPhoneInput(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepPassword1:
		return handleWithdrawPassword1Input(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepPassword2:
		return handleWithdrawPassword2Input(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepRealName:
		return handleWithdrawRealNameInput(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepAmount:
		return handleWithdrawAmountInput(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepAddress:
		return handleWithdrawAddressInput(ctx, b, tgUpdate, userLang, rpc, i18nBundle, companyId, tgBotCache, userId, session)

	case base.WithdrawStepPasswordVerify:
		return handleWithdrawPasswordVerifyInput(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle, companyId, tgBotCache, userId, session)

	default:
		return fmt.Errorf("unknown withdraw step: %s", session.Step)
	}
}

// Step 2: 手机号输入
func handleWithdrawPhoneInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	phone := strings.TrimSpace(tgUpdate.Text)

	// 校验：纯数字
	if phone == "" || !isNumericOnly(phone) {
		text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError})
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: "",
			Text:            text,
			ShowAlert:       true,
		})
		return nil
	}

	// 绑定手机号（不验证验证码）
	reqPutMemberPhone := &users.PutMemberPhoneRequest{
		UserId:       userId,
		Phone:        phone,
		IsVerifyCode: false,
	}
	logx.WithContext(ctx).Infof("RPC PutMemberPhone req: %+v, userId: %d", reqPutMemberPhone, userId)
	phoneResp, err := rpc.GetUserRpcClient().PutMemberPhone(ctx, reqPutMemberPhone)
	logx.WithContext(ctx).Infof("RPC PutMemberPhone resp: %+v, err: %v, userId: %d", phoneResp, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawPhoneInput PutMemberPhone err: %v, userId: %d", err, userId)
		return err
	}

	// 弹窗"设置成功！"
	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneSetSuccess})
	b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		ShowAlert: true,
		Text:      successText,
	})

	// 进入支付密码设置
	return handleWithdrawCheckPassword(ctx, b, tgUpdate, userLang, rpc, nil, i18nBundle,
		companyId, 0, tgBotCache, userId)
}

// Step 3: 第一次输入支付密码
func handleWithdrawPassword1Input(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	password := strings.TrimSpace(tgUpdate.Text)

	// 校验：6位数字
	if len(password) != 6 || !isNumericOnly(password) {
		text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError})
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			ShowAlert: true,
			Text:      text,
		})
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
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	password := strings.TrimSpace(tgUpdate.Text)

	// 校验一致性
	if password != session.Password {
		text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawWrongPassword})
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			ShowAlert: true,
			Text:      text,
		})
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

	// 弹窗"支付密码设置成功！"
	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPayPasswordSuccess})
	b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		ShowAlert: true,
		Text:      successText,
	})

	// 进入实名认证检测
	return handleWithdrawCheckRealName(ctx, b, tgUpdate, userLang, rpc, nil, i18nBundle,
		companyId, 0, tgBotCache, userId)
}

// Step 5: 实名认证输入
func handleWithdrawRealNameInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId int64,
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

	// 弹窗提示设置成功
	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawPhoneSetSuccess})
	b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		ShowAlert: true,
		Text:      successText,
	})

	// 进入提款页面
	return handleWithdrawShowPage(ctx, b, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
		companyId, 0, tgBotCache, userId)
}

// Step 7: 金额输入
func handleWithdrawAmountInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	text := strings.TrimSpace(tgUpdate.Text)

	// 解析 "提现 金额 地址" 格式
	amount, address, parseErr := parseWithdrawCommand(text)
	if parseErr != nil {
		errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawFormatError})
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			ShowAlert: true,
			Text:      errText,
		})
		return nil
	}

	// 金额校验
	amountFloat, _ := strconv.ParseFloat(amount, 64)
	if amountFloat <= 0 {
		errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawInvalidAmount})
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			ShowAlert: true,
			Text:      errText,
		})
		return nil
	}

	// 校验余额
	defaultCurrency := ""
	reqGetUserInfoByUserId3 := &users.GetUserInfoByUserIdRequest{UserId: userId}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId req: %+v, userId: %d", reqGetUserInfoByUserId3, userId)
	userInfoResp, rpcErr := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId3)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId resp: %+v, err: %v, userId: %d", userInfoResp, rpcErr, userId)
	if rpcErr == nil && userInfoResp.BaseResp.Code == svcErr.Success {
		defaultCurrency = userInfoResp.User.DefaultCurrency
	}
	if defaultCurrency != "" {
		reqGetUserWalletBalances2 := &finance.GetUserWalletBalancesRequest{
			UserId:   userId,
			Currency: defaultCurrency,
			Type:     1, // 现金钱包
		}
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances req: %+v, userId: %d", reqGetUserWalletBalances2, userId)
		walletResp, wErr := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, reqGetUserWalletBalances2)
		logx.WithContext(ctx).Infof("RPC GetUserWalletBalances resp: %+v, err: %v, userId: %d", walletResp, wErr, userId)
		if wErr == nil && walletResp.BaseResp.Code == svcErr.Success && len(walletResp.WalletList) > 0 {
			balanceFloat, _ := strconv.ParseFloat(walletResp.WalletList[0].Amount, 64)
			if amountFloat > balanceFloat {
				errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawInsufficientBalance})
				b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{ShowAlert: true, Text: errText})
				return nil
			}
		}
	}

	// 校验单笔限额（从 GlobalWithdrawSetting 获取）
	if defaultCurrency != "" {
		reqGetGlobalWithdrawSetting := &cashFlow.GetGlobalWithdrawSettingRequest{UserId: userId}
		logx.WithContext(ctx).Infof("RPC GetGlobalWithdrawSetting req: %+v, userId: %d", reqGetGlobalWithdrawSetting, userId)
		gwsResp, gwsErr := rpc.GetCashflowClient().GetGlobalWithdrawSetting(ctx, reqGetGlobalWithdrawSetting)
		logx.WithContext(ctx).Infof("RPC GetGlobalWithdrawSetting resp: %+v, err: %v, userId: %d", gwsResp, gwsErr, userId)
		if gwsErr == nil && gwsResp.BaseResp.Code == 0 && gwsResp.Setting != nil && gwsResp.Setting.Extra != nil {
			for _, cs := range gwsResp.Setting.Extra.CurrencyWithdrawSettingList {
				if cs.Currency == defaultCurrency {
					if cs.HighestAmount > 0 && amountFloat > float64(cs.HighestAmount) {
						errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawAmountExceedLimit})
						b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{ShowAlert: true, Text: errText})
						return nil
					}
					if cs.LowestAmount > 0 && amountFloat < float64(cs.LowestAmount) {
						errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawInvalidAmount})
						b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{ShowAlert: true, Text: errText})
						return nil
					}
					break
				}
			}
		}
	}

	session.Amount = amount
	session.Address = address

	// 如果地址在命令中已提供，直接进入密码验证
	if address != "" {
		session.Step = base.WithdrawStepPasswordVerify
		tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

		pwdText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterPayPassword})
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   pwdText,
		})
		return nil
	}

	// 没有地址，需要输入
	session.Step = base.WithdrawStepAddress
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	// 查询已保存的地址
	reqListUserAccount := &cashFlow.ListUserAccountRequest{
		UserId: userId,
	}
	logx.WithContext(ctx).Infof("RPC ListUserAccount req: %+v, userId: %d", reqListUserAccount, userId)
	listResp, err := rpc.GetCashflowClient().ListUserAccount(ctx, reqListUserAccount)
	logx.WithContext(ctx).Infof("RPC ListUserAccount resp: %+v, err: %v, userId: %d", listResp, err, userId)
	if err == nil && len(listResp.UserAccounts) > 0 {
		// 有已保存地址，展示按钮列表
		inlineButtons := make([][]models.InlineKeyboardButton, 0)
		for _, account := range listResp.UserAccounts {
			addr := ""
			if account.Fields != nil {
				if val, ok := account.Fields["value"]; ok {
					addr = val
				}
			}
			btnText := fmt.Sprintf("%s %s", account.Alias, addr)
			callbackData := mustEncrypt(
				fmt.Sprintf("%saddress_select:%s:%s", base.WithdrawCallbackPrefix, addr, account.Alias),
				tgUpdate.UserChatId,
			)
			inlineButtons = append(inlineButtons, []models.InlineKeyboardButton{
				{Text: btnText, CallbackData: callbackData},
			})
		}

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      tgUpdate.UserChatId,
			Text:        "请选择提现地址",
			ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: inlineButtons},
		})
	} else {
		// 无已保存地址，提示输入
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   "请输入提现地址",
		})
	}

	return nil
}

// Step 8: 地址输入（文本）
func handleWithdrawAddressInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	address := strings.TrimSpace(tgUpdate.Text)

	if address == "" {
		return nil
	}

	session.Address = address
	session.Step = base.WithdrawStepPasswordVerify
	tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

	pwdText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterPayPassword})
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   pwdText,
	})
	return nil
}

// Step 9: 密码验证
func handleWithdrawPasswordVerifyInput(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle, companyId int64,
	tgBotCache cache.TgBotCache, userId int64, session *cache.WithdrawSession) error {

	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	password := strings.TrimSpace(tgUpdate.Text)

	// 验证支付密码
	reqVerifyPayPassword2 := &users.VerifyPayPasswordRequest{
		UserId:   userId,
		Password: password,
	}
	logx.WithContext(ctx).Infof("RPC VerifyPayPassword req: %+v, userId: %d", reqVerifyPayPassword2, userId)
	verifyResp, err := rpc.GetUserRpcClient().VerifyPayPassword(ctx, reqVerifyPayPassword2)
	logx.WithContext(ctx).Infof("RPC VerifyPayPassword resp: %+v, err: %v, userId: %d", verifyResp, err, userId)
	if err != nil || verifyResp.BaseResp.Code != svcErr.Success {
		errText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawWrongPassword})
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			ShowAlert: true,
			Text:      errText,
		})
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

	// 获取用户默认币种
	defaultCurrency := ""
	reqGetUserInfoByUserId4 := &users.GetUserInfoByUserIdRequest{UserId: userId}
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId req: %+v, userId: %d", reqGetUserInfoByUserId4, userId)
	userInfoResp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, reqGetUserInfoByUserId4)
	logx.WithContext(ctx).Infof("RPC GetUserInfoByUserId resp: %+v, err: %v, userId: %d", userInfoResp, err, userId)
	if err == nil && userInfoResp.BaseResp.Code == svcErr.Success {
		defaultCurrency = userInfoResp.User.DefaultCurrency
	}

	// 调用 cashflow CreateWithdrawOrder 提交提款
	reqCreateWithdrawOrder := &cashFlow.CreateWithdrawOrderRequest{
		Amount:     session.Amount,
		UserId:     userId,
		WalletType: 1, // 现金钱包
		Currency:   defaultCurrency,
		CompanyId:  companyId,
	}
	logx.WithContext(ctx).Infof("RPC CreateWithdrawOrder req: %+v, userId: %d", reqCreateWithdrawOrder, userId)
	withdrawResp, err := rpc.GetCashflowClient().CreateWithdrawOrder(ctx, reqCreateWithdrawOrder)
	logx.WithContext(ctx).Infof("RPC CreateWithdrawOrder resp: %+v, err: %v, userId: %d", withdrawResp, err, userId)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWithdrawSubmit CreateWithdrawOrder err: %v, userId: %d", err, userId)
	}

	// 清除会话
	tgBotCache.DeleteWithdrawSession(ctx, tgUpdate.UserId)

	// 读取完成信息（ExtraContent）+ 模板解析
	successText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawSubmitResult})

	if session.MenuID > 0 && dBOperator != nil {
		menuContent, contentErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, session.MenuID)
		if contentErr == nil && menuContent != nil && len(menuContent.ExtraContent) > 0 {
			for _, content := range menuContent.ExtraContent {
				langType := base.CorrectLangType(content.LangType)
				if langType == userLang && content.Text != "" {
					successText = content.Text
					break
				}
			}
			// 处理模板 {{function_key}}
			botInfo, botErr := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
			if botErr == nil && botInfo != nil {
				successText = processFunctionTemplate(ctx, successText, tgUpdate, dBOperator, companyId, rpc, i18nBundle, userLang, botInfo)
			}
		}
	}

	text, _ := makeStartLinkCopyable(successText)
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   text,
	})
	return nil
}

// ============================================================
// HandleWithdrawCallback 处理提款回调
// ============================================================

func HandleWithdrawCallback(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, topupAction string,
	rpc *rpcclient.RpcClient, dBOperator *db.DBOperator, i18nBundle *i18n.Bundle,
	companyId, agentId int64, tgBotCache cache.TgBotCache) error {

	logx.WithContext(ctx).Infof("HandleWithdrawCallback action: %s, userId: %d", topupAction, tgUpdate.UserId)

	parts := strings.SplitN(topupAction, ":", -1)
	if len(parts) == 0 {
		return fmt.Errorf("empty withdraw action")
	}

	action := parts[0]

	switch action {
	case "realname_input":
		// 进入实名输入流程
		session := &cache.WithdrawSession{
			Step:      base.WithdrawStepRealName,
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

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   "请输入您的真实姓名",
		})
		return nil

	case "address_select":
		// 用户从按钮选择了已保存地址
		if len(parts) >= 3 {
			session, err := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId)
			if err == nil && session != nil {
				session.Address = parts[1]
				session.AddressName = parts[2]
				session.Step = base.WithdrawStepPasswordVerify
				tgBotCache.SetWithdrawSession(ctx, tgUpdate.UserId, session)

				localizer := i18n.NewLocalizer(i18nBundle, tgUpdate.LangCode)
				pwdText := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.WithdrawEnterPayPassword})
				b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID: tgUpdate.UserChatId,
					Text:   pwdText,
				})
			}
		}
		return nil

	default:
		return fmt.Errorf("unknown withdraw action: %s", action)
	}
}

// ============================================================
// 工具函数
// ============================================================

// parseWithdrawCommand 解析 "提现 金额 地址" 格式
func parseWithdrawCommand(text string) (amount string, address string, err error) {
	text = strings.TrimSpace(text)

	// 支持 "提现 金额 地址" 格式
	if strings.HasPrefix(text, "提现") {
		text = strings.TrimPrefix(text, "提现")
		text = strings.TrimSpace(text)
	}

	parts := strings.Fields(text)
	if len(parts) < 1 {
		return "", "", fmt.Errorf("empty command")
	}

	amount = parts[0]
	if len(parts) >= 2 {
		address = parts[1]
	}

	return amount, address, nil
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
