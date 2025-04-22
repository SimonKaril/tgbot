package botmenu

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"text/template"

	"git.168tzi.com/cash/tgbot/internal/dao/db"

	"github.com/nicksnyder/go-i18n/v2/i18n"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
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

// DefaultMenu 处理用户发送的消息，实现菜单功能
func DefaultMenu(ctx context.Context, b *bot.Bot, update *models.Update, companyDomain string, i18nBundle *i18n.Bundle, userLang string, companyId int64, dBOperator *db.DBOperator) error {
	logx.WithContext(ctx).Debugf("DefaultMenu token: %s, update: %v, companyDomain: %s", b.Token(), update, companyDomain)

	// 检查消息是否为空
	if update.Message == nil || update.Message.Text == "" {
		return nil
	}

	// 获取用户输入的文本
	userText := update.Message.Text

	// 根据公司ID获取该公司配置的所有菜单
	menus, err := dBOperator.TgBotMenusDao.FindByCompanyID(ctx, companyId)
	if err != nil {
		logx.WithContext(ctx).Errorf("DefaultMenu failed to get menus: %v", err)
		return err
	}

	if menus == nil || len(*menus) == 0 {
		// 没有找到菜单，不处理
		return nil
	}

	// 将用户输入的文本与菜单名称进行匹配
	var matchedMenu *model.TgBotMenu
	for _, menu := range *menus {
		// 只处理启用状态的菜单
		if menu.Enabled != base.Switch_On {
			continue
		}

		// 完全匹配菜单名称
		if menu.Name == userText {
			matchedMenu = &menu
			break
		}
	}

	// 没有找到匹配的菜单则不处理
	if matchedMenu == nil {
		// 没有找到匹配的菜单，不处理
		return nil
	}

	// 不同的菜单类型需要不同的处理方式
	switch matchedMenu.Type {
	case base.MenuTypeInformation:
		// 信息类型菜单，获取并发送菜单内容
		return handleInformationMenu(ctx, b, update, userLang, dBOperator, matchedMenu)
	case base.MenuTypeSubMenu:
		// 子菜单类型，获取并发送子菜单
		return handleSubMenu(ctx, b, update, dBOperator, matchedMenu)
	case base.MenuTypeWebLink:
		// 网页链接类型，发送带有网页链接的按钮
		return handleWebLinkMenu(ctx, b, update, userLang, dBOperator, matchedMenu)
	default:
		return nil
	}
}

// 处理信息类型菜单
func handleInformationMenu(ctx context.Context, b *bot.Bot, update *models.Update, userLang string, dBOperator *db.DBOperator, menu *model.TgBotMenu) error {
	// 获取菜单内容
	menuContent, err := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleInformationMenu failed to get menu content: %v", err)
		return err
	}

	// 内容为空则返回提示信息
	if menuContent == nil || len(menuContent.Content) == 0 {
		// 没有内容，返回空信息
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "没有找到相关内容",
		})
		return err
	}

	logx.WithContext(ctx).Infof("handleInformationMenu: Menu ID: %d, Content Type: %d, Content Items: %d",
		menu.ID, menuContent.ContentType, len(menuContent.Content))

	// 遍历所有内容寻找用户语言对应的文本
	var text string
	var languageFound bool = false

	for _, content := range menuContent.Content {
		if content.LangType == userLang {
			text = content.Text
			languageFound = true
			logx.WithContext(ctx).Infof("handleInformationMenu: Found content for language: %s", userLang)
			break
		}
	}

	// todo
	// 如果没有找到用户语言的内容，使用第一个
	if !languageFound && len(menuContent.Content) > 0 {
		text = menuContent.Content[0].Text
		logx.WithContext(ctx).Infof("handleInformationMenu: User language %s not found, using default language: %s",
			userLang, menuContent.Content[0].LangType)
	}

	logx.WithContext(ctx).Infof("handleInformationMenu: Content type is 2 (function template), processing templates in text")
	// 处理模板中的功能标记 {{function_key}}
	text = processFunctionTemplate(ctx, text, update, dBOperator, menu.CompanyID)

	// 发送菜单内容给用户
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   text,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleInformationMenu failed to send message: %v", err)
		return err
	}

	return nil
}

// processFunctionTemplate 处理文本中的功能模板标记
// 将{{function_key}}替换为对应的功能返回值
func processFunctionTemplate(ctx context.Context, text string, update *models.Update, dBOperator *db.DBOperator, companyID int64) string {
	// 先尝试获取所有的功能类型，用于验证模板中的function_key是否存在
	functionTypes, err := dBOperator.TgBotFunctionTypeDao.FindAll(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("processFunctionTemplate failed to get function types: %v", err)
		return text // 获取失败则返回原文本
	}

	if len(functionTypes) == 0 {
		logx.WithContext(ctx).Errorf("processFunctionTemplate: No function types found in database")
		return text // 没有功能类型则返回原文本
	}

	// 创建功能键到功能类型的映射，方便查找
	functionMap := make(map[string]*model.TgBotFunctionType)
	for _, funcType := range functionTypes {
		functionMap[funcType.FunctionKey] = funcType
	}

	// 使用正则表达式查找所有的{{function_key}}模式
	re := regexp.MustCompile(`\{\{([^{}]+)\}\}`)
	matches := re.FindAllStringSubmatch(text, -1)

	// 如果没有找到任何模板标记，直接返回原文本
	if len(matches) == 0 {
		return text
	}

	// 收集所有有效的功能键
	validFunctionKeys := make(map[string]bool)
	for _, match := range matches {
		if len(match) >= 2 {
			functionKey := strings.TrimSpace(match[1])
			if _, ok := functionMap[functionKey]; ok {
				validFunctionKeys[functionKey] = true
			}
		}
	}

	// 如果没有有效的功能键，直接返回原文本
	if len(validFunctionKeys) == 0 {
		logx.WithContext(ctx).Errorf("processFunctionTemplate: No valid function keys found in text: %s", text)
		return text
	}

	// 记录找到的功能键
	//logx.WithContext(ctx).Infof("processFunctionTemplate: Found %d valid function keys in text", len(validFunctionKeys))
	//for key := range validFunctionKeys {
	//	logx.WithContext(ctx).Infof("processFunctionTemplate: Valid function key: %s", key)
	//}

	// 创建数据模型，包含所有可能的功能键的处理函数
	functionData := createFunctionData(ctx, update, dBOperator, companyID, functionMap)

	// 使用Go标准库的text/template处理模板
	tmpl, err := template.New("functionTemplate").Delims("{{", "}}").Parse(text)
	if err != nil {
		logx.WithContext(ctx).Errorf("processFunctionTemplate failed to parse template: %v", err)
		return text // 解析失败则返回原文本
	}

	// 使用buffer收集模板处理结果
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, functionData); err != nil {
		logx.WithContext(ctx).Errorf("processFunctionTemplate failed to execute template: %v", err)
		return text // 执行失败则返回原文本
	}

	processedText := buf.String()
	logx.WithContext(ctx).Debugf("processFunctionTemplate: original text: %s, processed text: %s", text, processedText)

	return processedText
}

// createFunctionData 创建模板数据，包含所有支持的功能函数
func createFunctionData(ctx context.Context, update *models.Update, dBOperator *db.DBOperator, companyID int64, functionMap map[string]*model.TgBotFunctionType) map[string]interface{} {
	// 创建数据模型
	data := make(map[string]interface{})

	// 记录当前正在处理的功能
	logx.WithContext(ctx).Infof("createFunctionData: Processing for companyID: %d, total function types: %d", companyID, len(functionMap))

	// 添加所有功能类型的处理函数
	for key, funcType := range functionMap {
		// 根据功能键的不同，实现不同的功能处理
		localKey := key
		localDesc := funcType.FunctionDescription

		logx.WithContext(ctx).Infof("createFunctionData: Registering function handler for key: %s", localKey)

		switch localKey {
		//case "getCompanyID":
		//	// 获取公司ID
		//	data[localKey] = func() string {
		//		result := fmt.Sprintf("%d", companyID)
		//		logx.WithContext(ctx).Infof("Function getCompanyID executed, returning: %s", result)
		//		return result
		//	}
		case base.FunctionKeyGetUserID:
			// 获取用户id
		case base.FunctionKeyGetUserAccount:
		case base.FunctionKeyGetDefaultCurrency:
		case base.FunctionKeyGetVipLevel:
		default:
			// 对于未知的功能键，返回功能描述作为默认值
			data[localKey] = func() string {
				logx.WithContext(ctx).Infof("Function %s executed, returning description: %s", localKey, localDesc)
				return localDesc
			}
		}
	}

	// 记录注册的功能数量
	logx.WithContext(ctx).Infof("createFunctionData: Registered %d function handlers", len(data))

	return data
}

// 处理子菜单类型
// 这类菜单会展示下一级菜单的所有选项供用户选择
func handleSubMenu(ctx context.Context, b *bot.Bot, update *models.Update, dBOperator *db.DBOperator, menu *model.TgBotMenu) error {
	// 获取子菜单
	// 根据公司ID和当前菜单ID获取所有子菜单
	subMenus, err := dBOperator.TgBotMenusDao.FindByCompanyIDAndParentId(ctx, menu.CompanyID, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleSubMenu failed to get sub menus: %v", err)
		return err
	}

	// 子菜单为空则返回提示信息
	if subMenus == nil || len(*subMenus) == 0 {
		// 没有子菜单，返回空信息
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "没有找到子菜单",
		})
		return err
	}

	// 创建键盘按钮，根据SortOrder组织按钮行
	rows := make(map[int32][]models.KeyboardButton)
	maxRow := int32(0)

	// 只处理启用状态的子菜单
	for _, subMenu := range *subMenus {
		if subMenu.Enabled != base.Switch_On {
			continue
		}

		// 将菜单添加到对应的行
		rows[subMenu.SortOrder] = append(rows[subMenu.SortOrder], models.KeyboardButton{
			Text: subMenu.Name,
		})
		// 记录最大行号，用于后续遍历
		if subMenu.SortOrder > maxRow {
			maxRow = subMenu.SortOrder
		}
	}

	// 转换为Telegram需要的格式
	buttons := make([][]models.KeyboardButton, 0)
	for i := int32(1); i <= maxRow; i++ {
		if rowButtons, exists := rows[i]; exists && len(rowButtons) > 0 {
			buttons = append(buttons, rowButtons)
		}
	}

	// 发送子菜单给用户
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "请选择一个选项：",
		ReplyMarkup: &models.ReplyKeyboardMarkup{
			Keyboard:        buttons,
			ResizeKeyboard:  true,
			OneTimeKeyboard: false,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleSubMenu failed to send message: %v", err)
		return err
	}

	return nil
}

// 处理网页链接类型菜单
func handleWebLinkMenu(ctx context.Context, b *bot.Bot, update *models.Update, userLang string, dBOperator *db.DBOperator, menu *model.TgBotMenu) error {
	// 从数据库获取该菜单ID对应的内容记录
	menuContent, err := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWebLinkMenu failed to get menu content: %v", err)
		return err
	}

	// 内容为空则返回提示信息
	if menuContent == nil || len(menuContent.Content) == 0 {
		// 没有内容，返回空信息
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "没有找到相关链接",
		})
		return err
	}

	// 优先使用用户语言的内容，如果没有则使用第一个
	// 遍历所有内容寻找用户语言对应的URL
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

	// 发送带有网页链接的按钮给用户
	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "请点击下方按钮：",
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: menu.Name, WebApp: &models.WebAppInfo{URL: url}}},
			},
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWebLinkMenu failed to send message: %v", err)
		return err
	}

	return nil
}
