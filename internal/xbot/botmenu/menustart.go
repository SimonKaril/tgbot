package botmenu

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	netUrl "net/url"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/samber/lo"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// 处理菜单按钮消息
func SendStartMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, i18nBundle *i18n.Bundle,
	dBOperator *db.DBOperator, companyId, agentId int64, botInfo *model.TgBotToken, companyUrls []string, langCode string) error {
	// 获取公司主菜单
	menus, err := dBOperator.TgBotMenusDao.FindByCompanyIDAndAgentIDAndParentId(ctx, companyId, agentId, 0)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to get menus: %v", err)
		return err
	}

	err = savePushReceiver(ctx, dBOperator, b, tgUpdate)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu save push receiver err: %v", err)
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

	return sendInlineButtons(ctx, b, tgUpdate, i18nBundle, backMenus, menuContentMap, maxRow, companyUrls, companyId, agentId, langCode, botInfo)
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
		langType := base.CorrectLangType(content.LangType)
		if langType == langCode {
			if content.Text != "" {
				welcomeText = content.Text
			}
			break
		}
	}

	// 发送普通按钮
	if len(buttons) > 0 {
		params := &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   welcomeText,
			ReplyMarkup: &models.ReplyKeyboardMarkup{
				Keyboard:        buttons,
				ResizeKeyboard:  true,
				OneTimeKeyboard: false,
			},
		}
		_, err := b.SendMessage(ctx, params)
		if err != nil {
			logx.WithContext(ctx).Errorf("SendStartMenu failed to send buttons message: %v", err)
			return err
		}
		logx.WithContext(ctx).Infof("SendStartMenu send buttons message successfully, params(%+v)", params)
	}
	return nil
}

// 发送内联按钮
func sendInlineButtons(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, i18nBundle *i18n.Bundle, backMenus []model.TgBotMenu,
	menuContentMap map[int64]model.TgBotMenuContent, maxRow int32, companyUrls []string, companyId, agentId int64, langCode string, botInfo *model.TgBotToken) error {
	// 创建内联键盘按钮，根据菜单类型处理
	inlineButtons := make([][]models.InlineKeyboardButton, 0)

	// 按照SortOrder组织行
	inlineRows := make(map[int32][]models.InlineKeyboardButton)

	for _, menu := range backMenus {
		var inlineButton models.InlineKeyboardButton
		menusJSON, _ := json.Marshal(append(menu.Menus))
		callBackData, err := base.Encrypt(string(menusJSON), strconv.FormatInt(tgUpdate.UserChatId, 10))
		if err != nil {
			logx.WithContext(ctx).Errorf("SendStartMenu failed to encrypt menus(%v) menusJSON(%+v)", err, menusJSON)
			return err
		}
		switch menu.Type {
		case base.MenuTypeInformation:
			// 信息类型菜单使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         menu.Name,
				CallbackData: callBackData,
			}
		case base.MenuTypeSubMenu:
			// 子菜单类型也使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         menu.Name,
				CallbackData: callBackData,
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
					urlStrs := extractDomainByString(url)
					if len(urlStrs) > 0 {
						for _, companyDomain := range companyUrls {
							if companyDomain == urlStrs[0] {
								url = HashUrl(tgUpdate.UserId, companyId, agentId, tgUpdate.UserName, tgUpdate.FirstName,
									tgUpdate.LastName, tgUpdate.LangCode, tgUpdate.InitLangCode, companyDomain)
								direct := "/"
								// 将urlStrs除第一个值外的所有值用/拼接到url后面
								if len(urlStrs) > 1 {
									direct = strings.Join(urlStrs[1:], "/")
									direct = netUrl.QueryEscape(direct)
								}
								url = url + direct
								logx.WithContext(ctx).Infof("SendStartMenu result url(%s)", url)
								break
							}
						}
					}
					logx.WithContext(ctx).Infof("SendStartMenu url(%s) companyUrls(%+v)", url, companyUrls)
					if strings.HasPrefix(url, "https://t.me/") {
						inlineButton = models.InlineKeyboardButton{
							Text: menu.Name,
							URL:  url, // 内部链接
						}
					} else {
						inlineButton = models.InlineKeyboardButton{
							Text:   menu.Name,
							WebApp: &models.WebAppInfo{URL: url}, // 外部链接
						}
					}
				} else {
					// 如果没有URL，退回到使用回调数据
					inlineButton = models.InlineKeyboardButton{
						Text:         menu.Name,
						CallbackData: callBackData,
					}
				}
			} else {
				// 没有找到内容，使用回调数据
				inlineButton = models.InlineKeyboardButton{
					Text:         menu.Name,
					CallbackData: callBackData,
				}
			}
		default:
			// 默认情况使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         menu.Name,
				CallbackData: callBackData,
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

	// 发送欢迎消息
	welcomeText := i18n.NewLocalizer(i18nBundle, langCode).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.WelcomeText,
	})
	welcomeImageUrl := ""
	for _, content := range botInfo.WelcomeContent {
		langType := base.CorrectLangType(content.LangType)
		if langType == langCode {
			if content.Text != "" {
				welcomeText = content.Text
			}
			if content.ImageUrl != "" {
				welcomeImageUrl = content.ImageUrl
			}
			break
		}
	}

	if welcomeImageUrl == "" {
		return sendMessage(ctx, b, tgUpdate, botInfo, inlineButtons, langCode, welcomeText)
	}

	return sendMessageWithImage(ctx, b, tgUpdate, botInfo, inlineButtons, langCode, welcomeText, welcomeImageUrl)
}

func sendMessage(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, botInfo *model.TgBotToken, inlineButtons [][]models.InlineKeyboardButton, langCode string, welcomeText string) error {
	params := &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   welcomeText,
	}
	// 发送内联键盘按钮
	if len(inlineButtons) > 0 {
		if botInfo.MainMenuSwitch == base.Switch_On {
			params.ReplyMarkup = &models.InlineKeyboardMarkup{
				InlineKeyboard: inlineButtons,
			}
		}
	}
	_, err := b.SendMessage(ctx, params)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to send message: %v", err)
		return err
	}
	logx.WithContext(ctx).Infof("SendStartMenu send message successfully, params(%+v)", params)
	return nil
}

func sendMessageWithImage(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, botInfo *model.TgBotToken, inlineButtons [][]models.InlineKeyboardButton, langCode string, welcomeText string, welcomeImageUrl string) error {
	photoParams := &bot.SendPhotoParams{
		ChatID:  tgUpdate.UserChatId,
		Caption: welcomeText,
		Photo: &models.InputFileString{
			Data: welcomeImageUrl,
		},
	}
	// 发送内联键盘按钮
	if len(inlineButtons) > 0 {
		if botInfo.MainMenuSwitch == base.Switch_On {
			photoParams.ReplyMarkup = &models.InlineKeyboardMarkup{
				InlineKeyboard: inlineButtons,
			}
		}
	}
	_, err := b.SendPhoto(ctx, photoParams)
	if err != nil {
		logx.WithContext(ctx).Errorf("SendStartMenu failed to send photo message: %v", err)
		return err
	}
	logx.WithContext(ctx).Infof("SendStartMenu send photo message successfully, params(%+v)", photoParams)

	return nil
}

// 判断机器人类型，如果机器人类型是推送，则保存推送接收者
func savePushReceiver(ctx context.Context, dBOperator *db.DBOperator, b *bot.Bot, tgUpdate *base.TgUpdateStruct) error {
	token := b.Token()
	if token == "" {
		logx.WithContext(ctx).Infof("SavePushReceiver token is empty")
		return errors.New("token is empty")
	}

	botInfo, err := dBOperator.TgBotTokensDao.FindByToken(ctx, token)
	if err != nil {
		logx.WithContext(ctx).Infof("SavePushReceiver find by token err, token(%s), err(%+v)", token, err)
		return err
	}
	if botInfo == nil {
		logx.WithContext(ctx).Infof("SavePushReceiver bot info not found, token(%s)", token)
		return errors.New("bot info not found")
	}
	if botInfo.BotType != model.BotTypePush {
		logx.WithContext(ctx).Infof("SavePushReceiver bot type is not push, botInfo(%+v)", botInfo)
		return nil
	}

	pushExtra, err := dBOperator.TgBotPushExtraDao.FindByBotID(ctx, botInfo.ID)
	if err != nil {
		logx.WithContext(ctx).Infof("SavePushReceiver find by bot id err, botId(%d), err(%+v)", botInfo.ID, err)
		return err
	}
	if pushExtra == nil {
		logx.WithContext(ctx).Infof("SavePushReceiver push extra not found, botId(%d)", botInfo.ID)
		return errors.New("push extra not found")
	}

	currentName := "@" + tgUpdate.UserName
	if !lo.Contains(pushExtra.ReceiverIDs, currentName) {
		logx.WithContext(ctx).Infof("SavePushReceiver user name not in receivers, userName(%s), receivers(%+v)", currentName, pushExtra.ReceiverIDs)
		return nil
	}

	pushReceiver, err := dBOperator.TgBotPushReceiversDao.FindByReceiverName(ctx, currentName)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logx.WithContext(ctx).Infof("SavePushReceiver find by receiver name err, receiverName(%s), err(%+v)", currentName, err)
		return err
	}

	logx.WithContext(ctx).Infof("SavePushReceiver pushReceiver(%+v), tgUpdate.UserId(%d)", pushReceiver, tgUpdate.UserId)
	if pushReceiver == nil || pushReceiver.ReceiverTGID != tgUpdate.UserId {
		pushReceiver := model.TgBotPushReceiver{
			ReceiverType: pushExtra.ReceiverType,
			ReceiverName: currentName,
			ReceiverTGID: tgUpdate.UserId,
			CreatedAt:    time.Now().UnixMilli(),
			UpdatedAt:    time.Now().UnixMilli(),
		}
		return dBOperator.TgBotPushReceiversDao.Create(ctx, pushReceiver)
	}

	return nil
}
