package db

import (
	"context"

	"gorm.io/datatypes"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type tgBotMenusOprDao struct {
	mixin.SessionMixin
}

var _ TgBotMenusDao = (*tgBotMenusOprDao)(nil)

func NewTgBotMenusOpr(conn gorm.DB) TgBotMenusDao {
	opr := tgBotMenusOprDao{}
	opr.SetTable(model.TableNameTgBotMenu)
	opr.SetConnection(conn)
	return &opr
}

// FindOne 根据ID查找记录
func (p *tgBotMenusOprDao) FindOne(ctx context.Context, id int64) (*model.TgBotMenu, error) {
	var result model.TgBotMenu
	err := p.GetSessionContext(ctx).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete 删除记录
func (p *tgBotMenusOprDao) Delete(ctx context.Context, id int64) error {
	return p.GetSessionContext(ctx).Delete(&model.TgBotMenu{}, id).Error
}

// FindByCompanyID 根据公司ID查找记录
func (p *tgBotMenusOprDao) FindByCompanyIdAndAgentId(ctx context.Context, companyId, agentId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	query := p.GetSessionContext(ctx)

	// 如果companyId为0，查询所有菜单
	if companyId > 0 {
		query = query.Where("company_id = ? and agent_id = ?", companyId, agentId)
	}

	err := query.Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByCompanyIDAndAgentID 根据公司ID和代理ID查找记录（如果agentID为0则只按公司ID查）
func (p *tgBotMenusOprDao) FindByCompanyIDAndAgentID(ctx context.Context, companyId int64, agentId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	query := p.GetSessionContext(ctx).Where("company_id = ?", companyId)

	if agentId > 0 {
		// 有代理ID，查询代理数据
		query = query.Where("agent_id = ? AND owner_type = ?", agentId, model.OwnerTypeAgent)
	} else {
		// 没有代理ID，查询公司数据
		query = query.Where("agent_id = 0 AND owner_type = ?", model.OwnerTypeCompany)
	}

	err := query.Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (p *tgBotMenusOprDao) FindByIDAndParentId(ctx context.Context, id int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	return &result, p.GetSessionContext(ctx).Where("parent_id = ?", id).Or("id = ?", id).Find(&result).Error
}

func (p *tgBotMenusOprDao) FindByParentId(ctx context.Context, id int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	return &result, p.GetSessionContext(ctx).Where("parent_id = ?", id).Find(&result).Error
}

func (p *tgBotMenusOprDao) Create(ctx context.Context, menu *model.TgBotMenu) (int64, error) {
	err := p.GetSessionContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先创建菜单
		if err := tx.Create(menu).Error; err != nil {
			return err
		}

		// 如果创建成功，将新生成的ID添加到Menus字段中
		if menu.ID > 0 {
			// 获取当前Menus
			menusSlice := []int64(menu.Menus)
			// 添加自己的ID
			menusSlice = append(menusSlice, menu.ID)
			// 更新Menus字段
			return tx.Model(menu).UpdateColumn("menus", datatypes.JSONSlice[int64](menusSlice)).Error
		}
		return nil
	})

	return menu.ID, err
}

func (p *tgBotMenusOprDao) Update(ctx context.Context, menu model.TgBotMenu) error {
	return p.GetSessionContext(ctx).Where("id = ?", menu.ID).Updates(&menu).Error
}

func (p *tgBotMenusOprDao) UpdateSortOrderAndEnabledAndSortByByID(ctx context.Context, menus []model.TgBotMenu) error {
	return p.GetSessionContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, menu := range menus {
			if err := tx.Model(&menu).
				Select("sort_order", "enabled", "sort_by").
				Where("id = ?", menu.ID).
				Updates(map[string]interface{}{
					"sort_order": menu.SortOrder,
					"enabled":    menu.Enabled,
					"sort_by":    menu.SortBy,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (p *tgBotMenusOprDao) FindByCompanyIDAndParentIdAndAgentId(ctx context.Context, companyId, parentId, agentId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	err := p.GetSessionContext(ctx).Where("company_id = ? and parent_id = ? and agent_id = ?", companyId, parentId, agentId).Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByCompanyIDAndAgentIDAndParentId 根据公司ID、代理ID和父菜单ID查找记录
func (p *tgBotMenusOprDao) FindByCompanyIDAndAgentIDAndParentId(ctx context.Context, companyId int64, agentId int64, parentId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	query := p.GetSessionContext(ctx).Where("company_id = ? and parent_id = ?", companyId, parentId)

	if agentId > 0 {
		// 有代理ID，查询代理数据
		query = query.Where("agent_id = ? AND owner_type = ?", agentId, model.OwnerTypeAgent)
	} else {
		// 没有代理ID，查询公司数据
		query = query.Where("agent_id = 0 AND owner_type = ?", model.OwnerTypeCompany)
	}

	err := query.Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteSubMenusRecursively 递归删除所有子菜单及其内容
func (p *tgBotMenusOprDao) DeleteSubMenusRecursively(ctx context.Context, menuId int64) error {
	// 开始事务
	return p.GetSessionContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 获取所有菜单
		var allMenus []model.TgBotMenu
		if err := tx.Find(&allMenus).Error; err != nil {
			logx.WithContext(ctx).Errorf("DeleteSubMenusRecursively get all menus err: %v", err)
			return err
		}

		// 构建菜单ID到菜单对象的映射
		menuMap := make(map[int64]model.TgBotMenu)
		for _, menu := range allMenus {
			menuMap[menu.ID] = menu
		}

		queue := []int64{}
		visited := make(map[int64]bool)
		var subMenuIds []int64
		// 存储信息和链接类型菜单ID
		var infoMenuIds []int64

		// 获取第一层子菜单作为起点
		for _, menu := range allMenus {
			if menu.ParentID == menuId {
				queue = append(queue, menu.ID)
			}
		}

		for len(queue) > 0 {
			currentId := queue[0]
			queue = queue[1:]

			// 避免重复处理
			if visited[currentId] {
				continue
			}

			visited[currentId] = true
			menu, exists := menuMap[currentId]
			if !exists {
				continue
			}

			// 记录需要删除的菜单ID
			subMenuIds = append(subMenuIds, currentId)

			// 根据类型决定是否需要删除菜单内容
			if menu.Type != base.MenuTypeSubMenu {
				infoMenuIds = append(infoMenuIds, currentId)
			}

			// 查找当前菜单的子菜单
			for _, sonMenu := range allMenus {
				if sonMenu.ParentID == currentId && !visited[sonMenu.ID] {
					queue = append(queue, sonMenu.ID)
				}
			}
		}

		// 如果没有子菜单需要删除，直接返回
		if len(subMenuIds) == 0 {
			return nil
		}

		if len(infoMenuIds) > 0 {
			// 删除菜单内容
			if err := tx.Table(model.TableNameTgBotMenuContent).Where("menu_id IN ?", infoMenuIds).Delete(&model.TgBotMenuContent{}).Error; err != nil {
				logx.WithContext(ctx).Errorf("DeleteSubMenusRecursively delete menu err: %v", err)
				return err
			}
		}

		if err := tx.Table(model.TableNameTgBotMenu).Where("id IN ?", subMenuIds).Delete(&model.TgBotMenu{}).Error; err != nil {
			logx.WithContext(ctx).Errorf("DeleteSubMenusRecursively delete son menu err: %v", err)
			return err
		}

		return nil
	})
}

func (p *tgBotMenusOprDao) UpdateMenus(ctx context.Context, menus *[]model.TgBotMenu) error {
	return p.GetSessionContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, menu := range *menus {
			if err := tx.Model(&menu).
				Select("sort_order", "sort_by").
				Where("id = ?", menu.ID).
				Updates(map[string]interface{}{
					"sort_order": menu.SortOrder,
					"sort_by":    menu.SortBy,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (p *tgBotMenusOprDao) UpdateBotTokenByCompanyId(ctx context.Context, companyId int64, botToken string, updateBy int64) error {
	return p.GetSessionContext(ctx).Where("company_id = ?", companyId).Updates(map[string]interface{}{
		"bot_token": botToken,
		"update_by": updateBy,
	}).Error
}

func (p *tgBotMenusOprDao) FindByCompanyIDAndAgentIDAndBotId(ctx context.Context, companyId int64, agentId int64, botId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	err := p.GetSessionContext(ctx).Where("company_id = ? and agent_id = ? and bot_id = ?", companyId, agentId, botId).Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (p *tgBotMenusOprDao) FindByCompanyIDAndAgentIDAndTokenAndParentId(ctx context.Context, companyId int64, agentId int64, token string, parentId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	query := p.GetSessionContext(ctx).Where("company_id = ? and parent_id = ? and bot_token = ?", companyId, parentId, token)

	if agentId > 0 {
		// 有代理ID，查询代理数据
		query = query.Where("agent_id = ? AND owner_type = ?", agentId, model.OwnerTypeAgent)
	} else {
		// 没有代理ID，查询公司数据
		query = query.Where("agent_id = 0 AND owner_type = ?", model.OwnerTypeCompany)
	}

	err := query.Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (p *tgBotMenusOprDao) FindByCompanyIDAndParentIdAndAgentIdAndBotId(ctx context.Context, companyId int64, parentId int64, agentId int64, botId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	err := p.GetSessionContext(ctx).Where("company_id = ? and parent_id = ? and agent_id = ? and bot_id = ?", companyId, parentId, agentId, botId).Order("sort_order asc").Order("sort_by asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}
