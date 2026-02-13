package dto

import (
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/samber/lo"
)

func ParsePushContent2Rpc(content []*model.TgBotPushContent) []*tgbot.PushCategory {
	categoryMap := make(map[int32]*tgbot.PushCategory)
	for _, content := range content {
		if _, ok := categoryMap[content.Category]; !ok {
			categoryMap[content.Category] = &tgbot.PushCategory{
				Title:        content.CategoryName,
				Sort:         content.CategorySortOrder,
				CategoryType: content.Category,
			}
		}

		if len(categoryMap[content.Category].Contents) == 0 {
			categoryMap[content.Category].Contents = make([]*tgbot.PushContent, 0)
		}
		categoryMap[content.Category].Contents = append(categoryMap[content.Category].Contents, &tgbot.PushContent{
			Title:  content.Title,
			Status: content.Status,
			Sort:   content.TitleSortOrder,
		})
	}

	rpcCategories := lo.MapToSlice(categoryMap, func(key int32, value *tgbot.PushCategory) *tgbot.PushCategory {
		return value
	})

	return rpcCategories
}
