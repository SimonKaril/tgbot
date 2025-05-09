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
func SendStartMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, i18nBundle *i18n.Bundle,
	dBOperator *db.DBOperator, companyId int64, botInfo *model.TgBotToken, companyUrls []string, langCode string) error {
	// 获取公司主菜单
	menus, err := dBOperator.TgBotMenusDao.FindByCompanyIDAndParentId(ctx, companyId, 0)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to get menus: %v", err)
		return err
	}

	// 没有菜单或菜单为空返回空
	if menus == nil || len(*menus) == 0 {
		return nil
	}

	// 按照菜单类型进行分组
	backMenus := make([]model.TgBotMenu, 0)
	// 收集所有菜单的ID，用于批量获取菜单内容
	menuIds := make([]int64, 0)

	for _, menu := range *menus {
		// 只处理启用的菜单
		if menu.Enabled != base.Switch_On {
			continue
		}

		backMenus = append(backMenus, menu)
		menuIds = append(menuIds, menu.ID)
	}

	// 批量获取菜单内容
	var menuContents *[]model.TgBotMenuContent
	if len(menuIds) > 0 {
		menuContents, err = dBOperator.TgBotMenuContentsDao.FindByMenuIDs(ctx, menuIds)
		if err != nil {
			logx.WithContext(ctx).Errorf("SendStartMenu failed to get menu contents: %v", err)
			return err
		}
	}

	// 构建菜单内容映射
	menuContentMap := make(map[int64]model.TgBotMenuContent)
	if menuContents != nil {
		for _, content := range *menuContents {
			menuContentMap[content.MenuID] = content
		}
	}

	// 创建键盘按钮，根据SortOrder组织按钮行
	rows := make(map[int32][]models.KeyboardButton)
	maxRow := int32(0)

	// 处理菜单
	for _, menu := range backMenus {
		rows[menu.SortOrder] = append(rows[menu.SortOrder], models.KeyboardButton{
			Text: menu.Name,
		})
		if menu.SortOrder > maxRow {
			maxRow = menu.SortOrder
		}
	}

	err = sendReplyKeyboard(ctx, b, tgUpdate, i18nBundle, botInfo, rows, maxRow, langCode)
	if err != nil {
		return err
	}

	// 关闭的话不需要发主菜单
	if botInfo.MainMenuSwitch == base.Switch_Off {
		return nil
	}

	return sendInlineButtons(ctx, b, tgUpdate, i18nBundle, backMenus, menuContentMap, maxRow, companyUrls, companyId, langCode)
}

func sendReplyKeyboard(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, i18nBundle *i18n.Bundle,
	botInfo *model.TgBotToken, rows map[int32][]models.KeyboardButton, maxRow int32, langCode string) error {
	// 转换为Telegram需要的格式
	buttons := make([][]models.KeyboardButton, 0)
	for i := int32(1); i <= maxRow; i++ {
		if rowButtons, exists := rows[i]; exists && len(rowButtons) > 0 {
			buttons = append(buttons, rowButtons)
		}
	}

	// 发送欢迎消息(兜底)
	welcomeText := i18n.NewLocalizer(i18nBundle, langCode).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.WelcomeText,
	})
	for _, content := range botInfo.WelcomeContent {
		langType := content.LangType
		if langType == "eg" {
			langType = "en"
		}
		if langType == langCode {
			if content.Text != "" {
				welcomeText = content.Text
			}
			break
		}
	}

	// 发送普通按钮
	if len(buttons) > 0 {
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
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
	return nil
}

// 发送内联按钮
func sendInlineButtons(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, i18nBundle *i18n.Bundle, backMenus []model.TgBotMenu,
	menuContentMap map[int64]model.TgBotMenuContent, maxRow int32, companyUrls []string, companyId int64, langCode string) error {
	// 创建内联键盘按钮，根据菜单类型处理
	inlineButtons := make([][]models.InlineKeyboardButton, 0)

	// 按照SortOrder组织行
	inlineRows := make(map[int32][]models.InlineKeyboardButton)

	for _, menu := range backMenus {
		var inlineButton models.InlineKeyboardButton

		switch menu.Type {
		case base.MenuTypeInformation:
			// 信息类型菜单使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         menu.Name,
				CallbackData: menu.Name,
			}
		case base.MenuTypeSubMenu:
			// 子菜单类型也使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         menu.Name,
				CallbackData: menu.Name,
			}
		case base.MenuTypeWebLink:
			// 网页链接类型，设置WebApp URL
			if content, exists := menuContentMap[menu.ID]; exists && len(content.Content) > 0 {
				// 查找对应语言的URL
				var url string
				for _, c := range content.Content {
					//if c.LangType == langCode {
					//	url = c.Url
					//	break
					//}
					if c.Url != "" {
						url = c.Url
						break
					}
				}

				if url != "" {
					for _, companyDomain := range companyUrls {
						if ("https://" + companyDomain) == url {
							url = HashUrl(tgUpdate.UserId, companyId, tgUpdate.UserName, tgUpdate.FirstName,
								tgUpdate.LastName, tgUpdate.LangCode, tgUpdate.InitLangCode, companyDomain)
							break
						}
					}
					logx.WithContext(ctx).Infof("SendStartMenu url(%s) companyUrls(%+v)", url, companyUrls)
					inlineButton = models.InlineKeyboardButton{
						Text:   menu.Name,
						WebApp: &models.WebAppInfo{URL: url},
					}
				} else {
					// 如果没有URL，退回到使用回调数据
					inlineButton = models.InlineKeyboardButton{
						Text:         menu.Name,
						CallbackData: menu.Name,
					}
				}
			} else {
				// 没有找到内容，使用回调数据
				inlineButton = models.InlineKeyboardButton{
					Text:         menu.Name,
					CallbackData: menu.Name,
				}
			}
		default:
			// 默认情况使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         menu.Name,
				CallbackData: menu.Name,
			}
		}

		inlineRows[menu.SortOrder] = append(inlineRows[menu.SortOrder], inlineButton)
	}

	// 转换为Telegram需要的格式
	for i := int32(1); i <= maxRow; i++ {
		if rowButtons, exists := inlineRows[i]; exists && len(rowButtons) > 0 {
			inlineButtons = append(inlineButtons, rowButtons)
		}
	}

	// 发送内联键盘按钮
	if len(inlineButtons) > 0 {
		selectText := i18n.NewLocalizer(i18nBundle, langCode).MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.SelectAnOption,
		})
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   selectText,
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: inlineButtons,
			},
		})
		if err != nil {
			logx.WithContext(ctx).Errorf("SendStartMenu failed to send inline message(%v) langCode(%+v) selectText(%+v) inlineButtons(%+v)",
				err, langCode, selectText, inlineButtons)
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
	return nil
}
