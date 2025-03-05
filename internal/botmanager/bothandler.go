package botmanager

import (
	"context"
	"encoding/json"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

func NewBotHandlerFunc(rpc *svc.RpcClient, botTokenModel model.BotTokenModel) bot.HandlerFunc {
	return func(ctx context.Context, bot *bot.Bot, update *models.Update) {
		if update.Message.Text == "/start" {
			HandleStart(ctx, bot, update, rpc, botTokenModel)
		} else {
			HandleDefault(ctx, bot, update, rpc, botTokenModel)
		}
		return
	}

}

// HandleStart 处理/start命令
func HandleStart(ctx context.Context, b *bot.Bot, update *models.Update, rpc *svc.RpcClient, botTokenModel model.BotTokenModel) {
	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.Errorf("HandleStart error marshalling message to JSON: %v", err)
		return
	} else {
		logx.Infof("HandleStart Received message: %s\n", messageJSON)
	}

	userToken, companyDomain, err := userRegisterAndLogin(ctx, b, update, rpc, botTokenModel)
	if companyDomain == "" || err != nil {
		logx.Errorf("HandleStart can not get bot token : %v, err : %v", b.Token(), err)
		return
	}
	// 组装url
	companyDomain = "https://" + companyDomain + "/sso?token=" + userToken

	logx.Infof("companyUrl : \n %v", companyDomain)
	err = SendStartMenu(ctx, b, update, companyDomain)
	if err != nil {
		logx.Errorf("HandleStart error sending default message: %v", err)
	}
	return
}

// HandleDefault 处理默认消息
func HandleDefault(ctx context.Context, b *bot.Bot, update *models.Update, rpc *svc.RpcClient, botTokenModel model.BotTokenModel) {
	if update == nil || update.Message == nil {
		logx.Errorf("HandleDefault: update or update.Message is nil")
		return
	}

	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.Errorf("HandleDefault Error marshalling message to JSON: %v", err)
	} else {
		logx.Infof("HandleDefault Received message: %s\n", messageJSON)
	}

	userToken, companyDomain, err := userRegisterAndLogin(ctx, b, update, rpc, botTokenModel)
	if companyDomain == "" || err != nil {
		logx.Errorf("HandleDefault can not get bot token : %v, err : %v", b.Token(), err)
		return
	}
	companyDomain = "https://" + companyDomain + "/sso?token=" + userToken

	logx.Infof("companyUrl :\n %v", companyDomain)
	err = DefaultMenu(ctx, b, update, companyDomain)
	if err != nil {
		logx.Errorf("HandleDefault error sending default message: %v", err)
	}
	return
}

func getCompanyID(ctx context.Context, b *bot.Bot, botTokenModel model.BotTokenModel) int64 {
	botToken := b.Token()

	// todo 从内存加载(循环依赖)
	businesses, err := botTokenModel.FindByToken(ctx, botToken)
	if err != nil {
		return 0
	}

	return businesses.CompanyID
}

func userRegisterAndLogin(ctx context.Context, b *bot.Bot, update *models.Update, rpc *svc.RpcClient, botTokenModel model.BotTokenModel) (string, string, error) {
	companyId := getCompanyID(ctx, b, botTokenModel)
	if companyId == 0 {
		logx.Errorf("getBusinessID error bot token: %s", b.Token())
		return "", "", nil
	}

	apiResp, err := users.NewUsersClient(rpc.UsersCli.Conn()).OneClickLogin(ctx, &users.OneClickLoginRequest{
		Account:   "tg-" + strconv.FormatInt(update.Message.Chat.ID, 10),
		CompanyId: companyId,
		Platform:  "tg",
		IsClient:  true,
	})
	if err != nil {
		logx.Errorf("oneClickLogin error: %v", err)
		return "", "", err
	}

	sysApiResp, err := system.NewSystemClient(rpc.SysCli.Conn()).ListSysLinkSettings(ctx, &system.ListSysLinkSettingsRequest{
		CompanyId: companyId,
		LoginType: int32(users.UserType_UserTypeMember),
	})

	userToken := apiResp.Token
	if userToken == "" {
		logx.Errorf("token is nil")
		return "", "", nil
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
