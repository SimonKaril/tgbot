package logic

import (
	"fmt"
	"sort"
	"time"

	"git.168tzi.com/cash/common/utils"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/zeromicro/go-zero/core/logx"

	"git.168tzi.com/cash/tgbot/types/tgbot"
)

func packageBaseResponse(code int32, msg string) *tgbot.BaseResponse {
	return &tgbot.BaseResponse{
		Code:    code,
		Message: msg,
	}
}

// CheckMenuLocationsSequence 检查MenuLocations中的SortBy和Sorting是否符合要求
// 要求：
// 1. SortBy和Sorting的值必须是连续的（不能出现类似2,3,5,6中间缺少4的情况）
// 2. 同一个Sorting值最多只能有3个
func CheckMenuLocationsSequence(menuLocations []*tgbot.MenuLocation) error {
	if len(menuLocations) == 0 {
		return nil
	}

	// 检查SortBy是否连续
	sortByValues := make([]int32, 0, len(menuLocations))
	for _, loc := range menuLocations {
		sortByValues = append(sortByValues, loc.SortBy)
	}

	// 排序SortBy值
	sort.Slice(sortByValues, func(i, j int) bool {
		return sortByValues[i] < sortByValues[j]
	})

	// 检查SortBy是否连续
	for i := 1; i < len(sortByValues); i++ {
		if sortByValues[i] != sortByValues[i-1]+1 {
			return fmt.Errorf("SortBy values are discontinuous, expected %d but found %d", sortByValues[i-1]+1, sortByValues[i])
		}
	}

	// 检查Sorting是否连续
	sortingValues := make([]int32, 0, len(menuLocations))
	for _, loc := range menuLocations {
		sortingValues = append(sortingValues, loc.Sorting)
	}

	// 排序Sorting值
	sort.Slice(sortingValues, func(i, j int) bool {
		return sortingValues[i] < sortingValues[j]
	})

	// 检查Sorting是否连续
	for i := 1; i < len(sortingValues); i++ {
		if sortingValues[i] != sortingValues[i-1] && sortingValues[i] != sortingValues[i-1]+1 {
			return fmt.Errorf("Sorting values are discontinuous, expected %d but found %d", sortingValues[i-1], sortingValues[i-1]+1, sortingValues[i])
		}
	}

	// 检查每个Sorting值最多只有3个
	sortingCount := make(map[int32]int)
	for _, v := range sortingValues {
		sortingCount[v]++
		if sortingCount[v] > 3 {
			return fmt.Errorf("Sorting value %d appears more than 3 times", v)
		}
	}

	return nil
}

func FetchModelDiff(original, updated interface{}) ([]byte, []byte, error) {
	o, u, err := utils.CalculateMapDifferences(original, updated, utils.DifferenceConfig{
		FieldNamesMapping:  base.NaturalKey,
		FieldValuesMapping: base.NaturalValue,
	})
	if err != nil {
		return nil, nil, err
	}
	return o, u, nil
}

func timeParseByTimezone(startTimeStr, endTimeStr string, timezone string) (int64, int64, error) {
	// 解析时间参数
	var startTime, endTime int64
	if startTimeStr != "" && endTimeStr != "" {
		// 加载公司时区
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			logx.Errorf("timeParseByTimezone load timezone err, timezone(%s), err(%+v)", timezone, err)
			// 时区加载失败时使用 UTC
			loc = time.UTC
		}

		// 在公司时区下解析时间字符串
		startTimeParsed, err := time.ParseInLocation("2006-01-02 15:04:05", startTimeStr, loc)
		if err != nil {
			return startTime, endTime, err
		}
		endTimeParsed, err := time.ParseInLocation("2006-01-02 15:04:05", endTimeStr, loc)
		if err != nil {
			return startTime, endTime, err
		}

		// 转换为 UTC+0 时区的时间戳（毫秒）
		startTime = startTimeParsed.UTC().UnixMilli()
		endTime = endTimeParsed.UTC().UnixMilli()
	}

	return startTime, endTime, nil
}

func defaultPagination(page, pageSize int32) (int32, int32) {
	if page < 1 {
		page = 1
	}

	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

type DiffResult struct {
	Old map[string][]map[string]map[string]any `json:"old"`
	New map[string][]map[string]map[string]any `json:"new"`
}

func DiffPushContent(
	oldList []*model.TgBotPushContent,
	newList []*model.TgBotPushContent,
) DiffResult {

	result := DiffResult{
		Old: map[string][]map[string]map[string]any{},
		New: map[string][]map[string]map[string]any{},
	}

	// ---------- 构建 category map ----------
	type CategoryInfo struct {
		Name string
		Sort int32
	}

	oldCategory := map[string]CategoryInfo{}
	newCategory := map[string]CategoryInfo{}

	oldMap := map[string]*model.TgBotPushContent{}

	for _, v := range oldList {

		oldCategory[v.CategoryName] = CategoryInfo{
			Name: v.CategoryName,
			Sort: v.CategorySortOrder,
		}

		key := v.CategoryName + "_" + v.Title
		oldMap[key] = v
	}

	for _, v := range newList {

		newCategory[v.CategoryName] = CategoryInfo{
			Name: v.CategoryName,
			Sort: v.CategorySortOrder,
		}
	}

	// ---------- category diff ----------

	for name, newCat := range newCategory {

		oldCat, ok := oldCategory[name]
		if !ok {
			continue
		}

		if oldCat.Sort != newCat.Sort {

			result.Old[name] = append(result.Old[name],
				map[string]map[string]any{
					oldCat.Name: {
						base.NaturalKey["SortBy"]: oldCat.Sort,
					},
				},
			)

			result.New[name] = append(result.New[name],
				map[string]map[string]any{
					newCat.Name: {
						base.NaturalKey["SortBy"]: newCat.Sort,
					},
				},
			)
		}
	}

	// ---------- content diff ----------

	for _, newItem := range newList {

		key := newItem.CategoryName + "_" + newItem.Title

		oldItem, ok := oldMap[key]
		if !ok {
			continue
		}

		oldFields := map[string]any{}
		newFields := map[string]any{}

		if oldItem.Status != newItem.Status {
			oldFields[base.NaturalKey["Status"]] = oldItem.Status
			newFields[base.NaturalKey["Status"]] = newItem.Status
		}

		if oldItem.TitleSortOrder != newItem.TitleSortOrder {
			oldFields[base.NaturalKey["SortBy"]] = oldItem.TitleSortOrder
			newFields[base.NaturalKey["SortBy"]] = newItem.TitleSortOrder
		}

		if len(oldFields) == 0 {
			continue
		}

		category := newItem.CategoryName

		result.Old[category] = append(result.Old[category],
			map[string]map[string]any{
				newItem.Title: oldFields,
			},
		)

		result.New[category] = append(result.New[category],
			map[string]map[string]any{
				newItem.Title: newFields,
			},
		)
	}

	return result
}
