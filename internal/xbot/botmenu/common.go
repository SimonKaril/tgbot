package botmenu

import (
	"regexp"
	"strings"
	"unicode/utf16"

	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot/models"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func getVipLevelNotFound(i18nBundle *i18n.Bundle, userLang string) string {
	return i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.VipLevelNotFound,
	})
}

// makeStartLinkCopyable 会在文本中检测是否存在带 ?start= 的 t.me 链接。
// 找到后会在原地将链接设置为代码块（code entity），便于用户长按复制。
// 返回值中的 entities 需要配合 SendMessageParams.Entities 一起使用。
func makeStartLinkCopyable(text string) (string, []models.MessageEntity) {
	re := regexp.MustCompile(`https://t\.me/\S+\?start=\S+`)
	// 找到所有匹配的链接在字符串中的索引位置
	matches := re.FindAllStringIndex(text, -1)

	if len(matches) == 0 {
		return text, nil
	}

	var entities []models.MessageEntity

	for _, match := range matches {
		startIdx := match[0]
		endIdx := match[1]

		// 提取链接文本并清理末尾可能的标点符号
		link := text[startIdx:endIdx]
		cleanLink := strings.TrimRight(link, ".,;:!?)']\"”’>")
		cleanEndIdx := startIdx + len(cleanLink)

		// 计算 UTF-16 下的起始位置和长度
		utf16Offset := utf16TextLen(text[:startIdx])
		utf16Length := utf16TextLen(text[startIdx:cleanEndIdx])

		entities = append(entities, models.MessageEntity{
			Type:   models.MessageEntityTypeCode,
			Offset: utf16Offset,
			Length: utf16Length,
		})
	}

	return text, entities
}

// extractStartLinks 从文本中提取所有包含 ?start= 参数的 https://t.me 链接，并做去重与简单尾部标点清理。
func extractStartLinks(text string) []string {
	re := regexp.MustCompile(`https://t\.me/\S+\?start=\S+`)
	matches := re.FindAllString(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		link := strings.TrimRight(m, ".,;:!?)']\"”’>")
		if link == "" {
			continue
		}
		if _, ok := seen[link]; ok {
			continue
		}
		seen[link] = struct{}{}
		out = append(out, link)
	}
	return out
}

// utf16TextLen 返回字符串按 UTF-16 code unit 计算的长度。
// Telegram MessageEntity 的 Offset/Length 使用 UTF-16 code unit，因此不能直接用 len(s)。
func utf16TextLen(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}
