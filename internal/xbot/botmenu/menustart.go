package botmenu

import (
	"context"
	"github.com/nicksnyder/go-i18n/v2/i18n"

	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// 处理菜单按钮消息
func SendStartMenu(ctx context.Context, b *bot.Bot, update *models.Update, companyDomain string, i18nBundle *i18n.Bundle) error {
	logx.WithContext(ctx).Debugf("SendStartMenu token: %s, update: %v, companyDomain: %s", b.Token(), update, companyDomain)

	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}

	buttonText := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.StartMenuButtonOpenGame,
	})

	welcomeText := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.WelcomeText,
	})

	buttons := [][]models.KeyboardButton{
		{{Text: buttonText}},
	}

	//inlineButtons := [][]models.InlineKeyboardButton{
	//	{{Text: base.StartMenuButtonOpenGame, WebApp: &models.WebAppInfo{URL: companyDomain}}},
	//}

	// 发送输入框下方自定义键盘
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		// todo: multi-language support
		Text: welcomeText,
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
	//_, err = b.SendMessage(ctx, &bot.SendMessageParams{
	//	ChatID: update.Message.Chat.ID,
	//	// todo: multi-language support
	//	Text: "请选择一个选项：",
	//	ReplyMarkup: &models.InlineKeyboardMarkup{
	//		InlineKeyboard: inlineButtons,
	//	},
	//})
	//if err != nil {
	//	logx.WithContext(ctx).Errorf("SendStartMenu failed to send inline message: %v", err)
	//	return err
	//}
	return nil
}
