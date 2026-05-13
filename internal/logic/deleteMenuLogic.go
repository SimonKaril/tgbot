package logic

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"git.168tzi.com/cash/common/mq/mqLogic"
	"git.168tzi.com/cash/common/mq/mqMsg"
	"git.168tzi.com/cash/common/protocol/opsLog"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/dao/model"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMenuLogic {
	return &DeleteMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除菜单
func (l *DeleteMenuLogic) DeleteMenu(in *tgbot.DeleteMenuRequest) (*tgbot.BaseResponse, error) {
	if in == nil || in.MenuId <= 0 || in.CompanyId <= 0 || in.UserId == 0 {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu param error in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}

	operatorInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || operatorInfo == nil {
		logx.WithContext(l.ctx).Errorf("DeleteMenuLogic.DeleteMenu get operator info err: %+v", err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 判断tgbot是否存在
	tgbotInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu failed to find xbot companyId(%d) agentId(%d) botId(%d) err(%+v)", in.CompanyId, in.AgentId, in.BotId, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 获取所有菜单
	allMenus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyIdAndAgentId(l.ctx, in.CompanyId, in.AgentId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu failed to find menu companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 找到要删除的菜单
	var menuToDelete *model.TgBotMenu
	found := false
	for _, v := range *allMenus {
		if v.ID == in.MenuId {
			tmp := v // 创建副本
			menuToDelete = &tmp
			found = true
			break
		}
	}

	if !found {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu failed to find menu with id(%d)", in.MenuId)
		return packageBaseResponse(svcErr.SvcErrorNoRecord, svcErr.ErrorNoRecordTxt), nil
	}

	if menuToDelete.CompanyID != in.CompanyId {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu info.CompanyID(%d) != in.CompanyId(%d)", menuToDelete.CompanyID, in.CompanyId)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	// 处理sortOrder的重排序
	sortOrderUpdates := l.handleSortOrderRearrangement(allMenus, menuToDelete)

	// 处理sortBy的重排序
	sortByUpdates := l.handleSortByRearrangement(allMenus, menuToDelete)

	// 合并需要更新的菜单
	menusToUpdate := l.mergeMenusToUpdate(sortOrderUpdates, sortByUpdates)

	// 批量更新菜单
	if len(menusToUpdate) > 0 {
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateMenus(l.ctx, &menusToUpdate)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu UpdateMenus failed to update menus err(%+v) infos(%+v)", err, menusToUpdate)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
	}

	// 删除前先收集递归子树（用于失效缓存）
	var recursiveIds, recursiveParentIds []int64
	if menuToDelete.Type == base.MenuTypeSubMenu {
		recursiveIds, recursiveParentIds = l.collectSubTree(allMenus, in.MenuId)
	}

	// 处理菜单内容删除
	if menuToDelete.Type == base.MenuTypeSubMenu {
		// 删除所有子菜单
		err = l.svcCtx.DBOperator.TgBotMenusDao.DeleteSubMenusRecursively(l.ctx, in.MenuId)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu DeleteSubMenusRecursively failed to delete sub menus err(%+v) menuId(%d)", err, in.MenuId)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	} else {
		// 信息、链接菜单直接删除内容
		err = l.svcCtx.DBOperator.TgBotMenuContentsDao.DeleteByMenuID(l.ctx, in.MenuId)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu DeleteByMenuID failed to delete menu content err(%+v) menuId(%d)", err, in.MenuId)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	}

	// 删除充值配置（菜单类型为充值时）
	if menuToDelete.Type == base.MenuTypeTopup {
		err = l.svcCtx.DBOperator.TgBotRechargeCfgDao.SoftDeleteByMenuID(l.ctx, in.MenuId, in.UserId)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu SoftDeleteByMenuID failed to delete recharge configs err(%+v) menuId(%d)", err, in.MenuId)
			// 不返回错误，继续删除菜单
		}
	}

	// 删除菜单本身
	err = l.svcCtx.DBOperator.TgBotMenusDao.Delete(l.ctx, in.MenuId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu Delete failed to delete menu err(%+v) menuId(%d)", err, in.MenuId)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 更新tgbot信息
	tgbotInfo.UpdateBy = in.UserId
	tgbotInfo.UpdateByAccount = operatorInfo.User.Account
	tgbotInfo.UpdatedAt = time.Now().UnixMilli()
	err = l.svcCtx.DBOperator.TgBotTokensDao.UpdateToken(l.ctx, *tgbotInfo)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu UpdateToken failed to update tgbot info err(%+v) tgbotInfo(%+v)", err, tgbotInfo)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 失效缓存：删除菜单 → 失效 item + 父级 children 索引 + all 索引（含递归子树）
	if l.svcCtx.MenuCacheSync != nil {
		// bot info 也变更（UpdatedAt/UpdateBy）
		l.svcCtx.MenuCacheSync.InvalidateBotInfo(l.ctx, tgbotInfo.BotToken)
		l.svcCtx.MenuCacheSync.InvalidateOnDelete(l.ctx, menuToDelete, recursiveIds, recursiveParentIds)
		// 排序变化的同级菜单 item 也一并失效
		if len(menusToUpdate) > 0 {
			rankIds := make([]int64, 0, len(menusToUpdate))
			for _, m := range menusToUpdate {
				rankIds = append(rankIds, m.ID)
			}
			l.svcCtx.MenuCacheSync.InvalidateMenuItems(l.ctx, rankIds)
		}
	}

	// 记录操作日志
	go l.recordOperationLog(menuToDelete, in.UserId)

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

// collectSubTree BFS 收集 rootId 下的所有子树菜单 ID 与可能存在的 parent 节点 ID（用于失效 children 索引）
// 返回值：subTreeIds 不含 rootId；parentIds 是子树中所有作为 parent 的节点 id（可能存在 children 索引）
func (l *DeleteMenuLogic) collectSubTree(allMenus *[]model.TgBotMenu, rootId int64) ([]int64, []int64) {
	subTreeIds := make([]int64, 0)
	parentSet := make(map[int64]struct{})

	if allMenus == nil || len(*allMenus) == 0 {
		return subTreeIds, []int64{}
	}

	queue := []int64{rootId}
	visited := make(map[int64]bool)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if visited[current] {
			continue
		}
		visited[current] = true
		for _, m := range *allMenus {
			if m.ParentID == current {
				if !visited[m.ID] {
					queue = append(queue, m.ID)
				}
				if m.ID != rootId {
					subTreeIds = append(subTreeIds, m.ID)
				}
				parentSet[current] = struct{}{}
			}
		}
	}
	parentIds := make([]int64, 0, len(parentSet))
	for pid := range parentSet {
		parentIds = append(parentIds, pid)
	}
	return subTreeIds, parentIds
}

// 处理菜单sortOrder重排序
func (l *DeleteMenuLogic) handleSortOrderRearrangement(allMenus *[]model.TgBotMenu, menuToDelete *model.TgBotMenu) []model.TgBotMenu {
	menusToUpdate := make([]model.TgBotMenu, 0)

	// 首先判断删除的是主菜单还是子菜单
	isMainMenu := menuToDelete.ParentID == 0
	haveSameSortOrder := false

	// 对所有菜单进行遍历，根据类型筛选
	for _, v := range *allMenus {
		// 跳过要删除的菜单
		if v.ID == menuToDelete.ID {
			continue
		}

		// 根据菜单类型过滤
		if (isMainMenu && v.ParentID != 0) || (!isMainMenu && v.ParentID != menuToDelete.ParentID) {
			// 如果是主菜单，跳过所有非主菜单
			// 如果是子菜单，跳过所有不同父菜单下的子菜单
			continue
		}

		needUpdate := false

		// 检查是否有相同sortOrder的菜单
		if v.SortOrder == menuToDelete.SortOrder {
			haveSameSortOrder = true
		}

		// 如果没有相同sortOrder的菜单，并且当前菜单的sortOrder大于要删除的菜单，需要减1
		if !haveSameSortOrder && v.SortOrder > menuToDelete.SortOrder {
			v.SortOrder = v.SortOrder - 1
			needUpdate = true
		}

		// 只有需要更新的菜单才添加到列表中
		if needUpdate {
			menusToUpdate = append(menusToUpdate, v)
		}
	}

	return menusToUpdate
}

// 处理菜单sortBy重排序
func (l *DeleteMenuLogic) handleSortByRearrangement(allMenus *[]model.TgBotMenu, menuToDelete *model.TgBotMenu) []model.TgBotMenu {
	// 获取所有需要重新排序的菜单
	menusToSort := make([]model.TgBotMenu, 0)

	// 首先判断删除的是主菜单还是子菜单
	isMainMenu := menuToDelete.ParentID == 0

	// 筛选需要重排序的菜单
	if isMainMenu {
		// 删除的是主菜单，只获取所有主菜单
		for _, v := range *allMenus {
			if v.ParentID == 0 && v.ID != menuToDelete.ID {
				menusToSort = append(menusToSort, v)
			}
		}
	} else {
		// 删除的是子菜单，只获取同一父菜单下的子菜单
		for _, v := range *allMenus {
			if v.ParentID == menuToDelete.ParentID && v.ID != menuToDelete.ID {
				menusToSort = append(menusToSort, v)
			}
		}
	}

	// 按sortBy排序
	sort.Slice(menusToSort, func(i, j int) bool {
		return menusToSort[i].SortBy < menusToSort[j].SortBy
	})

	// 重新分配sortBy值，确保从0开始递增
	for i := 0; i < len(menusToSort); i++ {
		newSortBy := int32(i + 1)
		if menusToSort[i].SortBy != newSortBy {
			menusToSort[i].SortBy = newSortBy
		}
	}

	return menusToSort
}

// 合并需要更新的菜单列表，避免重复更新
// 当同一个菜单同时在两个列表中存在时，保留两个列表中的字段修改
func (l *DeleteMenuLogic) mergeMenusToUpdate(list1, list2 []model.TgBotMenu) []model.TgBotMenu {
	// 创建ID到菜单的映射，便于快速查找和合并
	menuMap := make(map[int64]model.TgBotMenu)

	// 先将list1中的菜单加入到映射
	for _, menu := range list1 {
		menuMap[menu.ID] = menu
	}

	// 合并list2中的菜单
	for _, menu2 := range list2 {
		if menu1, exists := menuMap[menu2.ID]; exists {
			// 如果菜单已存在，合并两个菜单的修改
			// 保留menu1的sortOrder，使用menu2的sortBy
			mergedMenu := menu1
			mergedMenu.SortBy = menu2.SortBy
			menuMap[menu2.ID] = mergedMenu
		} else {
			// 如果菜单不存在，直接添加
			menuMap[menu2.ID] = menu2
		}
	}

	// 将映射转换为切片
	result := make([]model.TgBotMenu, 0, len(menuMap))
	for _, menu := range menuMap {
		result = append(result, menu)
	}

	return result
}

func (l *DeleteMenuLogic) recordOperationLog(original *model.TgBotMenu, targetUserId int64) {
	originalJson, _ := json.Marshal(original)

	// 获取前后差异, 根据日志重要性, 选择是否处理error
	ori, udt, _ := FetchModelDiff(original, nil)

	// 记录操作日志
	params := &mqLogic.LogInfoParams{
		Ctx:               l.ctx,
		Bk:                l.svcCtx.Kafka,
		FirstModule:       int32(opsLog.FirstModule_OPERATION),
		SecondModule:      "飞机营销设置",
		ActionType:        int32(opsLog.ActionType_UPDATE),
		ActionContent:     "删除菜单",
		OriginJson:        ori,
		UpdatedJson:       udt,
		CrrRpcApi:         "tgbot.DeleteMenu",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: nil},
	}

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu.RecordOperationLog err(%+v)", err)
	}
}
