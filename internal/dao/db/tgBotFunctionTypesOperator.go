package db

import (
	"context"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotFunctionTypeDaoOpr struct {
	mixin.SessionMixin
}

var _ TgBotFunctionTypeDao = (*tgBotFunctionTypeDaoOpr)(nil)

func NewTgBotFunctionTypeOpr(conn gorm.DB) TgBotFunctionTypeDao {
	opr := tgBotFunctionTypeDaoOpr{}
	opr.SetTable(model.TableNameTgBotFunctionType)
	opr.SetConnection(conn)
	return &opr
}

// FindAll 获取所有功能类型
func (dao *tgBotFunctionTypeDaoOpr) FindAll(ctx context.Context) ([]*model.TgBotFunctionType, error) {
	var functionTypes []*model.TgBotFunctionType
	if err := dao.GetSessionContext(ctx).Find(&functionTypes).Error; err != nil {
		return nil, err
	}
	return functionTypes, nil
}

// FindByKey 根据功能键查找功能类型
func (dao *tgBotFunctionTypeDaoOpr) FindByKey(ctx context.Context, functionKey string) (*model.TgBotFunctionType, error) {
	var functionType model.TgBotFunctionType
	err := dao.GetSessionContext(ctx).Where("function_key = ?", functionKey).First(&functionType).Error
	if err != nil {
		return nil, err
	}
	return &functionType, nil
}
