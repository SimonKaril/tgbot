package db

import (
	"context"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotPushExtraDaoOpr struct {
	mixin.SessionMixin
}

func (p *tgBotPushExtraDaoOpr) Create(ctx context.Context, pushExtra model.TgBotPushExtra) error {
	return p.GetSessionContext(ctx).Create(&pushExtra).Error
}

func (p *tgBotPushExtraDaoOpr) Update(ctx context.Context, pushExtra *model.TgBotPushExtra) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotPushExtra{}).
		Select("receiver_type", "receiver_ids", "content_type", "push_content", "push_cycle", "publish_time_zone", "publish_time").
		Where("bot_id = ?", pushExtra.BotID).Updates(map[string]interface{}{
		"receiver_type":     pushExtra.ReceiverType,
		"receiver_ids":      pushExtra.ReceiverIDs,
		"content_type":      pushExtra.ContentType,
		"push_content":      pushExtra.PushContent,
		"push_cycle":        pushExtra.PushCycle,
		"publish_time_zone": pushExtra.PublishTimeZone,
		"publish_time":      pushExtra.PublishTime,
	}).Error
}

func (p *tgBotPushExtraDaoOpr) FindByBotID(ctx context.Context, botID int64) (*model.TgBotPushExtra, error) {
	var result model.TgBotPushExtra
	err := p.GetSessionContext(ctx).Where("bot_id = ?", botID).First(&result).Error
	return &result, err
}

func (p *tgBotPushExtraDaoOpr) FindByBotIDList(ctx context.Context, botIDList []int64) ([]*model.TgBotPushExtra, error) {
	var result []*model.TgBotPushExtra
	err := p.GetSessionContext(ctx).Where("bot_id IN ?", botIDList).Find(&result).Error
	return result, err
}

func (p *tgBotPushExtraDaoOpr) FindAll(ctx context.Context) ([]*model.TgBotPushExtra, error) {
	var result []*model.TgBotPushExtra
	err := p.GetSessionContext(ctx).Find(&result).Error
	return result, err
}

func NewTgBotPushExtraOpr(conn gorm.DB) TgBotPushExtraDao {
	opr := tgBotPushExtraDaoOpr{}
	opr.SetTable(model.TableNameTgBotPushExtra)
	opr.SetConnection(conn)
	return &opr
}

var _ TgBotPushExtraDao = (*tgBotPushExtraDaoOpr)(nil)
