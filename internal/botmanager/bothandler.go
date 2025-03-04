package botmanager

import (
	"context"
	"encoding/json"
	"git.168tzi.com/cash/common/httpClient"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/tidwall/gjson"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"log"
	"strconv"
)

// BotHandler 处理Bot的消息
type BotHandler struct {
	token         string
	redisClient   *redis.Redis
	botTokenModel model.BotTokenModel
	config        config.Config
}

// NewBotHandler 创建一个新的BotHandler
func NewBotHandler(token string, redisClient *redis.Redis, botTokenModel model.BotTokenModel, config config.Config) *BotHandler {
	return &BotHandler{
		token:         token,
		redisClient:   redisClient,
		botTokenModel: botTokenModel,
		config:        config,
	}
}

// HandleStart 处理/start命令
func (h *BotHandler) HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	botJson, err := json.Marshal(b.ID())
	if err != nil {
		log.Printf("Error marshalling message to JSON: %v", err)
	} else {
		log.Printf("botJson Received message: %s\n", botJson)
	}
	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		log.Printf("Error marshalling message to JSON: %v", err)
	} else {
		log.Printf("handleStart Received message: %s\n", messageJSON)
	}

	userToken, companyUrl := h.userRegisterAndLogin(ctx, b, update)
	if companyUrl == "" {
		companyUrl = "https://kgvnn.com/"
	}

	companyUrl = "https://" + companyUrl + "/sso?token=" + userToken

	println("\nuserToken \n", userToken)
	println("\ncompanyUrl \n", companyUrl)

	buttons := [][]models.KeyboardButton{
		{{Text: "open game"}},
	}

	inlineButtons := [][]models.InlineKeyboardButton{
		{{Text: "open game", WebApp: &models.WebAppInfo{URL: companyUrl}}},
	}

	// 发送输入框下方自定义键盘
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "欢迎使用TG_bot！",
		ReplyMarkup: &models.ReplyKeyboardMarkup{
			Keyboard:        buttons,
			ResizeKeyboard:  true,
			OneTimeKeyboard: false,
		},
	})
	if err != nil {
		return
	}

	// 发送欢迎消息和内联键盘
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "请选择一个选项：",
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: inlineButtons,
		},
	})
	if err != nil {
		return
	}
}

func (h *BotHandler) getBusinessID(ctx context.Context, b *bot.Bot, update *models.Update) string {
	// 根据bot token获取商家信息
	if h.botTokenModel == nil {
		return ""
	}
	// 获取bot token
	botToken := b.Token() // 使用Token()方法获取bot token字符串

	businesses, err := h.botTokenModel.FindByToken(ctx, botToken)
	if err != nil {
		return ""
	}

	return "tg-" + strconv.FormatInt(businesses.CompanyID, 10)
}

func (h *BotHandler) userRegisterAndLogin(ctx context.Context, b *bot.Bot, update *models.Update) (string, string) {
	companyId := h.getBusinessID(ctx, b, update)
	if companyId == "" {
		log.Printf("getBusinessID error bot token: %s", b.Token())
		return "", ""
	}
	httpCli := httpClient.NewHttp()

	url := h.config.GateWay.Domain + "/tgbot/v1/tg_open_game"
	data := map[string]string{
		"CompanyId": companyId,
		"UserId":    "tg-" + strconv.FormatInt(update.Message.Chat.ID, 10),
	}
	// http请求
	apiResp, code, err := httpCli.PostJson(url, nil, data)
	if code != svcErr.Success || err != nil {
		logx.Errorf("Failed to send default message: %v", err)
		return "", ""
	}

	userToken := gjson.GetBytes(apiResp, "data.token").String()
	if userToken == "" {
		logx.Errorf("token is nil")
		return "", ""
	}
	companyUrl := gjson.GetBytes(apiResp, "data.companyUrl").String()
	if companyUrl == "" {
		return "", ""
	}
	return userToken, companyUrl
}

// HandleDefault 处理默认消息
func (h *BotHandler) HandleDefault(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update == nil || update.Message == nil {
		log.Printf("handleMenuSelection: update or update.Message is nil")
		return
	}

	botJson, err := json.Marshal(b.ID())
	if err != nil {
		log.Printf("Error marshalling message to JSON: %v", err)
	} else {
		log.Printf("botJson Received message: %s\n", botJson)
	}

	messageJSON, err := json.Marshal(update.Message)
	if err != nil {
		log.Printf("Error marshalling message to JSON: %v", err)
	} else {
		log.Printf("handleMenuSelection Received message: %s\n", messageJSON)
	}

	userToken, companyUrl := h.userRegisterAndLogin(ctx, b, update)
	if companyUrl == "" {
		companyUrl = "https://kgvnn.com/"
	}

	companyUrl = "https://" + companyUrl + "/sso?token=" + userToken

	println("\nuserToken \n", userToken)
	println("\ncompanyUrl \n", companyUrl)

	switch update.Message.Text {
	case "open game":
		buttons := [][]models.InlineKeyboardButton{
			{{Text: "进入游戏", WebApp: &models.WebAppInfo{URL: companyUrl}}},
		}
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "请点击进入游戏：",
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			},
		})
		if err != nil {
			logx.Errorf("Failed to send default message: %v", err)
		}
	}
}
