package db

import (
	"context"
	"time"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotRechargeConfigsDaoOpr struct {
	mixin.SessionMixin
}

func NewTgBotRechargeConfigsOpr(conn gorm.DB) TgBotRechargeConfigsDao {
	opr := tgBotRechargeConfigsDaoOpr{}
	opr.SetTable(model.TableNameTgBotRechargeConfig)
	opr.SetConnection(conn)
	return &opr
}

func (t *tgBotRechargeConfigsDaoOpr) Create(ctx context.Context, data model.TgBotRechargeConfig) (int64, error) {
	if err := t.GetSessionContext(ctx).Create(&data).Error; err != nil {
		return 0, err
	}
	return data.ID, nil
}

func (t *tgBotRechargeConfigsDaoOpr) BatchCreate(ctx context.Context, data []model.TgBotRechargeConfig) error {
	if len(data) == 0 {
		return nil
	}
	return t.GetSessionContext(ctx).Create(&data).Error
}

func (t *tgBotRechargeConfigsDaoOpr) Update(ctx context.Context, data model.TgBotRechargeConfig) error {
	return t.GetSessionContext(ctx).Save(&data).Error
}

func (t *tgBotRechargeConfigsDaoOpr) UpdateStatus(ctx context.Context, id int64, status int32, operatorID int64) error {
	now := time.Now().UnixMilli()
	updates := map[string]interface{}{
		"status":      status,
		"operator_id": operatorID,
		"updated_at":  now,
	}
	if status == model.RechargeConfigStatusDeleted {
		updates["deleted_at"] = now
	}
	return t.GetSessionContext(ctx).Model(&model.TgBotRechargeConfig{}).
		Where("id = ? AND status != ?", id, model.RechargeConfigStatusDeleted).
		Updates(updates).Error
}

func (t *tgBotRechargeConfigsDaoOpr) SoftDeleteByID(ctx context.Context, id int64, operatorID int64) error {
	return t.UpdateStatus(ctx, id, model.RechargeConfigStatusDeleted, operatorID)
}

func (t *tgBotRechargeConfigsDaoOpr) SoftDeleteByMenuID(ctx context.Context, menuID int64, operatorID int64) error {
	now := time.Now().UnixMilli()
	return t.GetSessionContext(ctx).Model(&model.TgBotRechargeConfig{}).
		Where("menu_id = ? AND status != ?", menuID, model.RechargeConfigStatusDeleted).
		Updates(map[string]interface{}{
			"status":      model.RechargeConfigStatusDeleted,
			"deleted_at":  now,
			"operator_id": operatorID,
			"updated_at":  now,
		}).Error
}

func (t *tgBotRechargeConfigsDaoOpr) FindList(ctx context.Context, companyID int64, botID int64) ([]*model.TgBotRechargeConfig, error) {
	result := make([]*model.TgBotRechargeConfig, 0)
	query := t.GetSessionContext(ctx).Where("status != ?", model.RechargeConfigStatusDeleted)
	if companyID > 0 {
		query = query.Where("company_id = ?", companyID)
	}
	if botID > 0 {
		query = query.Where("bot_id = ?", botID)
	}
	err := query.Order("sort_order ASC").Order("id ASC").Find(&result).Error
	return result, err
}

func (t *tgBotRechargeConfigsDaoOpr) FindByMenuID(ctx context.Context, menuID int64) ([]*model.TgBotRechargeConfig, error) {
	result := make([]*model.TgBotRechargeConfig, 0)
	err := t.GetSessionContext(ctx).
		Where("menu_id = ? AND status != ?", menuID, model.RechargeConfigStatusDeleted).
		Order("sort_order ASC").Order("id ASC").
		Find(&result).Error
	return result, err
}

func (t *tgBotRechargeConfigsDaoOpr) FindByID(ctx context.Context, id int64) (*model.TgBotRechargeConfig, error) {
	var result model.TgBotRechargeConfig
	err := t.GetSessionContext(ctx).
		Where("id = ? AND status != ?", id, model.RechargeConfigStatusDeleted).
		First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

var _ TgBotRechargeConfigsDao = (*tgBotRechargeConfigsDaoOpr)(nil)
