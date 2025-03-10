package botmenu

import (
	"context"

	"github.com/nicksnyder/go-i18n/v2/i18n"

	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// 动态查找消息文本对应的 i18n key
func GetI18nKeyFromTextDynamic(ctx context.Context, text string, i18nBundle *i18n.Bundle) string {
	// todo 需优化
	possibleKeys := []string{
		base.StartMenuButtonOpenGame,
		base.WelcomeText,
	}

	// 获取所有支持的语言
	languages := []string{"zh", "en", "vi"}

	// 遍历所有可能的 key 和语言
	for _, key := range possibleKeys {
		for _, lang := range languages {
			// 获取当前 key 和语言对应的本地化文本
			localizer := i18n.NewLocalizer(i18nBundle, lang)
			localizedText, err := localizer.Localize(&i18n.LocalizeConfig{
				MessageID: key,
			})
			if err != nil {
				logx.WithContext(ctx).Errorf("GetI18nKeyFromTextDynamic failed to localize text for key %s and language %s: %v", key, lang, err)
				continue
			}

			if localizedText == text {
				return key
			}
		}
	}

	return ""
}

func DefaultMenu(ctx context.Context, b *bot.Bot, update *models.Update, companyDomain string, i18nBundle *i18n.Bundle) error {
	logx.WithContext(ctx).Debugf("DefaultMenu token: %s, update: %v, companyDomain: %s", b.Token(), update, companyDomain)

	// 获取消息文本对应的 i18n key
	i18nKey := GetI18nKeyFromTextDynamic(ctx, update.Message.Text, i18nBundle)
	if i18nKey == "" {
		// 没找到不处理
		return nil
	}
	userLang := update.Message.From.LanguageCode
	if userLang == "zh-hans" {
		userLang = "zh"
	}

	// 如果找到了对应的 key，则使用该 key 进行处理
	switch i18nKey {
	case base.StartMenuButtonOpenGame:
		buttonText := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.StartMenuButtonOpenGame,
		})
		clickOpenGameText := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.ClickOpenGame,
		})
		buttons := [][]models.InlineKeyboardButton{
			{{Text: buttonText, WebApp: &models.WebAppInfo{URL: companyDomain}}},
		}

		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   clickOpenGameText,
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
