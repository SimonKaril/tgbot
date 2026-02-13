package db

import (
	"context"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotPushContentsDaoOpr struct {
	mixin.SessionMixin
}

func (p *tgBotPushContentsDaoOpr) FindByCategory(ctx context.Context, category int32) ([]*model.TgBotPushContent, error) {
	var result []*model.TgBotPushContent
	err := p.GetSessionContext(ctx).Where("category = ?", category).Find(&result).Error
	return result, err
}

func (p *tgBotPushContentsDaoOpr) FindAll(ctx context.Context) ([]*model.TgBotPushContent, error) {
	var result []*model.TgBotPushContent
	err := p.GetSessionContext(ctx).Find(&result).Error
	return result, err
}

func NewTgBotPushContentsOpr(conn gorm.DB) TgBotPushContentsDao {
	opr := tgBotPushContentsDaoOpr{}
	opr.SetTable(model.TableNameTgBotPushContent)
	opr.SetConnection(conn)
	return &opr
}

var _ TgBotPushContentsDao = (*tgBotPushContentsDaoOpr)(nil)
