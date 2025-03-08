package botmenu

import (
	"context"

	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// 处理菜单按钮消息
func SendStartMenu(ctx context.Context, b *bot.Bot, update *models.Update, companyDomain string) error {

	logx.WithContext(ctx).Debugf("SendStartMenu token: %s, update: %v, companyDomain: %s", b.Token(), update, companyDomain)

	buttons := [][]models.KeyboardButton{
		{{Text: base.StartMenuButtonOpenGame}},
	}

	inlineButtons := [][]models.InlineKeyboardButton{
		{{Text: base.StartMenuButtonOpenGame, WebApp: &models.WebAppInfo{URL: companyDomain}}},
	}

	// 发送输入框下方自定义键盘
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		// todo: multi-language support
		Text: "欢迎使用TG_bot！",
		ReplyMarkup: &models.ReplyKeyboardMarkup{
			Keyboard:        buttons,
			ResizeKeyboard:  true,
			OneTimeKeyboard: false,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to send buttons message: %v", err)
		return err
	}

	// 发送欢迎消息和内联键盘
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		// todo: multi-language support
		Text: "请选择一个选项：",
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: inlineButtons,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to send inline message: %v", err)
		return err
	}
	return nil
}
