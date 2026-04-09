package bothandler

import (
	"context"
	"strconv"

	"git.168tzi.com/cash/tgbot/internal/base"

	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmenu"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

func NewBotHandlerFunc(rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator) bot.HandlerFunc {
	return func(ctx context.Context, bot *bot.Bot, update *models.Update) {
		defer func() {
			if r := recover(); r != nil {
				logx.WithContext(ctx).Errorf("BotHandlerFunc panic recovered: %v", r)
			}
		}()
		logx.WithContext(ctx).Errorf("BotHandlerFunc: ==========NewBotHandlerFunc==============")
		if update == nil {
			logx.WithContext(ctx).Errorf("BotHandlerFunc: update or update.Message is nil")
			return
		}
		tgUpdate := &base.TgUpdateStruct{}
		if update.Message != nil {
			userLang := base.CorrectLangType(update.Message.From.LanguageCode)
			// 消息发送
			tgUpdate.LangCode = userLang
			tgUpdate.InitLangCode = update.Message.From.LanguageCode
			tgUpdate.UserChatId = update.Message.Chat.ID
			tgUpdate.FirstName = update.Message.From.FirstName
			tgUpdate.LastName = update.Message.From.LastName
			tgUpdate.UserName = update.Message.From.Username
			tgUpdate.Text = update.Message.Text
			tgUpdate.UserId = update.Message.From.ID
			tgUpdate.CallBackType = base.ChatCallBackTypeChatText
		} else if update.CallbackQuery != nil {
			userLang := base.CorrectLangType(update.CallbackQuery.From.LanguageCode)
			// 点击内联按钮
			tgUpdate.LangCode = userLang
			tgUpdate.InitLangCode = update.CallbackQuery.From.LanguageCode
			tgUpdate.UserChatId = update.CallbackQuery.Message.Message.Chat.ID
			tgUpdate.FirstName = update.CallbackQuery.From.FirstName
			tgUpdate.LastName = update.CallbackQuery.From.LastName
			tgUpdate.UserName = update.CallbackQuery.From.Username
			tgUpdate.UserId = update.CallbackQuery.From.ID
			tgUpdate.CallBackType = base.ChatCallBackTypeInlineButton
			data, err := base.Decrypt(update.CallbackQuery.Data, strconv.FormatInt(tgUpdate.UserChatId, 10))
			if err != nil {
				logx.WithContext(ctx).Errorf("BotHandlerFunc: Decrypt error: %v", err)
				return
			}
			tgUpdate.Text = data
		} else {
			logx.WithContext(ctx).Errorf("BotHandlerFunc: Message and CallbackQuery is nil update(%+v)", update)
			return
		}

		tgBot, _ := botGetter.GetBot(ctx, bot.Token())
		if !checkCompanyTgBotIsOpen(ctx, rpc, tgBot.GetCompanyID()) {
			logx.WithContext(ctx).Errorf("checkCompanyTgBotIsOpen companyID(%d) tgBot is not open", tgBot.GetCompanyID())
			return
		}

		companyUrls, _ := getCompanyDomain(ctx, bot, tgUpdate, rpc, botGetter)
		if tgUpdate.Text == base.TgBotMenuStart {
			handleStart(ctx, bot, tgUpdate, botGetter, i18nBundle, dBOperator, companyUrls, rpc)
		} else {
			handleDefault(ctx, bot, tgUpdate, rpc, botGetter, i18nBundle, dBOperator, companyUrls)
		}
	}
}

// 处理/start命令
func handleStart(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, botGetter botmanager.BotGetter,
	i18nBundle *i18n.Bundle, dBOperator *db.DBOperator, companyUrls []string, rpc *rpcclient.RpcClient) {

	exitBot, _ := botGetter.GetBot(ctx, b.Token())

	botInfo, err := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
	if err != nil {
		logx.WithContext(ctx).Errorf("handleStart error FindByToken : %v", err)
		return
	}

	langCode := botInfo.DefLang

	if err = botmenu.SendStartMenu(ctx, b, tgUpdate, i18nBundle, dBOperator, exitBot.GetCompanyID(), exitBot.GetAgentID(), botInfo, companyUrls, langCode); err != nil {
		logx.WithContext(ctx).Errorf("handleStart error sending default message: %v", err)
	}

	return
}

// 处理默认消息
func handleDefault(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, rpc *rpcclient.RpcClient,
	botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator, companyUrls []string) {

	botInfo, err := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
	if err != nil {
		logx.WithContext(ctx).Errorf("handleDefault error FindByToken : %v", err)
		return
	}

	userLang := base.CorrectLangType(botInfo.DefLang)
	// 不是三个默认的其中一个给予默认值
	//if userLang != "zh" && userLang != "en" && userLang != "vi" {
	//	userLang = botInfo.DefLang
	//}
	exitBot, _ := botGetter.GetBot(ctx, b.Token())

	if err = botmenu.DefaultMenu(ctx, b, tgUpdate, userLang, exitBot.GetCompanyID(), exitBot.GetAgentID(), dBOperator, rpc, i18nBundle, companyUrls); err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault error sending default message: %v", err)
	}
	return
}

func getCompanyDomain(ctx context.Context, b *bot.Bot, update *base.TgUpdateStruct,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter) ([]string, error) {

	botInfo, ok := botGetter.GetBot(ctx, b.Token())
	if !ok {
		logx.WithContext(ctx).Errorf("getCompanyDomain GetBot error xbot token: %s", b.Token())
		return nil, errors.Errorf("getCompanyDomain GetBot error xbot token: %s", b.Token())
	}

	companyId := botInfo.GetCompanyID()
	agentId := botInfo.GetAgentID()

	// 屏蔽 用户注册并登录
	account := "tg" + strconv.FormatInt(update.UserChatId, 10)
	// 获取用户信息
	userInfo, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil && userInfo != nil && userInfo.BaseResp.Code != svcErr.SvcErrorNoRecord {
		logx.WithContext(ctx).Errorf("getCompanyDomain userRegisterAndLogin get user info err: %+v", err)
		return nil, err
	}
	logx.WithContext(ctx).Errorf("getCompanyDomain_userInfo(%+v),update(%+v)", userInfo, update)

	apiResp, err := rpc.GetUserRpcClient().OneClickLogin(ctx, &users.OneClickLoginRequest{
		Account:   account,
		CompanyId: companyId,
		Platform:  "tg",
		IsClient:  true,
		AgentId:   agentId,
		TelegramInfo: &users.TelegramInfo{
			FirstName: update.FirstName,
			LastName:  update.LastName,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("getCompanyDomain oneClickLogin error: %+v Account(%s), CompanyId(%d)", err, account, companyId)
		return nil, err
	}
	logx.WithContext(ctx).Errorf("getCompanyDomain apiResp(%+v)", apiResp)

	if apiResp.Token == "" {
		logx.WithContext(ctx).Errorf("getCompanyDomain oneClickLogin token is nil, Account(%s), CompanyId(%d)", account, companyId)
		return nil, errors.Errorf("getCompanyDomain oneClickLogin token is nil, Account(%s), CompanyId(%d)", account, companyId)
	}

	if userInfo != nil && userInfo.BaseResp.Code == svcErr.SvcErrorNoRecord {
		// 没有注册,需要初始化钱包
		err = initWallet(ctx, rpc, apiResp, companyId)
		if err != nil {
			return nil, err
		}
	} else if userInfo.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("getCompanyDomain userRegisterAndLogin get user info err: %s", account)
		return nil, errors.Errorf("getCompanyDomain userRegisterAndLogin get user info err: %s", account)
	}

	pagination := &system.Pagination{
		Page:     1,
		PageSize: 20,
	}

	// 需要区分会员
	memberType := int32(system.MemberType_MtDIRECT)
	if agentId > 0 {
		memberType = int32(system.MemberType_MtAGENT)
	}
	// 获取公司域名
	sysApiResp, err := rpc.GetSystemRpcClient().ListSysLinkSettings(ctx, &system.ListSysLinkSettingsRequest{
		CompanyId:  companyId,
		LoginType:  int32(users.UserType_UserTypeMember),
		Pagination: pagination,
		MemberType: memberType,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("getCompanyDomain ListSysLinkSettings error: %v, CompanyId(%d)", err, companyId)
		return nil, err
	}

	logx.WithContext(ctx).Errorf("getCompanyDomain companyID(%d) sysApiResp(%+v)", companyId, sysApiResp)
	companyUrls := make([]string, 0)

	for _, setting := range sysApiResp.SysLinkSettings {
		// 会员 && h5启用
		if setting.LoginType == int32(users.UserType_UserTypeMember) && setting.IsWebChange == int32(system.SwitchStatus_ON) {
			companyUrls = append(companyUrls, setting.Url)
		}
	}
	if len(companyUrls) == 0 {
		logx.WithContext(ctx).Errorf("getCompanyDomain companyID(%d) no companyUrls", companyId)
		return nil, errors.Errorf("getCompanyDomain companyID(%d) no companyUrls", companyId)
	}
	logx.WithContext(ctx).Infof("getCompanyDomain companyUrls: %+v", companyUrls)
	return companyUrls, nil
}

func initWallet(ctx context.Context, rpc *rpcclient.RpcClient, apiResp *users.RegisterLoginResponse, companyId int64) error {
	rollback := true
	defer func() {
		// 创建失败删除用户
		if !rollback {
			return
		}
		resp, err := rpc.GetUserRpcClient().DeleteUser(ctx, &users.DeleteUserRequest{Ids: []int64{apiResp.User.Id, apiResp.UnActiveAgentId}})
		if err != nil || resp.BaseResp.Code != svcErr.Success {
			logx.WithContext(ctx).Errorf("initWallet DeleteUser users rpc err(%+v), resp(%+v)", err, resp)
		}
		return
	}()
	// 创建用户钱包
	err := batchCreateUserWallet(ctx, rpc, companyId, apiResp.User.Id)
	if err != nil {
		logx.WithContext(ctx).Errorf("initWallet batchCreateUserWallet err(%+v), companyId(%d), userId(%d)", err, companyId, apiResp.User.Id)
		return err
	}

	rollback = false
	return nil
}

// batchCreateUserWallet 批量创建用户钱包
func batchCreateUserWallet(ctx context.Context, rpc *rpcclient.RpcClient, companyId, userId int64) error {
	companyResp, err := rpc.GetUserRpcClient().GetCompanyDetails(ctx, &users.GetCompanyDetailsRequest{Id: companyId})
	if err != nil || companyResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet get company details err(%+v), resp(%+v)", err, companyResp)
		return errors.Errorf("batchCreateUserWallet get company details err(%+v), resp(%+v)", err, companyResp)
	}
	openCurrency := companyResp.Element.Company.User.OpenCurrency
	createWalletList := make([]*finance.CreateWallet, 0, len(openCurrency))
	for _, currency := range openCurrency {
		createWalletList = append(createWalletList, &finance.CreateWallet{
			Currency: currency,
			Type:     finance.WalletType_Cash,
		}, &finance.CreateWallet{
			Currency: currency,
			Type:     finance.WalletType_Bonus,
			Amount:   "",
		})
	}

	walletResp, err := rpc.GetFinanceRpcClient().BatchCreateWallet(ctx, &finance.BatchCreateWalletRequest{CompanyId: companyId, UserId: userId, CreateWallet: createWalletList})
	if err != nil || walletResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet BatchCreateWallet NewFinanceClient rpc err(%+v), resp(%+v)", err, walletResp)
		return errors.Errorf("batchCreateUserWallet BatchCreateWallet NewFinanceClient rpc err(%+v), resp(%+v)", err, walletResp)
	}

	return nil
}

func checkCompanyTgBotIsOpen(ctx context.Context, rpc *rpcclient.RpcClient, companyId int64) bool {
	logx.WithContext(ctx).Infof("checkCompanyTgBotIsOpen companyID(%d)", companyId)

	companyOtherInfo, err := rpc.GetSystemRpcClient().GetCompanyOtherInfo(ctx, &system.GetCompanyOtherInfoRequest{UserId: companyId})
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
