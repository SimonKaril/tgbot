package botmanager

import (
	"context"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

func DefaultMenu(ctx context.Context, b *bot.Bot, update *models.Update, companyDomain string) error {
	switch update.Message.Text {
	case base.StartMenuButtonOpenGame:
		buttons := [][]models.InlineKeyboardButton{
			{{Text: "进入游戏", WebApp: &models.WebAppInfo{URL: companyDomain}}},
		}
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "请点击进入游戏：",
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			},
		})
		if err != nil {
			logx.Errorf("DefaultMenu failed to send default message: %v", err)
			return err
		}
	}
	return nil
}
