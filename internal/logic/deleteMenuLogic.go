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
	// 所在行大于等于当前菜单的所有菜单
	infos := make([]model.TgBotMenu, 0)
	for _, v := range *allMenus {
		if v.ID == in.MenuId {
			info = &v
		}
	}
	// 需要二次循环获取所有所在行大于等于当前菜单数据
	for _, v := range *allMenus {
		if v.SortOrder >= info.SortOrder && v.ID != info.ID {
			infos = append(infos, v)
		}
	}

	if info.CompanyID != in.CompanyId {
		l.Logger.Errorf("DeleteMenuLogic.DeleteMenu info.CompanyID(%d) != in.CompanyId(%d)", info.CompanyID, in.CompanyId)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	haveSameSortOrder := false
	for _, v := range infos {
		// 排序是唯一值，需要提前
		if v.SortBy > info.SortBy {
			v.SortBy = v.SortBy - 1
		}
		// 所在行有相同的数据不需要提前
		if v.SortOrder == info.SortOrder {
			haveSameSortOrder = true
		}
		// 提前后边的所在行
		if !haveSameSortOrder && v.SortOrder > info.SortOrder {
			v.SortOrder = v.SortOrder - 1
		}
	}

	if len(infos) > 0 {
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateMenus(l.ctx, &infos)
		if err != nil {
			l.Logger.Errorf("DeleteMenuLogic.DeleteMenu UpdateMenus failed to update menus err(%+v) infos(%+v)", err, infos)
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
