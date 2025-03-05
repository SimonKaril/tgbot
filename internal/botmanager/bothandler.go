package botmanager

import (
	"context"
	"encoding/json"
	"strconv"

	"git.168tzi.com/cash/common/httpClient"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/tidwall/gjson"
	"github.com/zeromicro/go-zero/core/logx"
)

// BotHandler 处理Bot的消息
type BotHandler struct {
	token         string
	botTokenModel model.BotTokenModel
	config        config.Config
}

// NewBotHandler 创建一个新的BotHandler
func NewBotHandler(token string, botTokenModel model.BotTokenModel, config config.Config) *BotHandler {
	return &BotHandler{
		token:         token,
		botTokenModel: botTokenModel,
		config:        config,
	}
}

// HandleStart 处理/start命令
func (h *BotHandler) HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		logx.Errorf("HandleStart error marshalling message to JSON: %v", err)
		return
	} else {
		logx.Infof("HandleStart Received message: %s\n", messageJSON)
	}

	userToken, companyDomain, err := h.userRegisterAndLogin(ctx, b, update)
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
func (h *BotHandler) HandleDefault(ctx context.Context, b *bot.Bot, update *models.Update) {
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

	userToken, companyDomain, err := h.userRegisterAndLogin(ctx, b, update)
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

func (h *BotHandler) getCompanyID(ctx context.Context, b *bot.Bot) string {
	if h.botTokenModel == nil {
		return ""
	}
	botToken := b.Token()

	// todo 从内存加载(循环依赖)
	businesses, err := h.botTokenModel.FindByToken(ctx, botToken)
	if err != nil {
		return ""
	}

	return strconv.FormatInt(businesses.CompanyID, 10)
}

func (h *BotHandler) userRegisterAndLogin(ctx context.Context, b *bot.Bot, update *models.Update) (string, string, error) {
	companyId := h.getCompanyID(ctx, b)
	if companyId == "" {
		logx.Errorf("getBusinessID error bot token: %s", b.Token())
		return "", "", nil
	}
	httpCli := httpClient.NewHttp()

	url := h.config.GateWay.Url + "tgbot/v1/tg_open_game"
	data := map[string]string{
		"CompanyId": companyId,
		"Account":   "tg-" + strconv.FormatInt(update.Message.Chat.ID, 10),
	}
	// http请求
	apiResp, code, err := httpCli.PostJson(url, nil, data)
	if code != svcErr.Success || err != nil {
		logx.Errorf("Failed to send default message: %v", err)
		return "", "", err
	}

	userToken := gjson.GetBytes(apiResp, "data.token").String()
	if userToken == "" {
		logx.Errorf("token is nil")
		return "", "", nil
	}
	companyUrl := gjson.GetBytes(apiResp, "data.companyUrl").String()
	if companyUrl == "" {
		return "", "", nil
	}
	return userToken, companyUrl, nil
}
