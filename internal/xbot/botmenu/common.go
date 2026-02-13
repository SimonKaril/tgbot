package botmenu

import (
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func getVipLevelNotFound(i18nBundle *i18n.Bundle, userLang string) string {
	return i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.VipLevelNotFound,
	})
}
