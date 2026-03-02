package workflows

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"gorm.io/datatypes"

	"git.168tzi.com/cash/common/protocol/reports"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

func loadI18nBundle() *i18n.Bundle {
	i18nBundle := i18n.NewBundle(language.English)
	i18nBundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	i18nBundle.MustLoadMessageFile("../etc/lang/en.json")
	i18nBundle.MustLoadMessageFile("../etc/lang/zh.json")
	i18nBundle.MustLoadMessageFile("../etc/lang/vi.json")
	return i18nBundle
}

func TestBuildPushMessage(t *testing.T) {
	/*
		期望输出格式：
		【C端运营数据】

		当日输赢：
		CNY：66666 | USD：555

		昨日输赢：
		CNY：66666 | USD：555

		当日充提差：
		CNY：66666 | USD：555

		昨日充提差：
		CNY：66666 | USD：555

		当日充值总额：总人数12人
		CNY：555 | 4人 | USD：200 | 10人

		昨日充值总额：总人数12人
		CNY：555 | 4人 | USD：200 | 10人

		今日首存金额/人数：总人数5人
		CNY：555 | 4人 | USD：200 | 10人

		昨日首存金额/人数：总人数6人
		CNY：555 | 4人 | USD：200 | 10人

		今日二存金额/人数：总人数10人
		CNY：555 | 4人 | USD：200 | 10人

		昨日二存金额/人数：总人数12人
		CNY：555 | 4人 | USD：200 | 10人

		今日三存金额/人数：总人数10人
		CNY：555 | 4人 | USD：200 | 10人

		昨日三存金额/人数：总人数1人
		CNY：555 | 4人 | USD：200 | 10人

		当日提款值总额/人数：总人数11人
		CNY：555 | 4人 | USD：200 | 10人

		昨日提款值总额/人数：总人数5人
		CNY：555 | 4人 | USD：200 | 10人

		当日活动彩金：总人数5人
		CNY：555 | 4人 | USD：200 | 10人

		昨日活动彩金：总人数5人
		CNY：555 | 4人 | USD：200 | 10人


		【财务数据】

		今日三方存款：
		CNY：6666 | USD：111

		昨日三方存款：
		CNY：6666 | USD：111

		今日自营存款：
		CNY：6666 | USD：111

		昨日自营存款：
		CNY：6666 | USD：111

		今日公司存款：
		CNY：6666 | USD：111

		昨日公司存款：
		CNY：6666 | USD：111


		【投注数据】

		今日投注人数：6
		昨日投注人数：2

		今日会员返水金额：
		CNY：6666 | USD：111

		昨日会员返水金额：
		CNY：6666 | USD：111

		今日代理返水金额：
		CNY：6666 | USD：111

		昨日代理返水金额：
		CNY：6666 | USD：111


		【注册登录数据】

		今日登录人数：14
		昨日登录人数：0

		今日在线最大人数：129
		昨日在线最大人数：178

		今日注册数：173
		昨日注册数：193

		今日绑定手机数：11
		昨日绑定手机数：10

		安卓今日注册：148
		安卓昨日注册：169

		ios今日注册：25
		ios昨日注册：24

	*/

	// 创建 PushContent 配置
	pushContents := []*model.TgBotPushContent{
		// C端运营数据
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "当日输赢", TitleSortOrder: 1, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日输赢", TitleSortOrder: 2, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "当日充提差", TitleSortOrder: 3, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日充提差", TitleSortOrder: 4, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "当日充值总额", TitleSortOrder: 5, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日充值总额", TitleSortOrder: 6, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "今日首存金额/人数", TitleSortOrder: 7, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日首存金额/人数", TitleSortOrder: 8, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "今日二存金额/人数", TitleSortOrder: 9, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日二存金额/人数", TitleSortOrder: 10, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "今日三存金额/人数", TitleSortOrder: 11, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日三存金额/人数", TitleSortOrder: 12, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "当日提款值总额/人数", TitleSortOrder: 13, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日提款值总额/人数", TitleSortOrder: 14, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "当日活动彩金", TitleSortOrder: 15, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryOperation, CategoryName: "C端运营数据", CategorySortOrder: 1, Title: "昨日活动彩金", TitleSortOrder: 16, Status: base.PushContentStatusEnable},
		// 财务数据
		{Category: base.PushCategoryFinancial, CategoryName: "财务数据", CategorySortOrder: 3, Title: "今日三方存款", TitleSortOrder: 1, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryFinancial, CategoryName: "财务数据", CategorySortOrder: 3, Title: "昨日三方存款", TitleSortOrder: 2, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryFinancial, CategoryName: "财务数据", CategorySortOrder: 3, Title: "今日自营存款", TitleSortOrder: 3, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryFinancial, CategoryName: "财务数据", CategorySortOrder: 3, Title: "昨日自营存款", TitleSortOrder: 4, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryFinancial, CategoryName: "财务数据", CategorySortOrder: 3, Title: "今日公司存款", TitleSortOrder: 5, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryFinancial, CategoryName: "财务数据", CategorySortOrder: 3, Title: "昨日公司存款", TitleSortOrder: 6, Status: base.PushContentStatusEnable},
		// 投注数据
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "今日投注人数", TitleSortOrder: 1, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "昨日投注人数", TitleSortOrder: 2, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "今日有效投注", TitleSortOrder: 3, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "昨日有效投注", TitleSortOrder: 4, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "今日会员返水金额", TitleSortOrder: 5, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "昨日会员返水金额", TitleSortOrder: 6, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "今日代理返水金额", TitleSortOrder: 7, Status: base.PushContentStatusEnable},
		{Category: base.PushCategoryBetting, CategoryName: "投注数据", CategorySortOrder: 2, Title: "昨日代理返水金额", TitleSortOrder: 8, Status: base.PushContentStatusEnable},
		// 注册登录数据
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "今日登录人数", TitleSortOrder: 1, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "昨日登录人数", TitleSortOrder: 2, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "今日在线最大人数", TitleSortOrder: 3, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "昨日在线最大人数", TitleSortOrder: 4, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "今日注册数", TitleSortOrder: 5, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "昨日注册数", TitleSortOrder: 6, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "今日绑定手机数", TitleSortOrder: 7, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "昨日绑定手机数", TitleSortOrder: 8, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "安卓今日注册", TitleSortOrder: 9, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "安卓昨日注册", TitleSortOrder: 10, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "ios今日注册", TitleSortOrder: 11, Status: base.Switch_On},
		{Category: base.PushCategoryRegisterLogin, CategoryName: "注册登录数据", CategorySortOrder: 4, Title: "ios昨日注册", TitleSortOrder: 12, Status: base.Switch_On},
	}

	pushExtra := &model.TgBotPushExtra{
		PushContent: datatypes.NewJSONType(pushContents),
	}

	// 创建运营数据
	operationData := &reports.GetOperationStatsForBotResponse{
		// 当日输赢
		// TodayWinLoss: []*reports.AmountInfo{
		// 	{Currency: "CNY", Amount: "66666"},
		// 	{Currency: "USD", Amount: "555"},
		// 	{Currency: "VND", Amount: "66666"},
		// },
		// 昨日输赢
		YesterdayWinLoss: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "66666"},
			{Currency: "USD", Amount: "555"},
			{Currency: "VND", Amount: "66666"},
		},
		// 当日充提差
		TodayDepositWithdrawDiff: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "66666"},
			{Currency: "USD", Amount: "555"},
		},
		// 昨日充提差
		YesterdayDepositWithdrawDiff: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "66666"},
			{Currency: "USD", Amount: "555"},
		},
		// 当日充值总额
		TodayDepositTotal: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555"},
			{Currency: "USD", Amount: "200"},
		},
		// 昨日充值总额
		YesterdayDepositTotal: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555"},
			{Currency: "USD", Amount: "200"},
		},
		// 今日首存金额/人数
		TodayFirstDeposit: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 1},
		},
		// 昨日首存金额/人数
		YesterdayFirstDeposit: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 2},
		},
		// 今日二存金额/人数
		TodaySecondDeposit: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 6},
		},
		// 昨日二存金额/人数
		YesterdaySecondDeposit: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 8},
		},
		// 今日三存金额/人数
		TodayThirdDeposit: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 6},
		},
		// 昨日三存金额/人数
		YesterdayThirdDeposit: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 1},
		},
		// 当日提款值总额/人数
		TodayWithdrawTotal: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 7},
		},
		// 昨日提款值总额/人数
		YesterdayWithdrawTotal: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 1},
		},
		// 当日活动彩金
		TodayActivityBonus: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 1},
		},
		// 昨日活动彩金
		YesterdayActivityBonus: []*reports.AmountWithCountInfo{
			{Currency: "CNY", Amount: "555", Count: 4},
			{Currency: "USD", Amount: "200", Count: 1},
		},
		// 财务数据
		TodayThirdPartyDeposit: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		YesterdayThirdPartyDeposit: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		TodaySelfOperatedDeposit: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		YesterdaySelfOperatedDeposit: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		TodayCompanyDeposit: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		YesterdayCompanyDeposit: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		// 投注数据
		TodayBetUserCount:     6,
		YesterdayBetUserCount: 2,
		TodayMemberRebateAmount: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		YesterdayMemberRebateAmount: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		TodayEffectiveBet: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		YesterdayEffectiveBet: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		TodayAgentRebateAmount: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		YesterdayAgentRebateAmount: []*reports.AmountInfo{
			{Currency: "CNY", Amount: "6666"},
			{Currency: "USD", Amount: "111"},
		},
		// 注册登录数据
		TodayLoginUserCount:               14,
		YesterdayLoginUserCount:           0,
		TodayMaxOnlineUserCount:           129,
		YesterdayMaxOnlineUserCount:       178,
		TodayRegisterUserCount:            173,
		YesterdayRegisterUserCount:        193,
		TodayBindPhoneUserCount:           11,
		YesterdayBindPhoneUserCount:       10,
		TodayAndroidRegisterUserCount:     148,
		YesterdayAndroidRegisterUserCount: 169,
		TodayIosRegisterUserCount:         25,
		YesterdayIosRegisterUserCount:     24,
	}

	i18nBundle := loadI18nBundle()
	ctx := context.Background()
	result := buildPushMessage(ctx, pushExtra, operationData, []string{"CNY", "USD", "VND"}, i18nBundle, language.Chinese.String())

	// 打印结果用于调试
	t.Logf("Generated message:\n%s", result)
	fmt.Println(result)

	// 验证结果包含关键内容
	if result == "" {
		t.Error("buildPushMessage returned empty string")
	}

	// // 验证包含各个分类
	// if !strings.Contains(result, "【运营数据】") && !strings.Contains(result, "【C端运营数据】") {
	// 	t.Error("result should contain 运营数据 category")
	// }
	// if !strings.Contains(result, "【财务数据】") {
	// 	t.Error("result should contain 财务数据 category")
	// }
	// if !strings.Contains(result, "【投注数据】") {
	// 	t.Error("result should contain 投注数据 category")
	// }
	// if !strings.Contains(result, "【注册登录数据】") {
	// 	t.Error("result should contain 注册登录数据 category")
	// }

	// // 验证包含关键数据
	// if !strings.Contains(result, "当日输赢") {
	// 	t.Error("result should contain 当日输赢")
	// }
	// if !strings.Contains(result, "CNY：66666") {
	// 	t.Error("result should contain CNY amount")
	// }
	// if !strings.Contains(result, "今日投注人数：6") {
	// 	t.Error("result should contain 今日投注人数：6")
	// }
	// if !strings.Contains(result, "今日登录人数：14") {
	// 	t.Error("result should contain 今日登录人数：14")
	// }
}
