package bothandler

import (
	"context"
	"encoding/json"
	"fmt"
	"git.168tzi.com/cash/common/constant"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmenu"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/core/logx"
)

func NewBotHandlerFunc(rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle) bot.HandlerFunc {
	return func(ctx context.Context, bot *bot.Bot, update *models.Update) {
		if update.Message.Text == "/start" {
			handleStart(ctx, bot, update, rpc, botGetter, i18nBundle)
		} else {
			handleDefault(ctx, bot, update, rpc, botGetter, i18nBundle)
		}
		return
	}
}

// 处理/start命令
func handleStart(ctx context.Context, b *bot.Bot, update *models.Update,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle) {

	logx.WithContext(ctx).Debugf("handleStart token: %s, update: %v", b.Token(), update)

	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleStart error marshalling message to JSON: %v", err)
		return
	}
	logx.WithContext(ctx).Debugf("handleStart Received message: %s", messageJSON)

	companyDomain, err := getCompanyDomain(ctx, b, update, rpc, botGetter)
	if companyDomain == "" || err != nil {
		logx.WithContext(ctx).Errorf("handleStart can not get bot token : %v, err : %v", b.Token(), err)
		return
	}
	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}
	exitBot, _ := botGetter.GetBot(context.Background(), b.Token())
	hash := constant.HashWithSalt([]int64{update.Message.From.ID,
		exitBot.GetCompanyID()},
		[]string{update.Message.From.Username,
			update.Message.From.FirstName,
			update.Message.From.LastName,
			update.Message.From.LanguageCode},
		len(update.Message.From.Username))
	//companyUrl := fmt.Sprintf("https://%s/sso?lang=%s&token=%s", companyDomain, userLang, userToken)
	companyUrl := fmt.Sprintf("https://%s/tgbot/v1/checkAccount?id=%d&companyId=%d&user_name=%s&first_name=%s&last_name=%s&language_code=%s&hash=hash=%s",
		companyDomain, update.Message.From.ID, exitBot.GetCompanyID(), update.Message.From.Username, update.Message.From.FirstName, update.Message.From.LastName, update.Message.From.LanguageCode, hash)

	logx.WithContext(ctx).Infof("handleStart companyUrl: %s", companyUrl)

	if err = botmenu.SendStartMenu(ctx, b, update, companyUrl, i18nBundle, userLang); err != nil {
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

	companyDomain, err := getCompanyDomain(ctx, b, update, rpc, botGetter)
	if companyDomain == "" || err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault can not get bot token : %v, err : %v", b.Token(), err)
		return
	}

	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}
	exitBot, _ := botGetter.GetBot(context.Background(), b.Token())
	hash := constant.HashWithSalt([]int64{update.Message.From.ID,
		exitBot.GetCompanyID()},
		[]string{update.Message.From.Username,
			update.Message.From.FirstName,
			update.Message.From.LastName,
			update.Message.From.LanguageCode},
		len(update.Message.From.Username))
	//companyUrl := fmt.Sprintf("https://%s/sso?lang=%s&token=%s", companyDomain, userLang, userToken)
	companyUrl := fmt.Sprintf("https://%s/tgbot/v1/checkAccount?id=%d&companyId=%d&user_name=%s&first_name=%s&last_name=%s&language_code=%s&hash=hash=%s",
		companyDomain, update.Message.From.ID, exitBot.GetCompanyID(), update.Message.From.Username, update.Message.From.FirstName, update.Message.From.LastName, update.Message.From.LanguageCode, hash)

	logx.WithContext(ctx).Infof("handleDefault companyUrl: %s", companyUrl)

	if err = botmenu.DefaultMenu(ctx, b, update, companyUrl, i18nBundle, userLang); err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault error sending default message: %v", err)
	}
	return
}

func getCompanyDomain(ctx context.Context, b *bot.Bot, update *models.Update,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter) (string, error) {

	botInfo, ok := botGetter.GetBot(ctx, b.Token())
	if !ok {
		logx.WithContext(ctx).Errorf("getBusinessID error xbot token: %s", b.Token())
		return "", nil
	}

	companyId := botInfo.GetCompanyID()

	sysApiResp, err := system.NewSystemClient(rpc.SysCli.Conn()).ListSysLinkSettings(ctx, &system.ListSysLinkSettingsRequest{
		CompanyId: companyId,
		LoginType: int32(users.UserType_UserTypeMember),
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("ListSysLinkSettings error: %v", err)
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
