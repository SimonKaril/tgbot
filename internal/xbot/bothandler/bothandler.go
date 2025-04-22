package bothandler

import (
	"context"
	"encoding/json"
	"fmt"
	"git.168tzi.com/cash/common/constant"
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
	"strconv"
)

func NewBotHandlerFunc(rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator) bot.HandlerFunc {
	return func(ctx context.Context, bot *bot.Bot, update *models.Update) {
		if update.Message.Text == "/start" {
			handleStart(ctx, bot, update, botGetter, i18nBundle, dBOperator)
		} else {
			handleDefault(ctx, bot, update, rpc, botGetter, i18nBundle, dBOperator)
		}
		return
	}
}

// 处理/start命令
func handleStart(ctx context.Context, b *bot.Bot, update *models.Update, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator) {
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

	exitBot, _ := botGetter.GetBot(ctx, b.Token())

	if err = botmenu.SendStartMenu(ctx, b, update, i18nBundle, userLang, dBOperator, exitBot.GetCompanyID()); err != nil {
		logx.WithContext(ctx).Errorf("handleStart error sending default message: %v", err)
	}

	return
}

// 处理默认消息
func handleDefault(ctx context.Context, b *bot.Bot, update *models.Update,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator) {
	logx.WithContext(ctx).Infof("handleDefault token: %s, update: %+v", b.Token(), update)

	if update == nil || update.Message == nil {
		logx.WithContext(ctx).Errorf("HandleDefault: update or update.Message is nil")
		return
	}

	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault Error marshalling message to JSON: %v, message(%+v)", err, update.Message)
	}
	logx.WithContext(ctx).Infof("HandleDefault Received message: %s\n", messageJSON)

	companyDomain, err := getCompanyDomain(ctx, b, update, rpc, botGetter)
	if companyDomain == "" || err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault can not get bot token : %v, err : %v", b.Token(), err)
		return
	}

	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}
	exitBot, _ := botGetter.GetBot(ctx, b.Token())
	hash := constant.HashWithSalt([]int64{update.Message.From.ID,
		exitBot.GetCompanyID()},
		[]string{update.Message.From.Username,
			update.Message.From.FirstName,
			update.Message.From.LastName,
			update.Message.From.LanguageCode},
		len(update.Message.From.Username))
	companyUrl := fmt.Sprintf("https://%s/sso?id=%d&company_id=%d&user_name=%s&first_name=%s&last_name=%s&language_code=%s&hash=%s&lang=%s",
		companyDomain, update.Message.From.ID, exitBot.GetCompanyID(), update.Message.From.Username, update.Message.From.FirstName, update.Message.From.LastName, update.Message.From.LanguageCode, hash, userLang)

	logx.WithContext(ctx).Infof("HandleDefault companyUrl: %s", companyUrl)

	if err = botmenu.DefaultMenu(ctx, b, update, companyUrl, i18nBundle, userLang, exitBot.GetCompanyID(), dBOperator); err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault error sending default message: %v", err)
	}
	return
}

func getCompanyDomain(ctx context.Context, b *bot.Bot, update *models.Update,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter) (string, error) {

	botInfo, ok := botGetter.GetBot(ctx, b.Token())
	if !ok {
		logx.WithContext(ctx).Errorf("getBusinessID error xbot token: %s", b.Token())
		return "", errors.Errorf("userRegisterAndLogin getBusinessID error xbot token: %s", b.Token())
	}

	companyId := botInfo.GetCompanyID()
	account := "tg" + strconv.FormatInt(update.Message.Chat.ID, 10)
	// 获取用户信息
	userInfo, err := users.NewUsersClient(rpc.UsersCli.Conn()).GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin get user info err: %+v", err)
		return "", err
	}

	logx.WithContext(ctx).Errorf("oneClickLogin user rpc req Account(%s), CompanyId(%d)", account, companyId)
	apiResp, err := users.NewUsersClient(rpc.UsersCli.Conn()).OneClickLogin(ctx, &users.OneClickLoginRequest{
		Account:   account,
		CompanyId: companyId,
		Platform:  "tg",
		IsClient:  true,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("oneClickLogin error: %+v Account(%s), CompanyId(%d)", err, account, companyId)
		return "", err
	}

	if apiResp.Token == "" {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin token is nil, Account(%s), CompanyId(%d)", account, companyId)
		return "", errors.Errorf("userRegisterAndLogin token is nil, Account(%s), CompanyId(%d)", account, companyId)
	}

	logx.WithContext(ctx).Errorf("oneClickLogin apiResp: %+v", apiResp)
	if userInfo.BaseResp.Code == svcErr.SvcErrorNoRecord {
		// 没有注册,需要初始化钱包
		err = initWallet(ctx, rpc, apiResp, companyId)
		if err != nil {
			return "", err
		}
	} else if userInfo.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin get user info err: %s", account)
		return "", errors.Errorf("userRegisterAndLogin get user info err: %s", account)
	}

	// 获取公司域名
	sysApiResp, err := system.NewSystemClient(rpc.SysCli.Conn()).ListSysLinkSettings(ctx, &system.ListSysLinkSettingsRequest{
		CompanyId: companyId,
		LoginType: int32(users.UserType_UserTypeMember),
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("ListSysLinkSettings error: %v, CompanyId(%d)", err, companyId)
		return "", err
	}

	companyUrl := ""
	for _, setting := range sysApiResp.SysLinkSettings {
		// 会员 && h5启用
		if setting.LoginType == int32(users.UserType_UserTypeMember) && setting.IsWebChange == int32(system.SwitchStatus_ON) {
			companyUrl = setting.Url
			break
		}
	}
	return companyUrl, nil
}

func initWallet(ctx context.Context, rpc *rpcclient.RpcClient, apiResp *users.RegisterLoginResponse, companyId int64) error {
	rollback := true
	defer func() {
		// 创建失败删除用户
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
	err := batchCreateUserWallet(ctx, rpc, companyId, apiResp.User.Id)
	if err != nil {
		logx.WithContext(ctx).Errorf("userRegisterAndLogin batchCreateUserWallet err(%+v), companyId(%d), userId(%d)", err, companyId, apiResp.User.Id)
		return err
	}

	rollback = false
	return nil
}

// batchCreateUserWallet 批量创建用户钱包
func batchCreateUserWallet(ctx context.Context, rpc *rpcclient.RpcClient, companyId, userId int64) error {
	companyResp, err := users.NewUsersClient(rpc.UsersCli.Conn()).GetCompanyDetails(ctx, &users.GetCompanyDetailsRequest{Id: companyId})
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

	walletResp, err := finance.NewFinanceClient(rpc.FinanceCli.Conn()).BatchCreateWallet(ctx, &finance.BatchCreateWalletRequest{UserId: userId, CreateWallet: createWalletList})
	if err != nil || walletResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet BatchCreateWallet cashFlow rpc err(%+v), resp(%+v)", err, walletResp)
		return errors.Errorf("batchCreateUserWallet BatchCreateWallet cashFlow rpc err(%+v), resp(%+v)", err, walletResp)
	}

	return nil
}
