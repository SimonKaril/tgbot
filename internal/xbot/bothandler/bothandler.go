package bothandler

import (
	"context"
	"encoding/json"
	"fmt"
	"git.168tzi.com/cash/common/protocol/ac"
	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/mr"
	"strconv"

	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmenu"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

func NewBotHandlerFunc(rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle) bot.HandlerFunc {
	return func(ctx context.Context, bot *bot.Bot, update *models.Update) {
		if update.Message.Text == "/start" {
			handleStart(ctx, bot, update, i18nBundle)
		} else {
			handleDefault(ctx, bot, update, rpc, botGetter, i18nBundle)
		}
		return
	}
}

// 处理/start命令
func handleStart(ctx context.Context, b *bot.Bot, update *models.Update, i18nBundle *i18n.Bundle) {

	logx.WithContext(ctx).Debugf("handleStart token: %s, update: %v", b.Token(), update)

	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleStart error marshalling message to JSON: %v", err)
		return
	}
	logx.WithContext(ctx).Debugf("handleStart Received message: %s", messageJSON)

	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}

	if err = botmenu.SendStartMenu(ctx, b, update, i18nBundle, userLang); err != nil {
		logx.WithContext(ctx).Errorf("handleStart error sending default message: %v", err)
	}

	return
}

// 处理默认消息
func handleDefault(ctx context.Context, b *bot.Bot, update *models.Update,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle) {

	logx.WithContext(ctx).Debugf("handleDefault token: %s, update: %v", b.Token(), update)

	if update == nil || update.Message == nil {
		logx.WithContext(ctx).Errorf("HandleDefault: update or update.Message is nil")
		return
	}

	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault Error marshalling message to JSON: %v", err)
	}
	logx.WithContext(ctx).Infof("HandleDefault Received message: %s\n", messageJSON)

	userToken, companyDomain, err := userRegisterAndLogin(ctx, b, update, rpc, botGetter)
	if companyDomain == "" || err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault can not get bot token : %v, err : %v", b.Token(), err)
		return
	}

	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}

	companyUrl := fmt.Sprintf("https://%s/sso?lang=%s&token=%s", companyDomain, userLang, userToken)

	logx.WithContext(ctx).Infof("handleDefault companyUrl: %s", companyUrl)

	if err = botmenu.DefaultMenu(ctx, b, update, companyUrl, i18nBundle, userLang); err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault error sending default message: %v", err)
	}
	return
}

func userRegisterAndLogin(ctx context.Context, b *bot.Bot, update *models.Update,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter) (string, string, error) {

	botInfo, ok := botGetter.GetBot(ctx, b.Token())
	if !ok {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin getBusinessID error xbot token: %s", b.Token())
		return "", "", errors.Errorf("userRegisterAndLogin getBusinessID error xbot token: %s", b.Token())
	}

	companyId := botInfo.GetCompanyID()
	account := "tg-" + strconv.FormatInt(update.Message.Chat.ID, 10)
	userInfo, err := users.NewUsersClient(rpc.UsersCli.Conn()).GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin get user info err: %+v", err)
		return "", "", err
	}

	apiResp, err := users.NewUsersClient(rpc.UsersCli.Conn()).OneClickLogin(ctx, &users.OneClickLoginRequest{
		Account:   account,
		CompanyId: companyId,
		Platform:  "tg",
		IsClient:  true,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("oneClickLogin error: %v", err)
		return "", "", err
	}

	if userInfo.BaseResp.Code == svcErr.SvcErrorNoRecord {
		// 没有注册,需要初始化钱包、kafka
		err = userRegister(ctx, rpc, apiResp, companyId)
		if err != nil {
			return "", "", err
		}
	} else if userInfo.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin get user info err: %+v", account)
		return "", "", errors.Errorf("userRegisterAndLogin get user info err: %+v", account)
	}

	sysApiResp, err := system.NewSystemClient(rpc.SysCli.Conn()).ListSysLinkSettings(ctx, &system.ListSysLinkSettingsRequest{
		CompanyId: companyId,
		LoginType: int32(users.UserType_UserTypeMember),
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("ListSysLinkSettings error: %v", err)
		return "", "", err
	}

	userToken := apiResp.Token
	if userToken == "" {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin token is nil")
		return "", "", errors.Errorf("userRegisterAndLogin token is nil")
	}

	companyUrl := ""
	for _, setting := range sysApiResp.SysLinkSettings {
		// 会员 && h5启用
		if setting.LoginType == int32(users.UserType_UserTypeMember) && setting.IsWebChange == int32(system.SwitchStatus_ON) {
			companyUrl = setting.Url
			break
		}
	}
	return userToken, companyUrl, nil
}

func userRegister(ctx context.Context, rpc *rpcclient.RpcClient, apiResp *users.RegisterLoginResponse, companyId int64) error {
	rollback := true
	defer func() {
		if !rollback {
			return
		}
		resp, err := users.NewUsersClient(rpc.UsersCli.Conn()).DeleteUser(ctx, &users.DeleteUserRequest{Ids: []int64{apiResp.User.Id, apiResp.UnActiveAgentId}})
		if err != nil || resp.BaseResp.Code != svcErr.Success {
			logx.WithContext(ctx).Errorf("userRegisterAndLogin DeleteUser users rpc err(%+v), resp(%+v)", err, resp)
		}
		return
	}()
	// 创建用户钱包
	err := mr.Finish(
		func() error {
			return batchCreateUserWallet(ctx, rpc, companyId, apiResp.User.Id, 0)
		},
		func() error {
			if apiResp.UnActiveAgentId > 0 {
				// 先获取该隐藏代理信息
				agentInfo, err := users.NewUsersClient(rpc.UsersCli.Conn()).GetUserInfoByUserId(ctx, &users.GetUserInfoByUserIdRequest{UserId: apiResp.UnActiveAgentId})
				if err != nil || agentInfo.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("userRegisterAndLogin error! in(%+v) err(%+v) resp(%+v)", apiResp.UnActiveAgentId, err, agentInfo)
					return errors.Errorf("userRegisterAndLogin error! in(%+v) err(%+v) resp(%+v)", apiResp.UnActiveAgentId, err, agentInfo)
				}
				// 调用ac服务同步代理默认权限
				acReq := ac.SyncMasterAccountDefaultRoleRequest{
					SyncAgentMasterAccountRole: true,
					UserType:                   int32(users.UserType_UserTypeAgent),
					CreateBy:                   companyId,
					AgentMasterAccountIds:      []*ac.SyncMasterAccountDefaultRoleRequestItem{{UserId: apiResp.UnActiveAgentId, CompanyId: companyId, AgentLevel: agentInfo.User.AgentLevel, AgentId: agentInfo.User.AgentId}},
				}

				acRest, err := ac.NewAcClient(rpc.AcCli.Conn()).SyncMasterAccountDefaultRole(ctx, &acReq)
				if err != nil || acRest.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("userRegisterAndLogin SyncMasterAccountDefaultRole error! in(%+v) err(%+v) resp(%+v)", &acReq, err, acRest)
					return errors.Errorf("userRegisterAndLogin SyncMasterAccountDefaultRole error! in(%+v) err(%+v) resp(%+v)", &acReq, err, acRest)
				}
			}
			return nil
		},
	)

	if err != nil {
		return err
	}

	// 发送register msg to kafka
	sendReq := &users.PublishRegisterMsgRequest{UserId: apiResp.User.Id, CompanyId: apiResp.User.CompanyId}
	sendResp, err := users.NewUsersClient(rpc.UsersCli.Conn()).PublishRegisterMsg(ctx, sendReq)
	if err != nil {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin PublishRegisterMsg error! in(%+v) err(%+v) resp(%+v)", sendReq, err, sendResp)
		return err
	}

	if sendResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Infof("userRegisterAndLogin PublishRegisterMsg error! in(%+v) resp(%+v)", sendReq, sendResp)
		return errors.Errorf("userRegisterAndLogin PublishRegisterMsg error! in(%+v) resp(%+v)", sendReq, sendResp)
	}

	rollback = false
	return nil
}

// batchCreateUserWallet 批量创建用户钱包
func batchCreateUserWallet(ctx context.Context, rpc *rpcclient.RpcClient, companyId, userId int64, isGuest int) error {
	companyResp, err := users.NewUsersClient(rpc.UsersCli.Conn()).GetCompanyDetails(ctx, &users.GetCompanyDetailsRequest{Id: companyId})
	if err != nil || companyResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet get company details err(%+v), resp(%+v)", err, companyResp)
		return errors.Errorf("batchCreateUserWallet get company details err(%+v), resp(%+v)", err, companyResp)
	}
	openCurrency := companyResp.Element.Company.User.OpenCurrency
	createWalletList := make([]*finance.CreateWallet, 0, len(openCurrency))
	for _, currency := range openCurrency {
		amount := ""
		if isGuest != 0 {
			if a, ok := base.Currency2TryAmount[currency]; ok {
				amount = a
			}
		}
		createWalletList = append(createWalletList, &finance.CreateWallet{
			Currency: currency,
			Type:     finance.WalletType_Cash,
		}, &finance.CreateWallet{
			Currency: currency,
			Type:     finance.WalletType_Bonus,
			Amount:   amount,
		})
	}

	walletResp, err := finance.NewFinanceClient(rpc.FinanceCli.Conn()).BatchCreateWallet(ctx, &finance.BatchCreateWalletRequest{UserId: userId, CreateWallet: createWalletList})
	if err != nil || walletResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet BatchCreateWallet cashFlow rpc err(%+v), resp(%+v)", err, walletResp)
		return errors.Errorf("batchCreateUserWallet BatchCreateWallet cashFlow rpc err(%+v), resp(%+v)", err, walletResp)
	}

	return nil
}
