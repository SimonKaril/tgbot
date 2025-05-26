package db

import (
	"context"
	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotTokensDaoOpr struct {
	mixin.SessionMixin
}

var _ TgBotTokensDao = (*tgBotTokensDaoOpr)(nil)

func NewTgBotTokensOpr(conn gorm.DB) TgBotTokensDao {
	opr := tgBotTokensDaoOpr{}
	opr.SetTable(model.TableNameTgBotToken)
	opr.SetConnection(conn)
	return &opr
}

// Insert 插入一条记录
func (p *tgBotTokensDaoOpr) Create(ctx context.Context, tgBotToken ...model.TgBotToken) error {
	return p.GetSessionContext(ctx).Create(&tgBotToken).Error
}

// FindOne 根据ID查找记录
func (p *tgBotTokensDaoOpr) FindOne(ctx context.Context, id int64) (*model.TgBotToken, error) {
	var result model.TgBotToken
	err := p.GetSessionContext(ctx).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByCompanyID 根据公司ID查找记录
func (p *tgBotTokensDaoOpr) FindByCompanyID(ctx context.Context, companyID int64) (*model.TgBotToken, error) {
	var result model.TgBotToken
	err := p.GetSessionContext(ctx).Where("company_id = ?", companyID).Find(&result).Error
	return &result, err
}

// FindByToken 根据Token查找记录
func (p *tgBotTokensDaoOpr) FindByToken(ctx context.Context, token string) (*model.TgBotToken, error) {
	var result model.TgBotToken
	err := p.GetSessionContext(ctx).Where("bot_token = ?", token).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Update 更新记录
func (p *tgBotTokensDaoOpr) Update(ctx context.Context, data model.TgBotToken) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotToken{}).Where("id = ?", data.ID).Updates(data).Error
}

// UpdateStatus 更新状态
func (p *tgBotTokensDaoOpr) UpdateStatus(ctx context.Context, id int64, status int, updateBy int64) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotToken{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":    status,
		"update_by": updateBy,
	}).Error
}

// UpdateToken 更新BotToken
func (p *tgBotTokensDaoOpr) UpdateToken(ctx context.Context, data model.TgBotToken) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotToken{}).Where("company_id = ?", data.CompanyID).Updates(map[string]interface{}{
		"bot_token": data.BotToken,
		"update_by": data.UpdateBy,
		"bot_name":  data.BotName,
	}).Error
}

// Delete 删除记录
func (p *tgBotTokensDaoOpr) Delete(ctx context.Context, id int64) error {
	return p.GetSessionContext(ctx).Delete(&model.TgBotToken{}, id).Error
}

// FindAllEnabled retrieves all enabled xbot tokens with pagination
func (p *tgBotTokensDaoOpr) FindAllEnabled(ctx context.Context, offset int64, pageSize int) ([]*model.TgBotToken, error) {
	var result []*model.TgBotToken
	err := p.GetSessionContext(ctx).
		Where("status = ?", 1). // 1 means enabled
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&result).Error
	return result, err
}
