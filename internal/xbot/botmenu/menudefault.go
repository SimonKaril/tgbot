package botmenu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	netUrl "net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"time"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"github.com/shopspring/decimal"

	"git.168tzi.com/cash/common/constant"
	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/protocol/userGroup"

	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/dao/cacheSync"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"

	"git.168tzi.com/cash/tgbot/internal/dao/db"

	"github.com/nicksnyder/go-i18n/v2/i18n"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/cache"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// DefaultMenu 处理用户发送的消息，实现菜单功能
func DefaultMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string, companyId, agentId int64,
	dBOperator *db.DBOperator, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyUrls []string, tgBotCache cache.TgBotCache, menuCacheSync *cacheSync.MenuCacheSync) error {

	// 获取用户输入的文本
	userText := tgUpdate.Text

	// 根据公司ID获取该公司配置的所有菜单（走缓存：all 索引 + items）
	menus, _, err := menuCacheSync.GetAllMenusBundle(ctx, companyId, agentId)
	if err != nil {
		logx.WithContext(ctx).Errorf("DefaultMenu failed to get menus: %v", err)
		return err
	}

	if len(menus) == 0 {
		// 没有找到菜单，不处理
		return nil
	}

	var menusSlice []int64
	currentMenuId := int64(0)
	// 获取菜单层级
	err = json.Unmarshal([]byte(userText), &menusSlice)
	if err != nil {
		// 不是[]int64
		logx.WithContext(ctx).Errorf("DefaultMenu failed to unmarshal menus err(%v) userText(%+v)", err, userText)
	} else {
		if len(menusSlice) > 0 {
			currentMenuId = menusSlice[len(menusSlice)-1]
		}
	}

	logx.WithContext(ctx).Infof("DefaultMenu userText(%+v) currentMenuId(%d)", userText, currentMenuId)

	// 将用户输入的文本与菜单名称进行匹配
	var matchedMenu *model.TgBotMenu
	for i := range menus {
		menu := menus[i]
		// 只处理启用状态的菜单
		if menu.Enabled != base.Switch_On {
			continue
		}

		// 匹配菜单
		if tgUpdate.CallBackType == base.ChatCallBackTypeChatText {
			// 聊天框消息需要完全匹配菜单名称
			if menu.Name == userText && menu.ParentID == 0 {
				matchedMenu = &menu
				break
			}
		} else {
			// 找出当前菜单
			if currentMenuId == menu.ID {
				matchedMenu = &menu
				break
			}
		}
	}

	// 没有找到匹配的菜单则不处理
	if matchedMenu == nil {
		// 没有找到匹配的菜单，不处理
		return nil
	}
	logx.WithContext(ctx).Infof("DefaultMenu found menuType: %v", matchedMenu.Type)
	// 不同的菜单类型需要不同的处理方式
	switch matchedMenu.Type {
	case base.MenuTypeInformation:
		// 信息类型菜单，获取并发送菜单内容
		return handleInformationMenu(ctx, b, tgUpdate, userLang, dBOperator, matchedMenu, rpc, i18nBundle, menuCacheSync)
	case base.MenuTypeSubMenu:
		// 子菜单类型，获取并发送子菜单
		return handleSubMenu(ctx, b, tgUpdate, userLang, dBOperator, matchedMenu, rpc, i18nBundle, companyUrls, companyId, agentId, menuCacheSync)
	case base.MenuTypeWebLink:
		// 网页链接类型，发送带有网页链接的按钮
		return handleWebLinkMenu(ctx, b, tgUpdate, userLang, dBOperator, matchedMenu, i18nBundle, companyUrls, companyId, agentId, menuCacheSync)
	case base.MenuTypeTopup:
		// 充值类型菜单
		return handleTopupMenu(ctx, b, tgUpdate, userLang, dBOperator, matchedMenu, rpc, i18nBundle, companyId, agentId, tgBotCache)
	case base.MenuTypeWithdraw:
		// 提款类型菜单
		return handleWithdrawMenu(ctx, b, tgUpdate, userLang, dBOperator, matchedMenu, rpc, i18nBundle, companyId, agentId, tgBotCache, companyUrls, menuCacheSync)
	default:
		return nil
	}
}

// formatMenuContentDetailForSend 与信息菜单一致：从多语言 ContentDetail 中取当前语言正文，若 botInfo 非空则走 processFunctionTemplate，再 makeStartLinkCopyable。
// botInfo 为 nil 时跳过模板替换（提款等场景的容错）。未匹配到语言或正文为空时返回 ("", nil)。
func formatMenuContentDetailForSend(ctx context.Context, details []model.ContentDetail, userLang string, companyID int64,
	tgUpdate *base.TgUpdateStruct, dBOperator *db.DBOperator, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, botInfo *model.TgBotToken) (string, []models.MessageEntity) {
	var raw string
	for _, content := range details {
		langType := base.CorrectLangType(content.LangType)
		if langType == userLang {
			raw = content.Text
			break
		}
	}
	if raw == "" {
		return "", nil
	}
	if botInfo != nil {
		raw = processFunctionTemplate(ctx, raw, tgUpdate, dBOperator, companyID, rpc, i18nBundle, userLang, botInfo)
	}
	return makeStartLinkCopyable(raw)
}

// 处理信息类型菜单
func handleInformationMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, menu *model.TgBotMenu, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle,
	menuCacheSync *cacheSync.MenuCacheSync) error {
	// 获取菜单内容（走缓存：menu item 含 content）
	cachedItem, err := menuCacheSync.GetMenuItem(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleInformationMenu failed to get menu(%d) content err(%+v) ", menu.ID, err)
		return err
	}
	var menuContent *model.TgBotMenuContent
	if cachedItem != nil {
		menuContent = cachedItem.Content
	}

	botInfo, err := menuCacheSync.GetBotInfoByToken(ctx, b.Token())
	if err != nil || botInfo == nil {
		logx.WithContext(ctx).Errorf("handleInformationMenu failed to get bot info: %v", err)
		return err
	}

	// 内容为空则返回提示信息
	if menuContent == nil || len(menuContent.Content) == 0 {
		noFunctionsFound := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.NoFunctionsFound,
		})
		// 没有内容，返回空信息
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   noFunctionsFound,
		})
		return err
	}

	logx.WithContext(ctx).Infof("handleInformationMenu: Menu ID: %d, Content Type: %d, Content Items: %+v",
		menu.ID, menuContent.ContentType, menuContent.Content)

	text, entities := formatMenuContentDetailForSend(ctx, menuContent.Content, userLang, menu.CompanyID, tgUpdate, dBOperator, rpc, i18nBundle, botInfo)
	logx.WithContext(ctx).Infof("handleInformationMenu: Content after format text(%s)", text)
	// 发送菜单内容给用户
	params := &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   text,
	}
	if len(entities) > 0 {
		params.Entities = entities
	}
	_, err = b.SendMessage(ctx, params)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleInformationMenu failed to send message(%v) text(%s)", err, text)
		return err
	}
	logx.WithContext(ctx).Infof("handleInformationMenu send message successfully, text(%+v)", text)
	return nil
}

// processFunctionTemplate 处理文本中的功能模板标记
// 将{{function_key}}替换为对应的功能返回值
func processFunctionTemplate(ctx context.Context, text string, tgUpdate *base.TgUpdateStruct, dBOperator *db.DBOperator, companyID int64, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, userLang string, botInfo *model.TgBotToken) string {
	return processFunctionTemplateWithDepositConfig(ctx, text, tgUpdate, dBOperator, companyID, rpc, i18nBundle, userLang, botInfo, 0)
}

// ProcessedTopupContent 充值自营文案模板处理结果；TopupQRPNG 非空时需 SendPhoto 发送。
type ProcessedTopupContent struct {
	Text       string
	TopupQRPNG []byte
}

// processTopupFunctionTemplate 充值场景专用：透传用户所选充值配置 ID，供银行/地址类模板函数使用。
func processTopupFunctionTemplate(ctx context.Context, text string, tgUpdate *base.TgUpdateStruct, dBOperator *db.DBOperator, companyID int64, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, userLang string, botInfo *model.TgBotToken, depositConfigID int64) ProcessedTopupContent {
	wantQR := templateRequestsTopupQR(text)
	processed := processFunctionTemplateWithDepositConfig(ctx, text, tgUpdate, dBOperator, companyID, rpc, i18nBundle, userLang, botInfo, depositConfigID)
	result := ProcessedTopupContent{Text: strings.TrimSpace(processed)}
	if !wantQR || depositConfigID == 0 {
		return result
	}
	addr := resolveTopupAddress(ctx, rpc, depositConfigID)
	result.TopupQRPNG = buildTopupQRPNG(ctx, addr)
	return result
}

func processFunctionTemplateWithDepositConfig(ctx context.Context, text string, tgUpdate *base.TgUpdateStruct, dBOperator *db.DBOperator, companyID int64, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, userLang string, botInfo *model.TgBotToken, depositConfigID int64) string {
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

	account := "tg" + strconv.FormatInt(tgUpdate.UserId, 10)
	// 创建模板函数映射，包含所有可能的功能键的处理函数
	funcMap := createTemplateFunctions(ctx, companyID, account, functionMap, rpc, i18nBundle, userLang, botInfo, depositConfigID)

	// 使用template处理模板
	tmpl, err := template.New("functionTemplate").Delims("{{", "}}").Funcs(funcMap).Parse(text)
	if err != nil {
		logx.WithContext(ctx).Errorf("processFunctionTemplate failed to parse template: %v", err)
		return text // 解析失败则返回原文本
	}

	// 使用buffer收集模板处理结果
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, nil); err != nil {
		logx.WithContext(ctx).Errorf("processFunctionTemplate failed to execute template: %v", err)
		// 执行失败则返回原文本
		return text
	}

	processedText := buf.String()
	logx.WithContext(ctx).Debugf("processFunctionTemplate: original text: %s, processed text: %s", text, processedText)

	return processedText
}

// createTemplateFunctions 创建模板函数映射，包含所有支持的功能函数。
// depositConfigID 仅在充值场景传入用户所选充值配置 ID；非充值场景传 0。
func createTemplateFunctions(ctx context.Context, companyID int64, account string, functionMap map[string]*model.TgBotFunctionType, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, userLang string, botInfo *model.TgBotToken, depositConfigID int64) template.FuncMap {
	// 创建函数映射
	funcMap := make(template.FuncMap)

	// 记录当前正在处理的功能
	logx.WithContext(ctx).Infof("createTemplateFunctions: Processing for companyID: %d, total function types: %d", companyID, len(functionMap))

	userResp, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyID})
	if err != nil || userResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("createTemplateFunctions getUserInfoByAccount error: %+v", err)
		userResp.User.Id = 0
	}
	logx.WithContext(ctx).Infof("createTemplateFunctions getUserInfoByAccount userResp: %+v", userResp)

	// 添加所有功能类型的处理函数
	for key, _ := range functionMap {
		// 根据功能键的不同，实现不同的功能处理
		localKey := key

		logx.WithContext(ctx).Infof("createTemplateFunctions: Registering function handler for key: %s", localKey)

		switch localKey {
		case base.FunctionKeyGetUserID:
			// 获取用户id
			funcMap[localKey] = func() int64 {
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetUserID getUserInfoByAccount is nil")
					return 0
				}
				logx.WithContext(ctx).Infof("createTemplateFunctions FunctionKeyGetUserID getUserInfoByAccount userResp: %+v", userResp)
				return userResp.User.Id
			}
		case base.FunctionKeyGetUserAccount:
			funcMap[localKey] = func() string {
				return account
			}
		case base.FunctionKeyGetDefaultCurrency:
			funcMap[localKey] = func() string {
				// 获取默认币种
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDefaultCurrency getUserInfoByAccount is nil ")
					return ""
				}

				currency := userResp.User.DefaultCurrency

				walletResp, err := rpc.GetFinanceRpcClient().ListUserWallet(ctx, &finance.ListUserWalletRequest{
					UserId:   userResp.User.Id,
					Currency: currency,
				})
				if err != nil {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDefaultCurrency ListUserWallet finance rpc error: %v", err)
					return ""
				}

				for _, wallet := range walletResp.WalletList {
					if wallet.Type == finance.WalletType_Cash {
						// 返回金额和币种的组合
						amount, err := decimal.NewFromString(wallet.Amount)
						if err != nil {
							logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDefaultCurrency decimal.NewFromString error: %v", err)
							return ""
						}
						return amount.Round(2).String() + currency
					}
				}
				return ""
			}
		case base.FunctionKeyGetVipLevel:
			funcMap[localKey] = func() string {
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetVipLevel getUserInfoByAccount is nil")
					return getVipLevelNotFound(i18nBundle, userLang)
				}
				userGroupResp, err := rpc.GetUserGroupMemberVipRpcClient().GetMemberVip(ctx, &userGroup.GetMemberVipRequest{UserId: userResp.User.Id})
				if err != nil {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetVipLevel GetMemberVip error: %+v", err)
					return getVipLevelNotFound(i18nBundle, userLang)
				}
				if userGroupResp.VipLevel == nil || userGroupResp.VipLevel.VipType == "" {
					return getVipLevelNotFound(i18nBundle, userLang)
				}
				return userGroupResp.VipLevel.VipType
			}
		case base.FunctionKeyGetInviteCount:
			funcMap[localKey] = func() int64 {
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetInviteCount getUserInfoByAccount is nil")
					return 0
				}
				relationRes, err := rpc.GetUserRpcClient().ListInviteRelation(ctx, &users.ListInviteRelationRequest{
					InviterId: []int64{userResp.User.Id},
					CompanyId: companyID,
				})
				if relationRes.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetInviteCount ListInviteRelation error: %+v", err)
					return 0
				}
				if len(relationRes.List) > 0 {
					return relationRes.List[0].InviteeNum
				}
				return 0
			}
		case base.FunctionKeyGetReferralLink:
			funcMap[localKey] = func() string {
				inviteCodeResp, err := rpc.GetUserRpcClient().GetInviteCode(ctx, &users.GetInviteCodeRequest{UserId: userResp.User.Id, CompanyId: companyID, UserType: userResp.User.UserType, MasterId: userResp.User.MasterId})
				if inviteCodeResp.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetReferralLink GetInviteCode error: %+v", err)
					return ""
				}
				referralLink := fmt.Sprintf("https://t.me/%s?start=%s", botInfo.BotName, inviteCodeResp.InviteCode)
				return referralLink
			}
		case base.FunctionKeyGetDateTime:
			funcMap[localKey] = func() string {
				rest, err := rpc.GetUserRpcClient().GetCompanyDetails(ctx, &users.GetCompanyDetailsRequest{Id: companyID})
				if rest.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDateTime GetCompanyDetails error: %+v", err)
					return ""
				}
				timezone := rest.GetElement().Company.GetCompanyExtra().Timezone
				loc, err := time.LoadLocation(timezone)
				if err != nil {
					// 如果时区配置错误，默认回退到 UTC 或系统本地
					loc = time.Local
				}
				return time.Now().In(loc).Format("2006-01-02 15:04:05")

			}
		case base.FunctionKeyGetDefaultBalance:
			funcMap[localKey] = func() string {
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDefaultBalance getUserInfoByAccount is nil")
					return "-"
				}
				defaultCurrency := userResp.User.DefaultCurrency
				walletResp, err := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, &finance.GetUserWalletBalancesRequest{
					UserId:   userResp.User.Id,
					Currency: defaultCurrency,
					Type:     1, //现金钱包
				})

				if walletResp.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDefaultBalance GetUserWalletBalances error: %+v", err)
					return "-"
				}

				return walletResp.WalletList[0].Amount

			}
		case base.FunctionKeyGetSecondaryCurrency:
			funcMap[localKey] = func() string {
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetSecondaryCurrency getUserInfoByAccount is nil")
					return "-"
				}
				defaultCurrency := userResp.User.DefaultCurrency
				currencys := userResp.User.OpenCurrency
				for _, cur := range currencys {
					// 检查当前币种是否为默认币种
					if cur == defaultCurrency {
						continue
					} else {
						return cur
					}
				}

				return "-"
			}
		case base.FunctionKeyGetSecondaryBalance:
			funcMap[localKey] = func() string {
				if userResp.User.Id == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetSecondaryBalance getUserInfoByAccount is nil")
					return "-"
				}
				defaultCurrency := userResp.User.DefaultCurrency
				currencys := userResp.User.OpenCurrency
				var Secondary string
				for _, cur := range currencys {
					// 检查当前币种是否为默认币种
					if cur == defaultCurrency {
						continue
					} else {
						Secondary = cur
						//查询第二币种余额
						walletResp, err := rpc.GetFinanceRpcClient().GetUserWalletBalances(ctx, &finance.GetUserWalletBalancesRequest{
							UserId:   userResp.User.Id,
							Currency: Secondary,
							Type:     1, //现金钱包
						})
						if walletResp.BaseResp.Code != svcErr.Success {
							logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetDefaultBalance GetUserWalletBalances error: %+v", err)
							return "-"
						}

						return walletResp.WalletList[0].Amount
					}
				}

				return "-"
			}
		case base.FunctionKeyGetBankDetail:
			funcMap[localKey] = func() string {
				if depositConfigID == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetBankDetail depositConfigId is nil")
					return "-"
				}
				config, err := rpc.GetCashflowClient().GetDepositConfig(ctx, &cashFlow.GetDepositConfigRequest{
					Id: depositConfigID,
				})
				if config.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetTopupAddress GetDepositConfigRequest error: %+v", err)
					return "-"
				}
				number := config.GetDepositConfig().Extra.SelfOperation.BankAccount.Number
				if number != "" {
					return number
				}
				return "-"

			}
		case base.FunctionKeyGetBankName:
			funcMap[localKey] = func() string {
				if depositConfigID == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetBankName depositConfigId is nil")
					return "-"
				}
				config, err := rpc.GetCashflowClient().GetDepositConfig(ctx, &cashFlow.GetDepositConfigRequest{
					Id: depositConfigID,
				})
				if config.BaseResp.Code != svcErr.Success {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetBankName GetDepositConfigRequest error: %+v", err)
					return "-"
				}
				bankName := config.GetDepositConfig().Extra.SelfOperation.BankAccount.BankName
				if bankName != "" {
					return bankName
				}
				return "-"

			}
		case base.FunctionKeyGetTopupAddress:
			funcMap[localKey] = func() string {
				if depositConfigID == 0 {
					logx.WithContext(ctx).Errorf("createTemplateFunctions FunctionKeyGetTopupAddress depositConfigId is nil")
					return "-"
				}
				addr := resolveTopupAddress(ctx, rpc, depositConfigID)
				if addr != "" {
					return addr
				}
				return "-"
			}
		case base.FunctionKeyGenerateTopupQRImg:
			// 二维码由发送层 SendPhoto 附带；模板内仅占位，替换为空避免重复展示地址。
			funcMap[localKey] = func() string {
				if depositConfigID == 0 {
					return "-"
				}
				return ""
			}

		default:
			funcMap[localKey] = func() string {
				return ""
			}
		}
	}

	logx.WithContext(ctx).Infof("createTemplateFunctions: Registered %d template functions", len(funcMap))

	return funcMap
}

// 处理子菜单类型
// 这类菜单会展示下一级菜单的所有选项供用户选择
func handleSubMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string, dBOperator *db.DBOperator,
	menu *model.TgBotMenu, rpc *rpcclient.RpcClient, i18nBundle *i18n.Bundle, companyUrls []string, companyId, agentId int64, menuCacheSync *cacheSync.MenuCacheSync) error {
	// 获取子菜单（走缓存：children 索引 + items）
	subMenus, contentsMap, err := menuCacheSync.GetSubMenusBundle(ctx, menu.CompanyID, agentId, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleSubMenu failed to get sub menus: %v", err)
		return err
	}

	// 子菜单为空则返回提示信息
	if len(subMenus) == 0 {
		noFunctionsFound := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.NoFunctionsFound,
		})
		// 没有子菜单，返回空信息
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   noFunctionsFound,
		})
		return err
	}

	backMenus := make([]model.TgBotMenu, 0, len(subMenus))

	// 只处理启用状态的子菜单
	for _, subMenu := range subMenus {
		if subMenu.Enabled != base.Switch_On {
			continue
		}
		backMenus = append(backMenus, subMenu)
	}

	// 防御性排序：同一行内（相同 SortOrder）按 SortBy 升序，保证按钮稳定排列
	sort.SliceStable(backMenus, func(i, j int) bool {
		if backMenus[i].SortOrder != backMenus[j].SortOrder {
			return backMenus[i].SortOrder < backMenus[j].SortOrder
		}
		return backMenus[i].SortBy < backMenus[j].SortBy
	})

	// 构建菜单内容映射（来自缓存 bundle）
	menuContentMap := make(map[int64]model.TgBotMenuContent, len(contentsMap))
	for id, c := range contentsMap {
		if c != nil {
			menuContentMap[id] = *c
		}
	}

	// 创建内联键盘按钮，根据菜单类型处理
	inlineButtons := make([][]models.InlineKeyboardButton, 0)

	// 按照SortOrder组织行
	inlineRows := make(map[int32][]models.InlineKeyboardButton)
	maxRow := int32(0)

	for _, backMenu := range backMenus {
		var inlineButton models.InlineKeyboardButton
		menusJSON, _ := json.Marshal(append(backMenu.Menus))
		callBackData, err := base.Encrypt(string(menusJSON), strconv.FormatInt(tgUpdate.UserChatId, 10))
		if err != nil {
			logx.WithContext(ctx).Errorf("handleSubMenu failed to encrypt menus error(%+v) menusJSON(%+v)", err, menusJSON)
			return err
		}
		switch backMenu.Type {
		case base.MenuTypeInformation:
			// 信息类型菜单使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         backMenu.Name,
				CallbackData: callBackData,
			}
		case base.MenuTypeSubMenu:
			// 子菜单类型也使用回调数据
			inlineButton = models.InlineKeyboardButton{
				Text:         backMenu.Name,
				CallbackData: callBackData,
			}
		case base.MenuTypeWebLink:
			// 网页链接类型，设置WebApp URL
			if content, exists := menuContentMap[backMenu.ID]; exists && len(content.Content) > 0 {
				// 查找对应语言的URL
				var url string
				for _, c := range content.Content {
					//if c.LangType == userLang {
					//	url = c.Url
					//	break
					//}
					if c.Url != "" {
						url = c.Url
						break
					}
				}
				logx.WithContext(ctx).Infof("handleSubMenu url: %s", url)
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

				logx.WithContext(ctx).Infof("handleSubMenu url(%s) companyUrls(%+v)", url, companyUrls)
				if strings.HasPrefix(url, "https://t.me/") {
					inlineButton = models.InlineKeyboardButton{
						Text: backMenu.Name,
						URL:  url, // 内部链接
					}
				} else {
					inlineButton = models.InlineKeyboardButton{
						Text:   backMenu.Name,
						WebApp: &models.WebAppInfo{URL: url}, // 外部链接
					}
				}
			}
		}

		inlineRows[backMenu.SortOrder] = append(inlineRows[backMenu.SortOrder], inlineButton)
		if backMenu.SortOrder > maxRow {
			maxRow = backMenu.SortOrder
		}
	}

	// 转换为Telegram需要的格式
	for i := int32(1); i <= maxRow; i++ {
		if rowButtons, exists := inlineRows[i]; exists && len(rowButtons) > 0 {
			inlineButtons = append(inlineButtons, rowButtons)
		}
	}
	logx.WithContext(ctx).Infof("handleSubMenu inlineButtons(%+v)", inlineButtons)
	// 发送内联键盘按钮
	if len(inlineButtons) > 0 {
		// 优先取父菜单配置的子菜单标题(多语言)，为空再回落到默认的 base.SelectAnOption
		selectText := ""
		parentMenuContent, parentErr := dBOperator.TgBotMenuContentsDao.FindByMenuID(ctx, menu.ID)
		if parentErr != nil {
			logx.WithContext(ctx).Errorf("handleSubMenu failed to get parent menu content menuId(%d) err(%+v)", menu.ID, parentErr)
		} else if parentMenuContent != nil {
			for _, t := range parentMenuContent.SubTitle {
				if base.CorrectLangType(t.LangType) == userLang && t.Text != "" {
					selectText = t.Text
					break
				}
			}
		}
		if selectText != "" {
			// 子菜单标题支持模板功能标记 {{function_key}}
			botInfo, infoErr := dBOperator.TgBotTokensDao.FindByToken(ctx, b.Token())
			if infoErr != nil || botInfo == nil {
				logx.WithContext(ctx).Errorf("handleSubMenu failed to get bot info menuId(%d) err(%+v)", menu.ID, infoErr)
			} else {
				selectText = processFunctionTemplate(ctx, selectText, tgUpdate, dBOperator, menu.CompanyID, rpc, i18nBundle, userLang, botInfo)
			}
		} else {
			selectText = i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
				MessageID: base.SelectAnOption,
			})
		}
		params := &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   selectText,
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: inlineButtons,
			},
		}
		_, err = b.SendMessage(ctx, params)
		if err != nil {
			logx.WithContext(ctx).Errorf("handleSubMenu failed to send inline message(%v) langCode(%+v) selectText(%+v) inlineButtons(%+v)",
				err, userLang, selectText, inlineButtons)
			return err
		}
		logx.WithContext(ctx).Infof("handleSubMenu send message successfully, params(%+v)", params)
		logx.WithContext(ctx).Infof("handleSubMenu send inline message successfully, langCode(%+v) selectText(%+v) inlineButtons(%+v)", userLang, selectText, inlineButtons)
	}

	return nil
}

// finalizeWebJumpURLForCompany 与 handleWebLinkMenu 内逻辑一致：若 url 的 host 落在 companyUrls 内则替换为带 hash 的 SSO 前缀并拼接路径。
func finalizeWebJumpURLForCompany(ctx context.Context, url string, tgUpdate *base.TgUpdateStruct, companyId, agentId int64, companyUrls []string) string {
	urlStrs := extractDomainByString(url)
	if len(urlStrs) > 0 {
		for _, companyDomain := range companyUrls {
			if companyDomain == urlStrs[0] {
				url = HashUrl(tgUpdate.UserId, companyId, agentId, tgUpdate.UserName, tgUpdate.FirstName,
					tgUpdate.LastName, tgUpdate.LangCode, tgUpdate.InitLangCode, companyDomain)
				direct := "/"
				if len(urlStrs) > 1 {
					direct = strings.Join(urlStrs[1:], "/")
					direct = netUrl.QueryEscape(direct)
				}
				url = url + direct
				logx.WithContext(ctx).Infof("finalizeWebJumpURLForCompany result url(%s)", url)
				break
			}
		}
	}
	return url
}

// 处理网页链接类型菜单
func handleWebLinkMenu(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, userLang string,
	dBOperator *db.DBOperator, menu *model.TgBotMenu, i18nBundle *i18n.Bundle, companyUrls []string, companyId, agentId int64,
	menuCacheSync *cacheSync.MenuCacheSync) error {
	// 从缓存获取该菜单ID对应的内容记录
	cachedItem, err := menuCacheSync.GetMenuItem(ctx, menu.ID)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWebLinkMenu failed to get menu content: %v", err)
		return err
	}
	var menuContent *model.TgBotMenuContent
	if cachedItem != nil {
		menuContent = cachedItem.Content
	}

	// 内容为空则返回提示信息
	if menuContent == nil || len(menuContent.Content) == 0 {
		noFunctionsFound := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
			MessageID: base.NoFunctionsFound,
		})
		// 没有内容，返回空信息
		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: tgUpdate.UserChatId,
			Text:   noFunctionsFound,
		})
		return err
	}

	// 遍历所有内容寻找用户语言对应的URL
	var url string
	for _, content := range menuContent.Content {
		langType := base.CorrectLangType(content.LangType)
		if langType == userLang {
			url = content.Url
			break
		}
	}

	// 如果没有找到用户语言的内容，使用第一个
	if url == "" && len(menuContent.Content) > 0 {
		url = menuContent.Content[0].Url
	}

	clickButtonBelow := i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: base.ClickButtonBelow,
	})
	url = finalizeWebJumpURLForCompany(ctx, url, tgUpdate, companyId, agentId, companyUrls)
	logx.WithContext(ctx).Infof("handleWebLinkMenu url(%s) companyUrls(%+v)", url, companyUrls)
	var inlineButton models.InlineKeyboardButton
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
	// 发送带有网页链接的按钮给用户
	params := &bot.SendMessageParams{
		ChatID: tgUpdate.UserChatId,
		Text:   clickButtonBelow,
		ReplyMarkup: &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{inlineButton},
			},
		},
	}
	_, err = b.SendMessage(ctx, params)
	if err != nil {
		logx.WithContext(ctx).Errorf("handleWebLinkMenu failed to send message: %v", err)
		return err
	}
	logx.WithContext(ctx).Infof("handleSubMenu send message successfully, params(%+v)", params)
	return nil
}

func HashUrl(userId, companyId, agentId int64, userName, firstName, lastName, userLang, initLang, companyDomain string) string {
	hash := constant.HashWithSalt([]int64{userId,
		companyId},
		[]string{
			initLang,
			strconv.FormatInt(agentId, 10)},
		len(userName))
	companyUrl := fmt.Sprintf("https://%s/sso?id=%d&company_id=%d&user_name=%s&first_name=%s&last_name=%s&language_code=%s&hash=%s&lang=%s&agent_id=%d&direct=", // 接后续url
		companyDomain, userId, companyId, userName, firstName, lastName, initLang, hash, userLang, agentId)
	return companyUrl
}

func extractDomainByString(urlStr string) []string {
	// 移除协议部分
	if strings.HasPrefix(urlStr, "https://") {
		urlStr = strings.TrimPrefix(urlStr, "https://")
	} else if strings.HasPrefix(urlStr, "http://") {
		urlStr = strings.TrimPrefix(urlStr, "http://")
	}

	// 按斜杠切割
	return strings.Split(urlStr, "/")
}
