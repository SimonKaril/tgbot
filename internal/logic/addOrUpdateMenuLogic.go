package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"gorm.io/datatypes"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddOrUpdateMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddOrUpdateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddOrUpdateMenuLogic {
	return &AddOrUpdateMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 添加、修改菜单
func (l *AddOrUpdateMenuLogic) AddOrUpdateMenu(in *tgbot.AddOrUpdateMenuRequest) (*tgbot.BaseResponse, error) {
	if in.CompanyId == 0 || in.MenuName == "" || in.Type == 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	// 检查MenuLocations是否符合要求
	if in.MenuLocations != nil && len(in.MenuLocations) > 0 {
		if err := CheckMenuLocationsSequence(in.MenuLocations); err != nil {
			l.Logger.Errorf("AddOrUpdateMenu MenuLocations validation failed: %v", err)
			return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
		}
	}

	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	// 判断是否不存在该bot
	if err != nil || botInfo == nil {
		l.Logger.Errorf("AddOrUpdateMenu failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	// 获取最后一个的排序
	menus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu TgBotMenusDao.FindByCompanyID err companyId(%d) err(%+v)", in.CompanyId, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	if in.MenuId <= 0 {
		// 添加菜单
		return l.addMenu(in, menus, botInfo)
	} else {
		// 修改菜单
		return l.updateMenu(in)
	}
}

func (l *AddOrUpdateMenuLogic) addMenu(in *tgbot.AddOrUpdateMenuRequest, menus *[]model.TgBotMenu, botInfo *model.TgBotToken) (*tgbot.BaseResponse, error) {
	sortOrder := int32(1)
	sortBy := int32(1)
	if in.ParentId > 0 {
		parentMenu, err := l.svcCtx.DBOperator.TgBotMenusDao.FindOne(l.ctx, in.ParentId)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu addMenu TgBotMenusDao.FindOne err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		// 父级菜单不能是非子菜单类型
		if parentMenu.Type != base.MenuTypeSubMenu {
			l.Logger.Errorf("AddOrUpdateMenu addMenu parentMenu.Type is base.MenuTypeInformation in(%+v)", in)
			return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
		}
		// 父级菜单跟当前菜单不能都是子菜单类型
		if parentMenu.Type == base.MenuTypeSubMenu && in.Type == base.MenuTypeSubMenu {
			l.Logger.Errorf("AddOrUpdateMenu addMenu parentMenu.Type is base.MenuTypeSubMenu in(%+v)", in)
			return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
		}
		filteredMenus := make([]model.TgBotMenu, 0)
		for _, menu := range *menus {
			if menu.ParentID == in.ParentId {
				// 父级菜单跟当前菜单不能都是子菜单类型
				if menu.Type == base.MenuTypeSubMenu && in.Type == base.MenuTypeSubMenu {
					l.Logger.Errorf("AddOrUpdateMenu addMenu parentMenu.Type is base.MenuTypeSubMenu in(%+v)", in)
					return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
				}
			}
			if menu.ParentID != 0 {
				filteredMenus = append(filteredMenus, menu)
			}
		}
		*menus = filteredMenus
	} else {
		filteredMenus := make([]model.TgBotMenu, 0)
		for _, menu := range *menus {
			if menu.ParentID == 0 {
				filteredMenus = append(filteredMenus, menu)
			}
		}
		*menus = filteredMenus
	}
	if len(*menus) > 0 {
		sortOrder = (*menus)[len(*menus)-1].SortOrder + 1
		sortBy = (*menus)[len(*menus)-1].SortBy + 1
	}
	// 组装menu
	menu := &model.TgBotMenu{
		Name:      in.MenuName,
		ParentID:  in.ParentId,
		Type:      in.Type,
		SortOrder: sortOrder,
		SortBy:    sortBy,
		// 默认开启
		Enabled:   base.Switch_On,
		BotToken:  botInfo.BotToken,
		CompanyID: in.CompanyId,
	}

	// 创建菜单记录并直接获取ID
	menuID, err := l.svcCtx.DBOperator.TgBotMenusDao.Create(l.ctx, menu)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu addMenu TgBotMenusDao.Create err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	// 设置内容
	content := datatypes.JSONSlice[model.ContentDetail]{}
	for _, contentDetail := range in.Content {
		content = append(content, model.ContentDetail{
			LangType: contentDetail.LangType,
			Text:     contentDetail.Text,
			Url:      contentDetail.Url,
		})
	}
	// 创建
	err = l.svcCtx.DBOperator.TgBotMenuContentsDao.Create(l.ctx, model.TgBotMenuContent{
		MenuID:      menuID,
		Content:     content,
		ContentType: in.Type,
	})
	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

func (l *AddOrUpdateMenuLogic) updateMenu(in *tgbot.AddOrUpdateMenuRequest) (*tgbot.BaseResponse, error) {
	// 组装menu
	menu := model.TgBotMenu{
		ID:       in.MenuId,
		Name:     in.MenuName,
		ParentID: in.ParentId,
		Type:     in.Type,
	}

	err := l.svcCtx.DBOperator.TgBotMenusDao.Update(l.ctx, menu)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu updateMenu TgBotMenusDao.Create err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	// 设置内容
	content := make([]model.ContentDetail, 0)
	for _, contentDetail := range in.Content {
		content = append(content, model.ContentDetail{
			LangType: contentDetail.LangType,
			Text:     contentDetail.Text,
			Url:      contentDetail.Url,
		})
	}

	// 修改内容
	err = l.svcCtx.DBOperator.TgBotMenuContentsDao.UpdateByMenuID(l.ctx, model.TgBotMenuContent{
		MenuID:      menu.ID,
		Content:     datatypes.NewJSONSlice(content),
		ContentType: in.Type,
	})

	if len(in.MenuLocations) > 0 {
		sonMenus := make([]model.TgBotMenu, len(in.MenuLocations))
		for _, v := range in.MenuLocations {
			sonMenus = append(sonMenus, model.TgBotMenu{
				ID:        v.MenuId,
				Enabled:   v.Enabled,
				SortOrder: v.Sorting,
				SortBy:    v.SortBy,
			})
		}
		// 更新排序、开关
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateSortOrderAndEnabledAndSortByByID(l.ctx, sonMenus)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu UpdateByMenuID UpdateSortOrderAndEnabledAndSortByByID err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}
