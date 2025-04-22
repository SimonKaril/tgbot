package db

import (
	"context"
	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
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
func (p *tgBotMenusOprDao) FindByCompanyID(ctx context.Context, companyId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	err := p.GetSessionContext(ctx).Where("company_id = ?", companyId).Order("sort_order asc").Find(&result).Error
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

func (p *tgBotMenusOprDao) Create(ctx context.Context, menu ...model.TgBotMenu) error {
	return p.GetSessionContext(ctx).Create(&menu).Error
}
func (p *tgBotMenusOprDao) Update(ctx context.Context, menu model.TgBotMenu) error {
	return p.GetSessionContext(ctx).Where("id = ?", menu.ID).Updates(&menu).Error
}

func (p *tgBotMenusOprDao) UpdateSortOrderAndEnabledByID(ctx context.Context, menus []model.TgBotMenu) error {
	return p.GetSessionContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, menu := range menus {
			if err := tx.Model(&menu).
				Select("sort_order", "enabled").
				Where("id = ?", menu.ID).
				Updates(map[string]interface{}{
					"sort_order": menu.SortOrder,
					"enabled":    menu.Enabled,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (p *tgBotMenusOprDao) FindByCompanyIDAndParentId(ctx context.Context, companyId int64, parentId int64) (*[]model.TgBotMenu, error) {
	var result []model.TgBotMenu
	err := p.GetSessionContext(ctx).Where("company_id = ? and parent_id = ?", companyId, parentId).Order("sort_order asc").Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}
