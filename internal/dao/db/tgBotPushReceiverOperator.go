package db

import (
	"context"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotPushReceiverDaoOpr struct {
	mixin.SessionMixin
}

func (p *tgBotPushReceiverDaoOpr) Create(ctx context.Context, pushReceiver model.TgBotPushReceiver) error {
	return p.GetSessionContext(ctx).Create(&pushReceiver).Error
}

func (p *tgBotPushReceiverDaoOpr) FindByReceiverTGID(ctx context.Context, receiverTGID int64) (*model.TgBotPushReceiver, error) {
	var result model.TgBotPushReceiver
	err := p.GetSessionContext(ctx).Where("receiver_tg_id = ?", receiverTGID).First(&result).Error
	return &result, err
}

func (p *tgBotPushReceiverDaoOpr) FindByReceiverName(ctx context.Context, receiverName string) (*model.TgBotPushReceiver, error) {
	var result model.TgBotPushReceiver
	err := p.GetSessionContext(ctx).Where("receiver_name = ?", receiverName).First(&result).Error
	return &result, err
}

func (p *tgBotPushReceiverDaoOpr) FindByReceiverNameList(ctx context.Context, receiverNames []string) ([]*model.TgBotPushReceiver, error) {
	var result []*model.TgBotPushReceiver
	err := p.GetSessionContext(ctx).Where("receiver_name IN ?", receiverNames).Find(&result).Error
	return result, err
}

func NewTgBotPushReceiverOpr(conn gorm.DB) TgBotPushReceiversDao {
	opr := tgBotPushReceiverDaoOpr{}
	opr.SetTable(model.TableNameTgBotPushReceiver)
	opr.SetConnection(conn)
	return &opr
}

var _ TgBotPushReceiversDao = (*tgBotPushReceiverDaoOpr)(nil)
