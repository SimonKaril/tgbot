package logic

import (
	"context"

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
	if in == nil || in.MenuId <= 0 || in.CompanyId <= 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	// 判断tgbot是否存在
	_, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	// 获取菜单
	info, err := l.svcCtx.DBOperator.TgBotMenusDao.FindOne(l.ctx, in.MenuId)
	if err != nil {
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}
	if info.CompanyID != in.CompanyId {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	if info.Type == base.MenuTypeSubMenu {
		// 子菜单需要循环遍历删除 todo 目前最多只会有一层子菜单递归不会影响，需优化
		err = l.svcCtx.DBOperator.TgBotMenusDao.DeleteSubMenusRecursively(l.ctx, in.MenuId)
		if err != nil {
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	} else {
		// 信息、链接菜单直接删除
		err = l.svcCtx.DBOperator.TgBotMenuContentsDao.DeleteByMenuID(l.ctx, in.MenuId)
		if err != nil {
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	}

	// 删除菜单本身
	err = l.svcCtx.DBOperator.TgBotMenusDao.Delete(l.ctx, in.MenuId)
	if err != nil {
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}
