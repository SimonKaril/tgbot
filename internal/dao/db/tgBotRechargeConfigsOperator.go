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

func (t *tgBotRechargeConfigsDaoOpr) SoftDeleteByID(ctx context.Context, id int64, operatorID int64) error {
	now := time.Now().UnixMilli()
	return t.GetSessionContext(ctx).Model(&model.TgBotRechargeConfig{}).
		Where("id = ? AND deleted_at = 0", id).
		Updates(map[string]interface{}{
			"deleted_at":  now,
			"operator_id": operatorID,
			"updated_at":  now,
		}).Error
}

func (t *tgBotRechargeConfigsDaoOpr) FindList(ctx context.Context, companyID int64, botID int64) ([]*model.TgBotRechargeConfig, error) {
	result := make([]*model.TgBotRechargeConfig, 0)
	query := t.GetSessionContext(ctx).Where("deleted_at = 0")
	if companyID > 0 {
		query = query.Where("company_id = ?", companyID)
	}
	if botID > 0 {
		query = query.Where("bot_id = ?", botID)
	}
	err := query.Order("sort_order ASC").Order("id ASC").Find(&result).Error
	return result, err
}

var _ TgBotRechargeConfigsDao = (*tgBotRechargeConfigsDaoOpr)(nil)
