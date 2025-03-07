package model

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// BotToken 对应数据库中的 tg_bot_tokens 表
type BotToken struct {
	ID        int64     `gorm:"primaryKey;column:id;autoIncrement"`
	CompanyID int64     `gorm:"column:company_id;index:idx_company_id;default:0;not null"`
	BotToken  string    `gorm:"column:bot_token;size:100;default:'';not null"`
	Status    int       `gorm:"column:status;default:1;not null"` // 1=启用 2=禁用
	CreatedAt time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP;not null;autoUpdateTime"`
}

// TableName 返回表名
func (BotToken) TableName() string {
	return "tg_bot_tokens"
}

// BotTokenModel 是 BotToken 的模型接口
type BotTokenModel interface {
	Insert(ctx context.Context, data *BotToken) (int64, error)
	FindOne(ctx context.Context, id int64) (*BotToken, error)
	FindByCompanyID(ctx context.Context, companyID int64) (*BotToken, error)
	FindByToken(ctx context.Context, token string) (*BotToken, error)
	Update(ctx context.Context, data *BotToken) error
	UpdateStatus(ctx context.Context, id int64, status int) error
	Delete(ctx context.Context, id int64) error
	FindAllEnabled(ctx context.Context, offset int64, pageSize int) ([]*BotToken, error)
}

// DefaultBotTokenModel 是 BotTokenModel 的默认实现
type DefaultBotTokenModel struct {
	db *gorm.DB
}

// NewBotTokenModel 创建一个新的 BotTokenModel
func NewBotTokenModel(db *gorm.DB) BotTokenModel {
	return &DefaultBotTokenModel{
		db: db,
	}
}

// Insert 插入一条记录
func (m *DefaultBotTokenModel) Insert(ctx context.Context, data *BotToken) (int64, error) {
	err := m.db.WithContext(ctx).Create(data).Error
	return data.ID, err
}

// FindOne 根据ID查找记录
func (m *DefaultBotTokenModel) FindOne(ctx context.Context, id int64) (*BotToken, error) {
	var result BotToken
	err := m.db.WithContext(ctx).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByCompanyID 根据公司ID查找记录
func (m *DefaultBotTokenModel) FindByCompanyID(ctx context.Context, companyID int64) (*BotToken, error) {
	var result BotToken
	err := m.db.WithContext(ctx).Where("company_id = ?", companyID).Find(&result).Error
	return &result, err
}

// FindByToken 根据Token查找记录
func (m *DefaultBotTokenModel) FindByToken(ctx context.Context, token string) (*BotToken, error) {
	var result BotToken
	err := m.db.WithContext(ctx).Where("bot_token = ?", token).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Update 更新记录
func (m *DefaultBotTokenModel) Update(ctx context.Context, data *BotToken) error {
	return m.db.WithContext(ctx).Save(data).Error
}

// UpdateStatus 更新状态
func (m *DefaultBotTokenModel) UpdateStatus(ctx context.Context, id int64, status int) error {
	return m.db.WithContext(ctx).Model(&BotToken{}).Where("id = ?", id).Update("status", status).Error
}

// Delete 删除记录
func (m *DefaultBotTokenModel) Delete(ctx context.Context, id int64) error {
	return m.db.WithContext(ctx).Delete(&BotToken{}, id).Error
}

// FindAllEnabled retrieves all enabled xbot tokens with pagination
func (m *DefaultBotTokenModel) FindAllEnabled(ctx context.Context, offset int64, pageSize int) ([]*BotToken, error) {
	var result []*BotToken
	err := m.db.WithContext(ctx).
		Where("status = ?", 1). // 1 means enabled
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&result).Error
	return result, err
}
