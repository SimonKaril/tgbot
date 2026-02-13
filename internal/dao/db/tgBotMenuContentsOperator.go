package db

import (
	"context"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotMenuContentsDaoOpr struct {
	mixin.SessionMixin
}

var _ TgBotMenuContentsDao = (*tgBotMenuContentsDaoOpr)(nil)

func NewTgBotMenuContentsOpr(conn gorm.DB) TgBotMenuContentsDao {
	opr := tgBotMenuContentsDaoOpr{}
	opr.SetTable(model.TableNameTgBotMenuContent)
	opr.SetConnection(conn)
	return &opr
}

func (p *tgBotMenuContentsDaoOpr) FindByMenuIDs(ctx context.Context, menuIds []int64) (*[]model.TgBotMenuContent, error) {
	var result []model.TgBotMenuContent
	err := p.GetSessionContext(ctx).Where("menu_id IN ?", menuIds).Find(&result).Error
	return &result, err
}

func (p *tgBotMenuContentsDaoOpr) FindOne(ctx context.Context, id int64) (*model.TgBotMenuContent, error) {
	var result model.TgBotMenuContent
	err := p.GetSessionContext(ctx).Where("id = ?", id).First(&result).Error
	return &result, err
}

func (p *tgBotMenuContentsDaoOpr) FindByMenuID(ctx context.Context, menuId int64) (*model.TgBotMenuContent, error) {
	var result model.TgBotMenuContent
	err := p.GetSessionContext(ctx).Where("menu_id = ?", menuId).First(&result).Error
	return &result, err
}

func (p *tgBotMenuContentsDaoOpr) Create(ctx context.Context, menu model.TgBotMenuContent) error {
	return p.GetSessionContext(ctx).Create(&menu).Error
}

func (p *tgBotMenuContentsDaoOpr) Update(ctx context.Context, menus []*model.TgBotMenuContent) error {
	return p.GetSessionContext(ctx).Where("id = ?", menus[0].ID).Updates(&menus).Error
}

func (p *tgBotMenuContentsDaoOpr) UpdateByMenuID(ctx context.Context, menu model.TgBotMenuContent) error {
	return p.GetSessionContext(ctx).Where("menu_id = ?", menu.MenuID).Updates(&menu).Error
}

func (p *tgBotMenuContentsDaoOpr) DeleteByMenuID(ctx context.Context, menuId int64) error {
	return p.GetSessionContext(ctx).Where("menu_id = ?", menuId).Delete(&model.TgBotMenuContent{}).Error
}

func (p *tgBotMenuContentsDaoOpr) DeleteByParentID(ctx context.Context, parentId int64) error {
	return p.GetSessionContext(ctx).Where("parent_id = ?", parentId).Delete(&model.TgBotMenuContent{}).Error
}
