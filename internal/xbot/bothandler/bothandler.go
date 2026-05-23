package bothandler

import (
	"context"
	"strconv"
	"strings"
	"unicode"

	"git.168tzi.com/cash/tgbot/internal/base"

	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/dao/cache"
	"git.168tzi.com/cash/tgbot/internal/dao/cacheSync"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmenu"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pkg/errors"
	"github.com/rivo/uniseg"
	"github.com/zeromicro/go-zero/core/logx"
)

func NewBotHandlerFunc(rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator, tgBotCache cache.TgBotCache, menuCacheSync *cacheSync.MenuCacheSync) bot.HandlerFunc {
	return func(ctx context.Context, bot *bot.Bot, update *models.Update) {
		defer func() {
			if r := recover(); r != nil {
				logx.WithContext(ctx).Errorf("BotHandlerFunc panic recovered: %v", r)
			}
		}()
		logx.WithContext(ctx).Errorf("BotHandlerFunc: ==========NewBotHandlerFunc==============")
		if update == nil {
			logx.WithContext(ctx).Errorf("BotHandlerFunc: update or update.Message is nil")
			return
		}
		tgUpdate := &base.TgUpdateStruct{}
		message := &Message{Message: update.Message}
		if update.Message != nil {
			userLang := base.CorrectLangType(update.Message.From.LanguageCode)
			// 消息发送
			tgUpdate.LangCode = userLang
			tgUpdate.InitLangCode = message.From.LanguageCode
			tgUpdate.UserChatId = message.Chat.ID
			tgUpdate.FirstName = message.From.FirstName
			tgUpdate.LastName = message.From.LastName
			tgUpdate.UserName = message.From.Username
			tgUpdate.Text = message.Text
			tgUpdate.UserId = message.From.ID
			tgUpdate.MessageID = message.ID
			tgUpdate.CallBackType = base.ChatCallBackTypeChatText
			tgUpdate.CommandArguments = message.CommandArguments()
		} else if update.CallbackQuery != nil {
			userLang := base.CorrectLangType(update.CallbackQuery.From.LanguageCode)
			// 点击内联按钮
			tgUpdate.LangCode = userLang
			tgUpdate.InitLangCode = update.CallbackQuery.From.LanguageCode
			tgUpdate.UserChatId = update.CallbackQuery.Message.Message.Chat.ID
			tgUpdate.FirstName = update.CallbackQuery.From.FirstName
			tgUpdate.LastName = update.CallbackQuery.From.LastName
			tgUpdate.UserName = update.CallbackQuery.From.Username
			tgUpdate.UserId = update.CallbackQuery.From.ID
			tgUpdate.CallBackType = base.ChatCallBackTypeInlineButton
			data, err := base.Decrypt(update.CallbackQuery.Data, strconv.FormatInt(tgUpdate.UserChatId, 10))
			if err != nil {
				logx.WithContext(ctx).Errorf("BotHandlerFunc: Decrypt error: %v", err)
				return
			}
			tgUpdate.Text = data

			// 处理充值回调
			if strings.HasPrefix(data, base.TopupCallbackPrefix) {
				logx.WithContext(ctx).Infof("TopupCallback raw(encrypted): %s, decrypted: %s, userId: %d",
					update.CallbackQuery.Data, data, tgUpdate.UserId)
				topupAction := strings.TrimPrefix(data, base.TopupCallbackPrefix)
				tgBot, _ := botGetter.GetBot(ctx, bot.Token())
				userLang := botmenu.BotDefLang(ctx, menuCacheSync, bot.Token())
				if err := botmenu.HandleTopupCallback(ctx, bot, tgUpdate, userLang, topupAction, rpc, dBOperator, i18nBundle, tgBot.GetCompanyID(), tgBot.GetAgentID(), tgBotCache); err != nil {
					logx.WithContext(ctx).Errorf("HandleTopupCallback err: %v, userId: %d, action: %s", err, tgUpdate.UserId, topupAction)
				}
				// 必须响应 CallbackQuery，否则按钮会一直转圈
				answerCallbackQuery(ctx, bot, update.CallbackQuery.ID)
				return
			}

			// 处理提款回调
			if strings.HasPrefix(data, base.WithdrawCallbackPrefix) {
				logx.WithContext(ctx).Infof("WithdrawCallback raw(encrypted): %s, decrypted: %s, userId: %d",
					update.CallbackQuery.Data, data, tgUpdate.UserId)
				withdrawAction := strings.TrimPrefix(data, base.WithdrawCallbackPrefix)
				tgBot, _ := botGetter.GetBot(ctx, bot.Token())
				userLang := botmenu.BotDefLang(ctx, menuCacheSync, bot.Token())
				if err := botmenu.HandleWithdrawCallback(ctx, bot, tgUpdate, userLang, withdrawAction, rpc, dBOperator, i18nBundle, tgBot.GetCompanyID(), tgBot.GetAgentID(), tgBotCache); err != nil {
					logx.WithContext(ctx).Errorf("HandleWithdrawCallback err: %v, userId: %d, action: %s", err, tgUpdate.UserId, withdrawAction)
				}
				answerCallbackQuery(ctx, bot, update.CallbackQuery.ID)
				return
			}
		} else {
			logx.WithContext(ctx).Errorf("BotHandlerFunc: Message and CallbackQuery is nil update(%+v)", update)
			return
		}

		tgBot, _ := botGetter.GetBot(ctx, bot.Token())
		if tgBot == nil {
			logx.WithContext(ctx).Errorf("BotHandlerFunc: bot is nil or not running, token(%s)", base.MaskToken(bot.Token()))
			return
		}
		if !checkCompanyTgBotIsOpen(ctx, rpc, tgBot.GetCompanyID()) {
			logx.WithContext(ctx).Errorf("checkCompanyTgBotIsOpen companyID(%d) tgBot is not open", tgBot.GetCompanyID())
			return
		}
		// 过滤firstName、lastName
		tgUpdate.FirstName = sanitizeTelegramName(tgUpdate.FirstName)
		tgUpdate.LastName = sanitizeTelegramName(tgUpdate.LastName)
		isStartCommand, _ := parseStartCommand(tgUpdate.Text)
		companyUrls, _ := getCompanyDomain(ctx, bot, tgUpdate, rpc, botGetter, tgUpdate.CommandArguments)
		if isStartCommand {
			handleStart(ctx, bot, tgUpdate, botGetter, i18nBundle, dBOperator, companyUrls, rpc, menuCacheSync)
		} else {
			// 检查是否为充值自定义金额输入（pending 存在时优先处理，保留会话供校验失败后重试）
			if tgUpdate.CallBackType == base.ChatCallBackTypeChatText {
				if configID, walletCurrency, menuID, err := tgBotCache.GetTopupPending(ctx, tgUpdate.UserId); err == nil {
					tgBot, _ := botGetter.GetBot(ctx, bot.Token())
					if tgBot == nil {
						logx.WithContext(ctx).Errorf("BotHandlerFunc: bot is nil for topup pending, userId: %d", tgUpdate.UserId)
						return
					}
					userLang := botmenu.BotDefLang(ctx, menuCacheSync, bot.Token())
					if botmenu.IsPositiveIntegerText(tgUpdate.Text) {
						botmenu.HandleTopupAmountCallback(ctx, bot, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
							tgBot.GetCompanyID(), tgBot.GetAgentID(), tgUpdate.Text, configID, walletCurrency, menuID, tgBotCache)
					} else {
						_ = botmenu.SendTopupAmountFormatError(ctx, bot, tgUpdate.UserChatId, userLang, i18nBundle)
					}
					return
				}
			}
			// 检查是否为提款流程中文本输入
			if tgUpdate.CallBackType == base.ChatCallBackTypeChatText {
				if withdrawSession, err := tgBotCache.GetWithdrawSession(ctx, tgUpdate.UserId); err == nil && withdrawSession != nil {
					tgBot, _ := botGetter.GetBot(ctx, bot.Token())
					userLang := botmenu.BotDefLang(ctx, menuCacheSync, bot.Token())
					botmenu.HandleWithdrawTextInput(ctx, bot, tgUpdate, userLang, rpc, dBOperator, i18nBundle,
						tgBot.GetCompanyID(), tgBot.GetAgentID(), tgBotCache, companyUrls, menuCacheSync)
					return
				}
			}
			handleDefault(ctx, bot, tgUpdate, rpc, botGetter, i18nBundle, dBOperator, companyUrls, tgBotCache, menuCacheSync)
		}
	}
}

// 处理/start命令
func handleStart(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, botGetter botmanager.BotGetter,
	i18nBundle *i18n.Bundle, dBOperator *db.DBOperator, companyUrls []string, rpc *rpcclient.RpcClient,
	menuCacheSync *cacheSync.MenuCacheSync) {

	botInfo, err := menuCacheSync.GetBotInfoByToken(ctx, b.Token())
	if err != nil {
		logx.WithContext(ctx).Errorf("handleStart error GetBotInfoByToken : %v", err)
		return
	}
	if botInfo == nil {
		logx.WithContext(ctx).Errorf("handleStart bot info not found token(%s)", base.MaskToken(b.Token()))
		return
	}

	// 过滤firstName、lastName
	tgUpdate.FirstName = sanitizeTelegramName(tgUpdate.FirstName)
	tgUpdate.LastName = sanitizeTelegramName(tgUpdate.LastName)
	if err = botmenu.SendStartMenu(ctx, b, tgUpdate, i18nBundle, dBOperator, botInfo, companyUrls, menuCacheSync); err != nil {
		logx.WithContext(ctx).Errorf("handleStart error sending default message: %v", err)
	}
	return
}

// 处理默认消息
func handleDefault(ctx context.Context, b *bot.Bot, tgUpdate *base.TgUpdateStruct, rpc *rpcclient.RpcClient,
	botGetter botmanager.BotGetter, i18nBundle *i18n.Bundle, dBOperator *db.DBOperator, companyUrls []string, tgBotCache cache.TgBotCache, menuCacheSync *cacheSync.MenuCacheSync) {

	botInfo, err := menuCacheSync.GetBotInfoByToken(ctx, b.Token())
	if err != nil {
		logx.WithContext(ctx).Errorf("handleDefault error GetBotInfoByToken : %v", err)
		return
	}
	if botInfo == nil {
		logx.WithContext(ctx).Errorf("handleDefault bot info not found token(%s)", base.MaskToken(b.Token()))
		return
	}

	userLang := botmenu.BotDefLang(ctx, menuCacheSync, b.Token())
	// 不是三个默认的其中一个给予默认值
	//if userLang != "zh" && userLang != "en" && userLang != "vi" {
	//	userLang = botInfo.DefLang
	//}
	exitBot, _ := botGetter.GetBot(ctx, b.Token())

	if err = botmenu.DefaultMenu(ctx, b, tgUpdate, userLang, exitBot.GetCompanyID(), exitBot.GetAgentID(), dBOperator, rpc, i18nBundle, companyUrls, tgBotCache, menuCacheSync); err != nil {
		logx.WithContext(ctx).Errorf("HandleDefault error sending default message: %v", err)
	}
	return
}

func parseStartCommand(text string) (bool, string) {
	fields := strings.Fields(strings.TrimSpace(text))
	if len(fields) == 0 {
		return false, ""
	}

	command := fields[0]
	if command != base.TgBotMenuStart && !strings.HasPrefix(command, base.TgBotMenuStart+"@") {
		return false, ""
	}

	if len(fields) < 2 {
		return true, ""
	}

	param := strings.TrimSpace(fields[1])
	key, value, found := strings.Cut(param, "=")
	if !found || strings.TrimSpace(key) == "" {
		return true, ""
	}

	return true, strings.TrimSpace(value)
}

func getCompanyDomain(ctx context.Context, b *bot.Bot, update *base.TgUpdateStruct,
	rpc *rpcclient.RpcClient, botGetter botmanager.BotGetter, inviteCode string) ([]string, error) {

	botInfo, ok := botGetter.GetBot(ctx, b.Token())
	if !ok {
		logx.WithContext(ctx).Errorf("getCompanyDomain GetBot error xbot token: %s", base.MaskToken(b.Token()))
		return nil, errors.Errorf("getCompanyDomain GetBot error xbot token: %s", base.MaskToken(b.Token()))
	}
	companyId := botInfo.GetCompanyID()
	agentId := botInfo.GetAgentID()

	// 屏蔽 用户注册并登录
	account := "tg" + strconv.FormatInt(update.UserChatId, 10)
	// 获取用户信息
	userInfo, err := rpc.GetUserRpcClient().GetUserInfoByAccount(ctx, &users.AccountRequest{Account: account, CompanyId: companyId})
	if err != nil && userInfo != nil && userInfo.BaseResp.Code != svcErr.SvcErrorNoRecord {
		logx.WithContext(ctx).Errorf("getCompanyDomain userRegisterAndLogin get user info err: %+v", err)
		return nil, err
	}
	logx.WithContext(ctx).Errorf("getCompanyDomain_userInfo(%+v),update(%+v)", userInfo, update)

	apiResp, err := rpc.GetUserRpcClient().OneClickLogin(ctx, &users.OneClickLoginRequest{
		Account:    account,
		CompanyId:  companyId,
		Platform:   "tg",
		IsClient:   true,
		AgentId:    agentId,
		InviteCode: inviteCode,
		TelegramInfo: &users.TelegramInfo{
			FirstName: update.FirstName,
			LastName:  update.LastName,
		},
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("getCompanyDomain oneClickLogin error: %+v Account(%s), CompanyId(%d)", err, account, companyId)
		return nil, err
	}
	logx.WithContext(ctx).Errorf("getCompanyDomain apiResp(%+v)", apiResp)

	if apiResp.Token == "" {
		logx.WithContext(ctx).Errorf("getCompanyDomain oneClickLogin token is nil, Account(%s), CompanyId(%d)", account, companyId)
		return nil, errors.Errorf("getCompanyDomain oneClickLogin token is nil, Account(%s), CompanyId(%d)", account, companyId)
	}

	if userInfo != nil && userInfo.BaseResp.Code == svcErr.SvcErrorNoRecord {
		// 没有注册,需要初始化钱包
		err = initWallet(ctx, rpc, apiResp, companyId)
		if err != nil {
			return nil, err
		}
	} else if userInfo.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("getCompanyDomain userRegisterAndLogin get user info err: %s", account)
		return nil, errors.Errorf("getCompanyDomain userRegisterAndLogin get user info err: %s", account)
	}

	pagination := &system.Pagination{
		Page:     1,
		PageSize: 20,
	}

	// 需要区分会员
	memberType := int32(system.MemberType_MtDIRECT)
	if agentId > 0 {
		memberType = int32(system.MemberType_MtAGENT)
	}
	// 获取公司域名
	sysApiResp, err := rpc.GetSystemRpcClient().ListSysLinkSettings(ctx, &system.ListSysLinkSettingsRequest{
		CompanyId:  companyId,
		LoginType:  int32(users.UserType_UserTypeMember),
		Pagination: pagination,
		MemberType: memberType,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("getCompanyDomain ListSysLinkSettings error: %v, CompanyId(%d)", err, companyId)
		return nil, err
	}

	logx.WithContext(ctx).Errorf("getCompanyDomain companyID(%d) sysApiResp(%+v)", companyId, sysApiResp)
	companyUrls := make([]string, 0)

	for _, setting := range sysApiResp.SysLinkSettings {
		// 会员 && h5启用
		if setting.LoginType == int32(users.UserType_UserTypeMember) && setting.IsWebChange == int32(system.SwitchStatus_ON) {
			companyUrls = append(companyUrls, setting.Url)
		}
	}
	if len(companyUrls) == 0 {
		logx.WithContext(ctx).Errorf("getCompanyDomain companyID(%d) no companyUrls", companyId)
		return nil, errors.Errorf("getCompanyDomain companyID(%d) no companyUrls", companyId)
	}
	logx.WithContext(ctx).Infof("getCompanyDomain companyUrls: %+v", companyUrls)
	return companyUrls, nil
}

func initWallet(ctx context.Context, rpc *rpcclient.RpcClient, apiResp *users.RegisterLoginResponse, companyId int64) error {
	rollback := true
	defer func() {
		// 创建失败删除用户
		if !rollback {
			return
		}
		resp, err := rpc.GetUserRpcClient().DeleteUser(ctx, &users.DeleteUserRequest{Ids: []int64{apiResp.User.Id, apiResp.UnActiveAgentId}})
		if err != nil || resp.BaseResp.Code != svcErr.Success {
			logx.WithContext(ctx).Errorf("initWallet DeleteUser users rpc err(%+v), resp(%+v)", err, resp)
		}
		return
	}()
	// 创建用户钱包
	err := batchCreateUserWallet(ctx, rpc, companyId, apiResp.User.Id)
	if err != nil {
		logx.WithContext(ctx).Errorf("initWallet batchCreateUserWallet err(%+v), companyId(%d), userId(%d)", err, companyId, apiResp.User.Id)
		return err
	}

	rollback = false
	return nil
}

// batchCreateUserWallet 批量创建用户钱包
func batchCreateUserWallet(ctx context.Context, rpc *rpcclient.RpcClient, companyId, userId int64) error {
	companyResp, err := rpc.GetUserRpcClient().GetCompanyDetails(ctx, &users.GetCompanyDetailsRequest{Id: companyId})
	if err != nil || companyResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet get company details err(%+v), resp(%+v)", err, companyResp)
		return errors.Errorf("batchCreateUserWallet get company details err(%+v), resp(%+v)", err, companyResp)
	}
	openCurrency := companyResp.Element.Company.User.OpenCurrency
	createWalletList := make([]*finance.CreateWallet, 0, len(openCurrency))
	for _, currency := range openCurrency {
		createWalletList = append(createWalletList, &finance.CreateWallet{
			Currency: currency,
			Type:     finance.WalletType_Cash,
		}, &finance.CreateWallet{
			Currency: currency,
			Type:     finance.WalletType_Bonus,
			Amount:   "",
		})
	}

	walletResp, err := rpc.GetFinanceRpcClient().BatchCreateWallet(ctx, &finance.BatchCreateWalletRequest{CompanyId: companyId, UserId: userId, CreateWallet: createWalletList})
	if err != nil || walletResp.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("batchCreateUserWallet BatchCreateWallet NewFinanceClient rpc err(%+v), resp(%+v)", err, walletResp)
		return errors.Errorf("batchCreateUserWallet BatchCreateWallet NewFinanceClient rpc err(%+v), resp(%+v)", err, walletResp)
	}

	return nil
}

func checkCompanyTgBotIsOpen(ctx context.Context, rpc *rpcclient.RpcClient, companyId int64) bool {
	logx.WithContext(ctx).Infof("checkCompanyTgBotIsOpen companyID(%d)", companyId)

	companyOtherInfo, err := rpc.GetSystemRpcClient().GetCompanyOtherInfo(ctx, &system.GetCompanyOtherInfoRequest{UserId: companyId})
	if err != nil {
		logx.WithContext(ctx).Errorf("checkCompanyTgBotStatus GetCompanyOtherInfo error: %v", err)
		return false
	}
	if companyOtherInfo == nil {
		logx.WithContext(ctx).Errorf("checkCompanyTgBotStatus companyID(%d) companyOtherInfo is nil", companyId)
		return false
	}

	if companyOtherInfo.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("checkCompanyTgBotStatus companyID(%d) companyOtherInfo.BaseResp.Code(%d)", companyId, companyOtherInfo.BaseResp.Code)
		return false
	}

	logx.WithContext(ctx).Infof("checkCompanyTgBotIsOpen companyOtherInfo(%+v)", companyOtherInfo)
	if companyOtherInfo.CompanyOtherInfo.TgBotSwitch == int32(system.SwitchStatus_ON) {
		return true
	}

	return false
}

/****************** Telegram 相关 开始 ************************/

// sanitizeTelegramName 用于清洗 Telegram 的 first_name/last_name：
// 1) 移除 emoji（按 grapheme cluster 判断）；
// 2) 移除标点/符号类字符（仅保留字母/数字/组合字符/空白）；
// 3) 最终按 grapheme cluster 截断到 64（对应数据库 varchar(64) 的上限预防）。
func sanitizeTelegramName(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		cluster := g.Str()
		if isEmojiCluster(cluster) {
			continue
		}
		for _, r := range cluster {
			if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || unicode.IsSpace(r) {
				b.WriteRune(r)
			}
		}
	}
	return truncateGraphemeClusters(b.String(), 64)
}

// isEmojiCluster 判断一个 grapheme cluster 是否包含 emoji 相关 rune（包含 ZWJ/VS16 等）。
func isEmojiCluster(cluster string) bool {
	for _, r := range cluster {
		if isEmojiRune(r) {
			return true
		}
	}
	return false
}

// truncateGraphemeClusters 将字符串按 grapheme cluster 截断到 max 个（用户感知的字符）。
func truncateGraphemeClusters(s string, max int) string {
	if max <= 0 || s == "" {
		return ""
	}
	var b strings.Builder
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		if max == 0 {
			break
		}
		b.WriteString(g.Str())
		max--
	}
	return b.String()
}

// isEmojiRune 用启发式范围判断 emoji 相关 rune。
// 这里不追求 100% 精确覆盖所有 Unicode emoji，而是覆盖常见 emoji 区段与组合符（ZWJ/VS/Keycap/Regional Indicator）。
func isEmojiRune(r rune) bool {
	switch {
	case r == 0x200d: // Zero Width Joiner（emoji 组合）
		return true
	case r >= 0xfe00 && r <= 0xfe0f: // Variation Selectors（emoji 样式选择器）
		return true
	case r == 0x20e3: // Combining Enclosing Keycap（数字键帽）
		return true
	case r >= 0x1f1e6 && r <= 0x1f1ff: // Regional Indicator Symbols（国旗）
		return true
	case r >= 0x1f300 && r <= 0x1f5ff: // 杂项符号和象形文字
		return true
	case r >= 0x1f600 && r <= 0x1f64f: // 表情符号
		return true
	case r >= 0x1f680 && r <= 0x1f6ff: // 交通和地图符号
		return true
	case r >= 0x1f700 && r <= 0x1f77f: // 炼金术符号
		return true
	case r >= 0x1f780 && r <= 0x1f7ff: // 几何扩展
		return true
	case r >= 0x1f800 && r <= 0x1f8ff: // 补充箭头与符号
		return true
	case r >= 0x1f900 && r <= 0x1f9ff: // 补充符号和象形文字
		return true
	case r >= 0x1fa00 && r <= 0x1faff: // 扩展符号和象形文字
		return true
	case r >= 0x2600 && r <= 0x26ff: // 杂项符号
		return true
	case r >= 0x2700 && r <= 0x27bf: // 装饰符号
		return true
	case r >= 0x2300 && r <= 0x23ff: // 杂项技术符号
		return true
	default:
		return false
	}
}

/****************** Telegram 相关 结束 ************************/

// answerCallbackQuery 在包级别调用，避免闭包中 bot 变量遮蔽 bot 包名
func answerCallbackQuery(ctx context.Context, b *bot.Bot, callbackQueryID string) {
	b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: callbackQueryID,
	})
}

// isNumericText 判断文本是否为纯数字（支持小数点和负号开头）
func isNumericText(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	start := 0
	if text[0] == '-' || text[0] == '+' {
		start = 1
	}
	if start >= len(text) {
		return false
	}
	hasDot := false
	for i := start; i < len(text); i++ {
		if text[i] == '.' {
			if hasDot {
				return false
			}
			hasDot = true
			continue
		}
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}
