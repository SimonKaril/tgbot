package botmenu

import (
	"context"
	"strings"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/cacheSync"
)

// BotDefLang 返回 Bot 后台配置的默认语言（充值/提现等固定文案统一使用）。
func BotDefLang(ctx context.Context, menuCacheSync *cacheSync.MenuCacheSync, token string) string {
	if menuCacheSync == nil || strings.TrimSpace(token) == "" {
		return base.TgBotDefaultLangEN
	}
	botInfo, err := menuCacheSync.GetBotInfoByToken(ctx, token)
	if err != nil || botInfo == nil || strings.TrimSpace(botInfo.DefLang) == "" {
		return base.TgBotDefaultLangEN
	}
	return base.CorrectLangType(botInfo.DefLang)
}
