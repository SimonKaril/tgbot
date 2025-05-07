package logic

import (
	"context"
	"encoding/json"

	"git.168tzi.com/cash/common/mq/mqLogic"
	"git.168tzi.com/cash/common/mq/mqMsg"
	"git.168tzi.com/cash/common/protocol/opsLog"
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
	// 判断tgbot是否存在
	_, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 获取在当前菜单之后的所有菜单(包括当前菜单)
	allMenus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu failed to find menu(%d) err(%+v)", in.MenuId, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}
	// 当前菜单
	info := new(model.TgBotMenu)
	found := false
	// 找到要删除的菜单
	for _, v := range *allMenus {
		if v.ID == in.MenuId {
			*info = v
			found = true
			break
		}
	}

	if !found {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu failed to find menu with id(%d)", in.MenuId)
		return packageBaseResponse(svcErr.SvcErrorNoRecord, svcErr.ErrorNoRecordTxt), nil
	}

	if info.CompanyID != in.CompanyId {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu info.CompanyID(%d) != in.CompanyId(%d)", info.CompanyID, in.CompanyId)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	// 需要更新的菜单列表
	menusToUpdate := make([]model.TgBotMenu, 0)

	// 处理sortOrder的逻辑: 相同行的不动，大于的行减1
	haveSameSortOrder := false
	for _, v := range *allMenus {
		// 跳过要删除的菜单
		if v.ID == in.MenuId {
			continue
		}

		needUpdate := false
		// 检查是否有相同sortOrder的菜单
		if v.SortOrder == info.SortOrder {
			haveSameSortOrder = true
		}

		// 如果没有相同sortOrder的菜单，并且当前菜单的sortOrder大于要删除的菜单，需要减1
		if !haveSameSortOrder && v.SortOrder > info.SortOrder {
			v.SortOrder = v.SortOrder - 1
			needUpdate = true
		}

		// 只有需要更新的菜单才添加到列表中
		if needUpdate {
			menusToUpdate = append(menusToUpdate, v)
		}
	}

	// 处理sortBy的重新排序
	// 先筛选出所有非删除菜单，并按sortBy排序
	remainingMenus := make([]model.TgBotMenu, 0)
	for _, v := range *allMenus {
		if v.ID != in.MenuId {
			remainingMenus = append(remainingMenus, v)
		}
	}

	// 对剩余菜单按sortBy重新排序编号，确保sortBy从0开始递增
	// 按sortBy排序
	for i := 0; i < len(remainingMenus); i++ {
		for j := i + 1; j < len(remainingMenus); j++ {
			if remainingMenus[i].SortBy > remainingMenus[j].SortBy {
				// 交换位置
				remainingMenus[i], remainingMenus[j] = remainingMenus[j], remainingMenus[i]
			}
		}
	}

	// 重新分配sortBy值，确保从0开始递增
	for i := 0; i < len(remainingMenus); i++ {
		newSortBy := int32(i)
		if remainingMenus[i].SortBy != newSortBy {
			remainingMenus[i].SortBy = newSortBy
			// 添加到需要更新的列表中
			found := false
			for j, menu := range menusToUpdate {
				if menu.ID == remainingMenus[i].ID {
					menusToUpdate[j] = remainingMenus[i]
					found = true
					break
				}
			}
			if !found {
				menusToUpdate = append(menusToUpdate, remainingMenus[i])
			}
		}
	}

	if len(menusToUpdate) > 0 {
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateMenus(l.ctx, &menusToUpdate)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu UpdateMenus failed to update menus err(%+v) infos(%+v)", err, menusToUpdate)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
	}

	if info.Type == base.MenuTypeSubMenu {
		// 删除所有子菜单
		err = l.svcCtx.DBOperator.TgBotMenusDao.DeleteSubMenusRecursively(l.ctx, in.MenuId)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu DeleteSubMenusRecursively failed to delete sub menus err(%+v) menuId(%d)", err, in.MenuId)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	} else {
		// 信息、链接菜单直接删除
		err = l.svcCtx.DBOperator.TgBotMenuContentsDao.DeleteByMenuID(l.ctx, in.MenuId)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu DeleteByMenuID failed to delete menu content err(%+v) menuId(%d)", err, in.MenuId)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	}

	// 删除菜单本身
	err = l.svcCtx.DBOperator.TgBotMenusDao.Delete(l.ctx, in.MenuId)
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu Delete failed to delete menu err(%+v) menuId(%d)", err, in.MenuId)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	go l.recordOperationLog(info, in.UserId)

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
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
