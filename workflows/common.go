package workflows

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"git.168tzi.com/cash/common/protocol/reports"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/samber/lo"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type WorkflowArgs struct {
	PushCycle    int32  `json:"push_cycle"`
	PushTimeZone string `json:"push_time_zone"`
	PushTime     int32  `json:"push_time"`
}

type PushCategory struct {
	Category          int32          `json:"category"`
	CategoryName      string         `json:"category_name"`
	CategorySortOrder int32          `json:"category_sort_order"`
	Contents          []*PushContent `json:"contents"`
}

type PushContent struct {
	Title  string      `json:"title"`
	Status int32       `json:"status"`
	Sort   int32       `json:"sort"`
	Data   []*DataItem `json:"data"`
	Total  int32       `json:"total"`
}

type DataItem struct {
	Currency  string `json:"currency"`  // 币种
	Amount    string `json:"amount"`    // 金额
	UserCount int32  `json:"userCount"` // 用户数量
}

func GetTgbotPushTraceId(pushCycle int32, pushTimeZone string, pushTime int32) string {
	return fmt.Sprintf("tgbot-push-%d-%s-%d", pushCycle, pushTimeZone, pushTime)
}

func GetTraceCtxFromTraceId(traceId string) context.Context {
	return logx.ContextWithFields(context.Background(), logx.LogField{Key: "trace", Value: traceId})
}

func GetTgbotPushScheduleID(pushCycle int32, pushTimeZone string, pushTime int32) string {
	return fmt.Sprintf("tgbot-push-schedule-%d-%s-%d", pushCycle, pushTimeZone, pushTime)
}

func GetTgbotPushWorkflowID(pushCycle int32, pushTimeZone string, pushTime int32) string {
	return fmt.Sprintf("tgbot-push-workflow-%d-%s-%d-%d", pushCycle, pushTimeZone, pushTime, time.Now().UnixMilli())
}

func buildPushMessage(ctx context.Context, pushExtra *model.TgBotPushExtra, operationData *reports.GetOperationStatsForBotResponse, openCurrency []string, i18nBundle *i18n.Bundle, userLang string) string {
	if pushExtra == nil {
		logx.WithContext(ctx).Errorf("push extra is nil")
		return ""
	}
	if operationData == nil {
		logx.WithContext(ctx).Errorf("operation data is nil")
		return ""
	}

	logx.WithContext(ctx).Infof("build push message, push extra: %+v, operation data: %+v, ", pushExtra, operationData)

	var (
		categoryMap = make(map[int32]*PushCategory)
	)

	filledOperationData := fillOperationData(pushExtra.PushContent.Data(), operationData, openCurrency)
	if filledOperationData != nil && len(filledOperationData.Contents) > 0 {
		categoryMap[base.PushCategoryOperation] = filledOperationData
	}
	filledFinancialData := fillFinancialData(pushExtra.PushContent.Data(), operationData, openCurrency)
	if filledFinancialData != nil && len(filledFinancialData.Contents) > 0 {
		categoryMap[base.PushCategoryFinancial] = filledFinancialData
	}
	filledBettingData := fillBettingData(pushExtra.PushContent.Data(), operationData, openCurrency)
	if filledBettingData != nil && len(filledBettingData.Contents) > 0 {
		categoryMap[base.PushCategoryBetting] = filledBettingData
	}
	filledRegisterLoginData := fillRegisterLoginData(pushExtra.PushContent.Data(), operationData)
	if filledRegisterLoginData != nil && len(filledRegisterLoginData.Contents) > 0 {
		categoryMap[base.PushCategoryRegisterLogin] = filledRegisterLoginData
	}

	categories := lo.MapToSlice(categoryMap, func(key int32, value *PushCategory) *PushCategory {
		return value
	})

	return convertToText(categories, i18nBundle, userLang)
}

func fillOperationData(modelPushContents []*model.TgBotPushContent, operationData *reports.GetOperationStatsForBotResponse, openCurrency []string) *PushCategory {
	var (
		categoryMap       = &PushCategory{}
		categoryName      = base.OperationDataCategoryTitle
		contentMap        = make(map[string]*PushContent)
		categorySortOrder = int32(0)
	)

	for _, item := range modelPushContents {
		if item.CategoryName != categoryName || item.Status != base.PushContentStatusEnable {
			continue
		}
		contentMap[item.Title] = &PushContent{
			Title:  item.Title,
			Status: item.Status,
			Sort:   item.TitleSortOrder,
		}
		categorySortOrder = item.CategorySortOrder
	}

	if len(contentMap) == 0 {
		return categoryMap
	}

	categoryMap = &PushCategory{
		Category:          base.PushCategoryOperation,
		CategoryName:      categoryName,
		CategorySortOrder: categorySortOrder,
		Contents:          make([]*PushContent, 0),
	}

	// 当日输赢
	if contentMap[base.OperationDataTodayWinLossTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayWinLoss))
		for _, v := range operationData.TodayWinLoss {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayWinLossTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayWinLossTitle].Sort,
			Data:   data,
		})
	}

	// 昨日输赢
	if contentMap[base.OperationDataYesterdayWinLossTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayWinLoss))
		for _, v := range operationData.YesterdayWinLoss {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayWinLossTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayWinLossTitle].Sort,
			Data:   data,
		})
	}

	// 当日充提差
	if contentMap[base.OperationDataTodayDepositWithdrawDiffTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayDepositWithdrawDiff))
		for _, v := range operationData.TodayDepositWithdrawDiff {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayDepositWithdrawDiffTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayDepositWithdrawDiffTitle].Sort,
			Data:   data,
		})
	}

	// 昨日充提差
	if contentMap[base.OperationDataYesterdayDepositWithdrawDiffTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayDepositWithdrawDiff))
		for _, v := range operationData.YesterdayDepositWithdrawDiff {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayDepositWithdrawDiffTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayDepositWithdrawDiffTitle].Sort,
			Data:   data,
		})
	}

	// 当日充值总额
	if contentMap[base.OperationDataTodayDepositTotalTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayDepositTotal))
		var totalUserCount int32
		for _, v := range operationData.TodayDepositTotal {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayDepositTotalTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayDepositTotalTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 昨日充值总额
	if contentMap[base.OperationDataYesterdayDepositTotalTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayDepositTotal))
		var totalUserCount int32
		for _, v := range operationData.YesterdayDepositTotal {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayDepositTotalTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayDepositTotalTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 今日首存金额/人数
	if contentMap[base.OperationDataTodayFirstDepositTitle] != nil {
		data := make([]*DataItem, 0)
		var totalUserCount int32
		for _, v := range operationData.TodayFirstDeposit {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayFirstDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayFirstDepositTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 昨日首存金额/人数
	if contentMap[base.OperationDataYesterdayFirstDepositTitle] != nil {
		data := make([]*DataItem, 0)
		var totalUserCount int32
		for _, v := range operationData.YesterdayFirstDeposit {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayFirstDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayFirstDepositTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 今日二存金额/人数
	if contentMap[base.OperationDataTodaySecondDepositTitle] != nil {
		data := make([]*DataItem, 0)
		var totalUserCount int32
		for _, v := range operationData.TodaySecondDeposit {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodaySecondDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodaySecondDepositTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 昨日二存金额/人数
	if contentMap[base.OperationDataYesterdaySecondDepositTitle] != nil {
		data := make([]*DataItem, 0)
		var totalUserCount int32
		for _, v := range operationData.YesterdaySecondDeposit {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdaySecondDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdaySecondDepositTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 今日三存金额/人数
	if contentMap[base.OperationDataTodayThirdDepositTitle] != nil {
		data := make([]*DataItem, 0)
		var totalUserCount int32
		for _, v := range operationData.TodayThirdDeposit {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayThirdDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayThirdDepositTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 昨日三存金额/人数
	if contentMap[base.OperationDataYesterdayThirdDepositTitle] != nil {
		data := make([]*DataItem, 0)
		var totalUserCount int32
		for _, v := range operationData.YesterdayThirdDeposit {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayThirdDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayThirdDepositTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 当日提款值总额/人数
	if contentMap[base.OperationDataTodayWithdrawTotalTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayWithdrawTotal))
		var totalUserCount int32
		for _, v := range operationData.TodayWithdrawTotal {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayWithdrawTotalTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayWithdrawTotalTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 昨日提款值总额/人数
	if contentMap[base.OperationDataYesterdayWithdrawTotalTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayWithdrawTotal))
		var totalUserCount int32
		for _, v := range operationData.YesterdayWithdrawTotal {
			if v != nil {
				userCount := int32(v.Count)
				totalUserCount += userCount
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: userCount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayWithdrawTotalTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayWithdrawTotalTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 当日活动彩金
	if contentMap[base.OperationDataTodayActivityBonusTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayActivityBonus))
		var totalUserCount int32
		for _, v := range operationData.TodayActivityBonus {
			if v != nil {
				totalUserCount += int32(v.Count)
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: int32(v.Count),
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataTodayActivityBonusTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataTodayActivityBonusTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	// 昨日活动彩金
	if contentMap[base.OperationDataYesterdayActivityBonusTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayActivityBonus))
		var totalUserCount int32
		for _, v := range operationData.YesterdayActivityBonus {
			if v != nil {
				totalUserCount += int32(v.Count)
				data = append(data, &DataItem{
					Currency:  v.Currency,
					Amount:    v.Amount,
					UserCount: int32(v.Count),
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.OperationDataYesterdayActivityBonusTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.OperationDataYesterdayActivityBonusTitle].Sort,
			Data:   data,
			Total:  totalUserCount,
		})
	}

	return categoryMap
}

func fillFinancialData(modelPushContents []*model.TgBotPushContent, operationData *reports.GetOperationStatsForBotResponse, openCurrency []string) *PushCategory {
	var (
		categoryMap       = &PushCategory{}
		categoryName      = base.FinancialDataCategoryTitle
		contentMap        = make(map[string]*PushContent)
		categorySortOrder = int32(0)
	)

	for _, item := range modelPushContents {
		if item.CategoryName != categoryName || item.Status != base.PushContentStatusEnable {
			continue
		}
		contentMap[item.Title] = &PushContent{
			Title:  item.Title,
			Status: item.Status,
			Sort:   item.TitleSortOrder,
		}
		categorySortOrder = item.CategorySortOrder
	}

	if len(contentMap) == 0 {
		return categoryMap
	}

	categoryMap = &PushCategory{
		Category:          base.PushCategoryFinancial,
		CategoryName:      categoryName,
		CategorySortOrder: categorySortOrder,
		Contents:          make([]*PushContent, 0),
	}

	// 今日三方存款
	if contentMap[base.FinancialDataTodayThirdPartyDepositTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayThirdPartyDeposit))
		for _, v := range operationData.TodayThirdPartyDeposit {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.FinancialDataTodayThirdPartyDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.FinancialDataTodayThirdPartyDepositTitle].Sort,
			Data:   data,
		})
	}

	// 昨日三方存款
	if contentMap[base.FinancialDataYesterdayThirdPartyDepositTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayThirdPartyDeposit))
		for _, v := range operationData.YesterdayThirdPartyDeposit {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.FinancialDataYesterdayThirdPartyDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.FinancialDataYesterdayThirdPartyDepositTitle].Sort,
			Data:   data,
		})
	}

	// 今日自营存款
	if contentMap[base.FinancialDataTodaySelfDepositTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodaySelfOperatedDeposit))
		for _, v := range operationData.TodaySelfOperatedDeposit {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.FinancialDataTodaySelfDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.FinancialDataTodaySelfDepositTitle].Sort,
			Data:   data,
		})
	}

	// 昨日自营存款
	if contentMap[base.FinancialDataYesterdaySelfDepositTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdaySelfOperatedDeposit))
		for _, v := range operationData.YesterdaySelfOperatedDeposit {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.FinancialDataYesterdaySelfDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.FinancialDataYesterdaySelfDepositTitle].Sort,
			Data:   data,
		})
	}

	// 今日公司存款
	if contentMap[base.FinancialDataTodayCompanyDepositTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayCompanyDeposit))
		for _, v := range operationData.TodayCompanyDeposit {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.FinancialDataTodayCompanyDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.FinancialDataTodayCompanyDepositTitle].Sort,
			Data:   data,
		})
	}

	// 昨日公司存款
	if contentMap[base.FinancialDataYesterdayCompanyDepositTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayCompanyDeposit))
		for _, v := range operationData.YesterdayCompanyDeposit {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.FinancialDataYesterdayCompanyDepositTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.FinancialDataYesterdayCompanyDepositTitle].Sort,
			Data:   data,
		})
	}

	return categoryMap
}

func fillBettingData(modelPushContents []*model.TgBotPushContent, operationData *reports.GetOperationStatsForBotResponse, openCurrency []string) *PushCategory {
	var (
		categoryMap       = &PushCategory{}
		categoryName      = base.BettingDataCategoryTitle
		contentMap        = make(map[string]*PushContent)
		categorySortOrder = int32(0)
	)

	for _, item := range modelPushContents {
		if item.CategoryName != categoryName || item.Status != base.PushContentStatusEnable {
			continue
		}
		contentMap[item.Title] = &PushContent{
			Title:  item.Title,
			Status: item.Status,
			Sort:   item.TitleSortOrder,
		}
		categorySortOrder = item.CategorySortOrder
	}

	if len(contentMap) == 0 {
		return categoryMap
	}

	categoryMap = &PushCategory{
		Category:          base.PushCategoryBetting,
		CategoryName:      categoryName,
		CategorySortOrder: categorySortOrder,
		Contents:          make([]*PushContent, 0),
	}

	// 今日投注人数
	if contentMap[base.BettingDataTodayUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataTodayUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataTodayUserCountTitle].Sort,
			Total:  int32(operationData.TodayBetUserCount),
		})
	}

	// 昨日投注人数
	if contentMap[base.BettingDataYesterdayUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataYesterdayUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataYesterdayUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayBetUserCount),
		})
	}

	// 今日有效投注
	if contentMap[base.BettingDataTodayValidBetTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayEffectiveBet))
		for _, v := range operationData.TodayEffectiveBet {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataTodayValidBetTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataTodayValidBetTitle].Sort,
			Data:   data,
		})
	}

	// 昨日有效投注
	if contentMap[base.BettingDataYesterdayValidBetTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayEffectiveBet))
		for _, v := range operationData.YesterdayEffectiveBet {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataYesterdayValidBetTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataYesterdayValidBetTitle].Sort,
			Data:   data,
		})
	}

	// 今日会员退水金额
	if contentMap[base.BettingDataTodayRebateAmountTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.GetTodayMemberRebateAmount()))
		for _, v := range operationData.TodayMemberRebateAmount {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataTodayRebateAmountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataTodayRebateAmountTitle].Sort,
			Data:   data,
		})
	}

	// 昨日会员退水金额
	if contentMap[base.BettingDataYesterdayRebateAmountTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.GetYesterdayMemberRebateAmount()))
		for _, v := range operationData.YesterdayMemberRebateAmount {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataYesterdayRebateAmountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataYesterdayRebateAmountTitle].Sort,
			Data:   data,
		})
	}

	// 今日代理返水金额
	if contentMap[base.BettingDataTodayAgentRebateAmountTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.TodayAgentRebateAmount))
		for _, v := range operationData.TodayAgentRebateAmount {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataTodayAgentRebateAmountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataTodayAgentRebateAmountTitle].Sort,
			Data:   data,
		})
	}

	// 昨日代理返水金额
	if contentMap[base.BettingDataYesterdayAgentRebateAmountTitle] != nil {
		data := make([]*DataItem, 0, len(operationData.YesterdayAgentRebateAmount))
		for _, v := range operationData.YesterdayAgentRebateAmount {
			if v != nil {
				data = append(data, &DataItem{
					Currency: v.Currency,
					Amount:   v.Amount,
				})
			}
		}
		data = fillDefaultDataFromOpenCurrency(data, openCurrency)
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.BettingDataYesterdayAgentRebateAmountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.BettingDataYesterdayAgentRebateAmountTitle].Sort,
			Data:   data,
		})
	}

	return categoryMap
}

func fillRegisterLoginData(modelPushContents []*model.TgBotPushContent, operationData *reports.GetOperationStatsForBotResponse) *PushCategory {
	var (
		categoryMap       = &PushCategory{}
		categoryName      = base.RegisterLoginDataCategoryTitle
		contentMap        = make(map[string]*PushContent)
		categorySortOrder = int32(0)
	)

	for _, item := range modelPushContents {
		if item.CategoryName != categoryName || item.Status != base.PushContentStatusEnable {
			continue
		}

		if item.Status == base.Switch_On {
			contentMap[item.Title] = &PushContent{
				Title:  item.Title,
				Status: item.Status,
				Sort:   item.TitleSortOrder,
			}
		}

		categorySortOrder = item.CategorySortOrder
	}
	if len(contentMap) == 0 {
		return categoryMap
	}

	categoryMap = &PushCategory{
		Category:          base.PushCategoryRegisterLogin,
		CategoryName:      categoryName,
		CategorySortOrder: categorySortOrder,
		Contents:          make([]*PushContent, 0),
	}

	// 今日登录人数
	if contentMap[base.RegisterLoginDataTodayLoginUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataTodayLoginUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataTodayLoginUserCountTitle].Sort,
			Total:  int32(operationData.TodayLoginUserCount),
		})
	}

	// 昨日登录人数
	if contentMap[base.RegisterLoginDataYesterdayLoginUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataYesterdayLoginUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataYesterdayLoginUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayLoginUserCount),
		})
	}

	// 今日在线最大人数
	if contentMap[base.RegisterLoginDataTodayMaxOnlineUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataTodayMaxOnlineUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataTodayMaxOnlineUserCountTitle].Sort,
			Total:  int32(operationData.TodayMaxOnlineUserCount),
		})
	}

	// 昨日在线最大人数
	if contentMap[base.RegisterLoginDataYesterdayMaxOnlineUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataYesterdayMaxOnlineUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataYesterdayMaxOnlineUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayMaxOnlineUserCount),
		})
	}

	// 今日注册数
	if contentMap[base.RegisterLoginDataTodayRegisterUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataTodayRegisterUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataTodayRegisterUserCountTitle].Sort,
			Total:  int32(operationData.TodayRegisterUserCount),
		})
	}

	// 昨日注册数
	if contentMap[base.RegisterLoginDataYesterdayRegisterUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataYesterdayRegisterUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataYesterdayRegisterUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayRegisterUserCount),
		})
	}

	// 今日绑定手机数
	if contentMap[base.RegisterLoginDataTodayBindPhoneUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataTodayBindPhoneUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataTodayBindPhoneUserCountTitle].Sort,
			Total:  int32(operationData.TodayBindPhoneUserCount),
		})
	}

	// 昨日绑定手机数
	if contentMap[base.RegisterLoginDataYesterdayBindPhoneUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataYesterdayBindPhoneUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataYesterdayBindPhoneUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayBindPhoneUserCount),
		})
	}

	// 安卓今日注册
	if contentMap[base.RegisterLoginDataTodayAndroidRegisterUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataTodayAndroidRegisterUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataTodayAndroidRegisterUserCountTitle].Sort,
			Total:  int32(operationData.TodayAndroidRegisterUserCount),
		})
	}

	// 安卓昨日注册
	if contentMap[base.RegisterLoginDataYesterdayAndroidRegisterUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataYesterdayAndroidRegisterUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataYesterdayAndroidRegisterUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayAndroidRegisterUserCount),
		})
	}

	// ios今日注册
	if contentMap[base.RegisterLoginDataTodayIosRegisterUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataTodayIosRegisterUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataTodayIosRegisterUserCountTitle].Sort,
			Total:  int32(operationData.TodayIosRegisterUserCount),
		})
	}

	// ios昨日注册
	if contentMap[base.RegisterLoginDataYesterdayIosRegisterUserCountTitle] != nil {
		categoryMap.Contents = append(categoryMap.Contents, &PushContent{
			Title:  base.RegisterLoginDataYesterdayIosRegisterUserCountTitle,
			Status: base.PushContentStatusEnable,
			Sort:   contentMap[base.RegisterLoginDataYesterdayIosRegisterUserCountTitle].Sort,
			Total:  int32(operationData.YesterdayIosRegisterUserCount),
		})
	}

	return categoryMap
}

func titleLangFormat(i18nBundle *i18n.Bundle, userLang string, title string) string {
	titleKey := base.TitleKeyMap[title]
	if titleKey == "" {
		return title
	}
	return i18n.NewLocalizer(i18nBundle, userLang).MustLocalize(&i18n.LocalizeConfig{
		MessageID: titleKey,
	})
}

// ConvertToText 将结构体转换为目标字符串
func convertToText(categories []*PushCategory, i18nBundle *i18n.Bundle, userLang string) string {
	if len(categories) == 0 {
		return ""
	}

	// 1️⃣ 外层排序（降序）
	sort.Slice(categories, func(i, j int) bool {
		return categories[i].CategorySortOrder < categories[j].CategorySortOrder
	})

	var builder strings.Builder

	for _, category := range categories {
		if category == nil {
			continue
		}

		// 分类标题
		categoryName := titleLangFormat(i18nBundle, userLang, category.CategoryName)
		builder.WriteString(fmt.Sprintf("【%s】\n", categoryName))

		if len(category.Contents) == 0 {
			builder.WriteString("\n")
			continue
		}

		// 2️⃣ 内层排序（降序）
		sort.Slice(category.Contents, func(i, j int) bool {
			return category.Contents[i].Sort < category.Contents[j].Sort
		})

		for _, content := range category.Contents {
			if content == nil {
				continue
			}

			// 内容标题
			title := titleLangFormat(i18nBundle, userLang, content.Title)
			if len(content.Data) == 0 && content.Total >= 0 {
				// 只有 Total 没有 Data 的情况
				needFillPerson := needFillPersonSuffix(content)
				if needFillPerson {
					personSuffix := titleLangFormat(i18nBundle, userLang, base.TotalUserCountSuffix)
					builder.WriteString(fmt.Sprintf("%s：%d%s\n", title, content.Total, personSuffix))
				} else {
					builder.WriteString(fmt.Sprintf("%s：%d\n", title, content.Total))
				}
			} else if len(content.Data) > 0 {
				// 有 Data 的情况
				titleLine := title
				needFill := needFillUserCountSuffix(content)
				if content.Total >= 0 {
					if needFill {
						totalUserCount := titleLangFormat(i18nBundle, userLang, base.TotaUserCount)
						totalUserCountSuffix := titleLangFormat(i18nBundle, userLang, base.TotalUserCountSuffix)
						titleLine = fmt.Sprintf("%s：%s%d%s", title, totalUserCount, content.Total, totalUserCountSuffix)
					} else {
						titleLine = fmt.Sprintf("%s：%d", title, content.Total)
					}
				}
				builder.WriteString(fmt.Sprintf("%s：\n", titleLine))

				// 每行最多两个币种
				for i := 0; i < len(content.Data); i += 2 {

					line := formatDataItem(content.Data[i], i18nBundle, userLang, needFill)

					// 第二个币种
					if i+1 < len(content.Data) {
						line += " | " + formatDataItem(content.Data[i+1], i18nBundle, userLang, needFill)
					}

					builder.WriteString(line + "\n")
				}
			} else {
				// 既没有 Data 也没有 Total，只输出标题
				title := titleLangFormat(i18nBundle, userLang, content.Title)
				builder.WriteString(fmt.Sprintf("%s：%s\n", title, "0"))
			}
		}

		builder.WriteString("\n")
	}

	return builder.String()
}

// 格式化单个币种
func formatDataItem(item *DataItem, i18nBundle *i18n.Bundle, userLang string, needFillUserCountSuffix bool) string {
	if item == nil {
		return ""
	}

	currency, amount := formatMoney(item.Currency, item.Amount)

	totalUserCountSuffix := titleLangFormat(i18nBundle, userLang, base.TotalUserCountSuffix)
	if item.UserCount >= 0 && needFillUserCountSuffix {
		return fmt.Sprintf("%s：%s | %d%s",
			currency,
			amount,
			item.UserCount,
			totalUserCountSuffix,
		)
	}

	return fmt.Sprintf("%s：%s",
		currency,
		amount,
	)
}

func formatMoney(currency string, amount string) (string, string) {
	if currency != base.CurrencyVND {
		return currency, amount
	}

	currency = base.CurrencyKVND

	f, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return currency, amount
	}

	p := message.NewPrinter(language.English)
	return currency, p.Sprintf("%.2f", f)
}

func fillDefaultDataFromOpenCurrency(data []*DataItem, openCurrency []string) []*DataItem {
	existCurrency := make(map[string]bool)
	for _, item := range data {
		if item == nil {
			continue
		}
		if slices.Contains(openCurrency, item.Currency) {
			existCurrency[item.Currency] = true
			continue
		}
	}

	openCurrency = lo.Uniq(openCurrency)
	currencyMap := make(map[string]string)
	for _, currency := range openCurrency {
		currencyMap[currency] = "0"

		if !existCurrency[currency] {
			data = append(data, &DataItem{
				Currency: currency,
				Amount:   "0",
			})
		}
	}

	return data
}

func needFillUserCountSuffix(content *PushContent) bool {
	noNeedUserCountSuffix := []string{
		base.FinancialDataTodayCompanyDepositTitle,
		base.FinancialDataYesterdayCompanyDepositTitle,
		base.FinancialDataTodayThirdPartyDepositTitle,
		base.FinancialDataYesterdayThirdPartyDepositTitle,
		base.FinancialDataTodaySelfDepositTitle,
		base.FinancialDataYesterdaySelfDepositTitle,

		base.BettingDataTodayAgentRebateAmountTitle,
		base.BettingDataYesterdayAgentRebateAmountTitle,
		base.BettingDataTodayRebateAmountTitle,
		base.BettingDataYesterdayRebateAmountTitle,
		base.BettingDataTodayValidBetTitle,
		base.BettingDataYesterdayValidBetTitle,

		base.OperationDataTodayWinLossTitle,
		base.OperationDataYesterdayWinLossTitle,
		base.OperationDataTodayDepositWithdrawDiffTitle,
		base.OperationDataYesterdayDepositWithdrawDiffTitle,
		base.OperationDataTodayDepositTotalTitle,
		base.OperationDataYesterdayDepositTotalTitle,
	}
	return !slices.Contains(noNeedUserCountSuffix, content.Title)
}

func needFillPersonSuffix(content *PushContent) bool {
	noNeedPersionSuffix := []string{
		base.RegisterLoginDataTodayBindPhoneUserCountTitle,
		base.RegisterLoginDataYesterdayBindPhoneUserCountTitle,
		base.RegisterLoginDataYesterdayAndroidRegisterUserCountTitle,
		base.RegisterLoginDataYesterdayIosRegisterUserCountTitle,
		base.RegisterLoginDataTodayIosRegisterUserCountTitle,
		base.RegisterLoginDataTodayAndroidRegisterUserCountTitle,
	}
	return slices.Contains(noNeedPersionSuffix, content.Title)
}
