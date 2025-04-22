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
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}
	// 判断tgbot是否存在
	_, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}

	// 获取菜单
	info, err := l.svcCtx.DBOperator.TgBotMenusDao.FindOne(l.ctx, in.MenuId)
	if err != nil {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}
	if info.CompanyID != in.CompanyId {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}

	if info.Type == base.MenuTypeSubMenu {
		// 子菜单需要循环遍历删除 todo 目前最多只会有一层子菜单递归不会影响，需优化
		err = l.recursiveDeleteSubMenu(in.MenuId)
		if err != nil {
			return &tgbot.BaseResponse{
				Code:    svcErr.SvcErrorSystem,
				Message: svcErr.ErrorSystemTxt,
			}, nil
		}
	} else {
		// 信息、链接菜单直接删除
		err = l.svcCtx.DBOperator.TgBotMenuContentsDao.DeleteByMenuID(l.ctx, in.MenuId)
		if err != nil {
			return &tgbot.BaseResponse{
				Code:    svcErr.SvcErrorSystem,
				Message: svcErr.ErrorSystemTxt,
			}, nil
		}
	}

	// 删除菜单本身
	err = l.svcCtx.DBOperator.TgBotMenusDao.Delete(l.ctx, in.MenuId)
	if err != nil {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}

	return &tgbot.BaseResponse{
		Code:    svcErr.Success,
		Message: svcErr.SuccessTxt,
	}, nil
}

// 递归删除子菜单
func (l *DeleteMenuLogic) recursiveDeleteSubMenu(menuId int64) error {
	// 查找当前菜单的所有子菜单
	subMenus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByParentId(l.ctx, menuId)
	if err != nil {
		l.Logger.Errorf("recursiveDeleteSubMenu failed to find submenus of menuId(%d) err(%+v)", menuId, err)
		return err
	}

	// 如果没有子菜单，直接返回
	if subMenus == nil || len(*subMenus) == 0 {
		return nil
	}

	// 递归删除每个子菜单及其内容
	for _, subMenu := range *subMenus {
		if subMenu.Type == base.MenuTypeSubMenu {
			// 如果是子菜单类型，继续递归删除其子菜单
			err = l.recursiveDeleteSubMenu(subMenu.ID)
			if err != nil {
				return err
			}
		} else {
			// 如果是信息或链接类型，删除菜单内容
			err = l.svcCtx.DBOperator.TgBotMenuContentsDao.DeleteByMenuID(l.ctx, subMenu.ID)
			if err != nil {
				l.Logger.Errorf("recursiveDeleteSubMenu failed to delete menu contents for menuId(%d) err(%+v)", subMenu.ID, err)
				return err
			}
		}
	}

	return nil
}
