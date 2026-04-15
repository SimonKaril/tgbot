package botmenu

import (
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type SendMessageParams struct {
	b               *bot.Bot
	tgUpdate        *base.TgUpdateStruct
	botInfo         *model.TgBotToken
	inlineButtons   [][]models.InlineKeyboardButton
	langCode        string
	welcomeText     string
	welcomeImageUrl string
}
