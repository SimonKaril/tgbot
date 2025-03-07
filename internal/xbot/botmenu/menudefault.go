package botmenu

import (
	"context"

	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

func DefaultMenu(ctx context.Context, b *bot.Bot, update *models.Update, companyDomain string) error {

	logx.WithContext(ctx).Debugf("DefaultMenu token: %s, update: %v, companyDomain: %s", b.Token(), update, companyDomain)

	switch update.Message.Text {

	case base.StartMenuButtonOpenGame:

		buttons := [][]models.InlineKeyboardButton{
			// todo: multi-language support
			{{Text: "进入游戏", WebApp: &models.WebAppInfo{URL: companyDomain}}},
		}

		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			// todo: multi-language support
			Text: "请点击进入游戏：",
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: buttons,
			},
		})
		if err != nil {
			logx.WithContext(ctx).Errorf("DefaultMenu failed to send default message: %v", err)
			return err
		}
	}
	return nil
}
