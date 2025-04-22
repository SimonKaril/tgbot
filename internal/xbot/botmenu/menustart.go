package botmenu

import (
	"context"

	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"github.com/nicksnyder/go-i18n/v2/i18n"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// 处理菜单按钮消息
func SendStartMenu(ctx context.Context, b *bot.Bot, update *models.Update, i18nBundle *i18n.Bundle, userLang string, dBOperator *db.DBOperator, companyId int64) error {
	// 获取公司主菜单
	menus, err := dBOperator.TgBotMenusDao.FindByCompanyIDAndParentId(ctx, companyId, 0)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to get menus: %v", err)
		return err
	}

	// 没有菜单或菜单为空则返回默认菜单
	if menus == nil || len(*menus) == 0 {
		return sendDefaultMenu(ctx, b, update, i18nBundle, userLang)
	}

	// 按照菜单类型进行分组
	infoMenus := make([]model.TgBotMenu, 0)
	subMenus := make([]model.TgBotMenu, 0)
	webLinkMenus := make([]model.TgBotMenu, 0)

	// 获取菜单内容
	menuIds := make([]int64, 0)

	for _, menu := range *menus {
		// 只处理启用的菜单
		if menu.Enabled != base.Switch_On {
			continue
		}

		switch menu.Type {
		case base.MenuTypeInformation:
			infoMenus = append(infoMenus, menu)
		case base.MenuTypeSubMenu:
			subMenus = append(subMenus, menu)
		case base.MenuTypeWebLink:
			webLinkMenus = append(webLinkMenus, menu)
		}
		// 子菜单需要在菜单表获取，此处只需要主菜单
		if menu.Type != base.MenuTypeSubMenu {
			menuIds = append(menuIds, menu.ID)
		}
	}

	menuContents, err := dBOperator.TgBotMenuContentsDao.FindByMenuIDs(ctx, menuIds)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to get menu contents: %v", err)
		return err
	}

	// 创建键盘按钮，根据SortOrder组织按钮行
	rows := make(map[int32][]models.KeyboardButton)
	maxRow := int32(0)

	// 为信息和子菜单类型创建普通按钮
	if len(infoMenus) > 0 || len(subMenus) > 0 {
		// 处理信息类型菜单
		for _, menu := range infoMenus {
			rows[menu.SortOrder] = append(rows[menu.SortOrder], models.KeyboardButton{
				Text: menu.Name,
			})
			if menu.SortOrder > maxRow {
				maxRow = menu.SortOrder
			}
		}

		// 处理子菜单类型
		for _, menu := range subMenus {
			rows[menu.SortOrder] = append(rows[menu.SortOrder], models.KeyboardButton{
				Text: menu.Name,
			})
			if menu.SortOrder > maxRow {
				maxRow = menu.SortOrder
			}
		}
	}

	// 转换为Telegram需要的格式
	buttons := make([][]models.KeyboardButton, 0)
	for i := int32(1); i <= maxRow; i++ {
		if rowButtons, exists := rows[i]; exists && len(rowButtons) > 0 {
			buttons = append(buttons, rowButtons)
		}
	}

	// 创建内联键盘按钮（用于网页链接类型）
	inlineRows := make(map[int32][]models.InlineKeyboardButton)
	inlineMaxRow := int32(0)

	// 为网页链接类型创建内联按钮
	if len(webLinkMenus) > 0 {
		for _, menu := range webLinkMenus {
			// 查找此菜单对应的内容
			var menuContent *model.TgBotMenuContent
			for _, content := range *menuContents {
				if content.MenuID == menu.ID {
					menuContent = &content
					break
				}
			}

			// 如果找到内容并且有URL
			if menuContent != nil && len(menuContent.Content) > 0 {
				// 优先使用用户语言的内容，如果没有则使用第一个
				var url string
				for _, content := range menuContent.Content {
					if content.LangType == userLang {
						url = content.Url
						break
					}
				}

				// 如果没有找到用户语言的内容，使用第一个
				if url == "" && len(menuContent.Content) > 0 {
					url = menuContent.Content[0].Url
				}

				if url != "" {
					inlineRows[menu.SortOrder] = append(inlineRows[menu.SortOrder], models.InlineKeyboardButton{
						Text:   menu.Name,
						WebApp: &models.WebAppInfo{URL: url},
					})
					if menu.SortOrder > inlineMaxRow {
						inlineMaxRow = menu.SortOrder
					}
				}
			}
		}
	}

	// 转换为Telegram需要的格式
	inlineButtons := make([][]models.InlineKeyboardButton, 0)
	for i := int32(1); i <= inlineMaxRow; i++ {
		if rowButtons, exists := inlineRows[i]; exists && len(rowButtons) > 0 {
			inlineButtons = append(inlineButtons, rowButtons)
		}
	}

	// 发送欢迎消息
	welcomeText := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.WelcomeText,
	})

	// 发送普通按钮
	if len(buttons) > 0 {
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   welcomeText,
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
	}

	// 发送内联键盘按钮
	if len(inlineButtons) > 0 {
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "请选择一个选项：",
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: inlineButtons,
			},
		})
		if err != nil {
			logx.WithContext(ctx).Errorf("SendStartMenu failed to send inline message: %v", err)
			return err
		}
	}

	return nil
}

// 发送默认菜单
func sendDefaultMenu(ctx context.Context, b *bot.Bot, update *models.Update, i18nBundle *i18n.Bundle, userLang string) error {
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
		Text:   welcomeText,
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
