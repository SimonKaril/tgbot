package db

import (
	"context"

	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
)

type DBOperator struct {
	TgBotTokensDao        TgBotTokensDao
	TgBotMenusDao         TgBotMenusDao
	TgBotMenuContentsDao  TgBotMenuContentsDao
	TgBotFunctionTypeDao  TgBotFunctionTypeDao
	TgBotPushContentsDao  TgBotPushContentsDao
	TgBotPushExtraDao     TgBotPushExtraDao
	TgBotPushReceiversDao TgBotPushReceiversDao
	TgBotRechargeCfgDao   TgBotRechargeConfigsDao
}

// 事务操作
type TransactionDao interface {
}

// 联表查询
type JoinQueryDao interface {
}

// tgBot基本信息查询
type TgBotTokensDao interface {
	Create(ctx context.Context, tgBotToken ...model.TgBotToken) error
	FindOne(ctx context.Context, id int64) (*model.TgBotToken, error)
	FindByCompanyIDAndAgentIDAndBotId(ctx context.Context, companyID int64, agentID int64, botId int64) (*model.TgBotToken, error)
	FindByCompanyIDAndAgentIDAndBotType(ctx context.Context, companyID int64, agentID int64, botType int32) (*model.TgBotToken, error)
	FindByCompanyIDAndAgentIDAndToken(ctx context.Context, companyID int64, agentID int64, token string) (*model.TgBotToken, error)
	FindByBotType(ctx context.Context, botType int32) ([]*model.TgBotToken, error)
	FindByToken(ctx context.Context, token string) (*model.TgBotToken, error)
	Update(ctx context.Context, data model.TgBotToken) error
	UpdateStatus(ctx context.Context, id int64, status int, updateBy int64, updateByAccount string) error
	Delete(ctx context.Context, id int64) error
	FindAllEnabled(ctx context.Context, offset int64, pageSize int) ([]*model.TgBotToken, error)
	UpdateToken(ctx context.Context, data model.TgBotToken) error
	SearchBotList(ctx context.Context, userType users.UserType, companyID, userID int64, agentIDs []int64, status []int32, botType []int32, defLang []string, updateByAccount string, startTime, endTime int64, searchTimeType int32, page, pageSize int32) ([]*model.TgBotToken, int64, error)
}

// tgBot菜单信息
type TgBotMenusDao interface {
	Create(ctx context.Context, menu *model.TgBotMenu) (int64, error)
	Update(ctx context.Context, menu model.TgBotMenu) error
	FindOne(ctx context.Context, id int64) (*model.TgBotMenu, error)
	Delete(ctx context.Context, id int64) error
	FindByCompanyIdAndAgentId(ctx context.Context, companyId, agentId int64) (*[]model.TgBotMenu, error)
	FindByCompanyIDAndAgentID(ctx context.Context, companyId int64, agentId int64) (*[]model.TgBotMenu, error)
	FindByCompanyIDAndAgentIDAndBotId(ctx context.Context, companyId int64, agentId int64, botId int64) (*[]model.TgBotMenu, error)
	FindByIDAndParentId(ctx context.Context, id int64) (*[]model.TgBotMenu, error)
	FindByParentId(ctx context.Context, id int64) (*[]model.TgBotMenu, error)
	UpdateSortOrderAndEnabledAndSortByByID(ctx context.Context, menus []model.TgBotMenu) error
	FindByCompanyIDAndParentIdAndAgentId(ctx context.Context, companyId, parentId, agentId int64) (*[]model.TgBotMenu, error)
	FindByCompanyIDAndAgentIDAndParentId(ctx context.Context, companyId int64, agentId int64, parentId int64) (*[]model.TgBotMenu, error)
	FindByCompanyIDAndParentIdAndAgentIdAndBotId(ctx context.Context, companyId int64, parentId int64, agentId int64, botId int64) (*[]model.TgBotMenu, error)
	// 开事务删除所有子订单
	DeleteSubMenusRecursively(ctx context.Context, menuId int64) error

	UpdateMenus(ctx context.Context, menus *[]model.TgBotMenu) error
	UpdateBotTokenByCompanyId(ctx context.Context, companyId int64, botToken string, updateBy int64) error
}

// tgBot菜单内容
type TgBotMenuContentsDao interface {
	Create(ctx context.Context, menu model.TgBotMenuContent) error
	Update(ctx context.Context, menus []*model.TgBotMenuContent) error
	FindByMenuIDs(ctx context.Context, menuIds []int64) (*[]model.TgBotMenuContent, error)
	FindOne(ctx context.Context, id int64) (*model.TgBotMenuContent, error)
	FindByMenuID(ctx context.Context, menuId int64) (*model.TgBotMenuContent, error)
	UpdateByMenuID(ctx context.Context, menu model.TgBotMenuContent) error
	DeleteByMenuID(ctx context.Context, menuId int64) error
	DeleteByParentID(ctx context.Context, parentId int64) error
}

// 功能信息表
type TgBotFunctionTypeDao interface {
	// 获取所有功能类型
	FindAll(ctx context.Context) ([]*model.TgBotFunctionType, error)
	// 根据功能键查找功能类型
	FindByKey(ctx context.Context, functionKey string) (*model.TgBotFunctionType, error)
}

// 推送额外信息表
type TgBotPushExtraDao interface {
	Create(ctx context.Context, pushExtra model.TgBotPushExtra) error
	Update(ctx context.Context, pushExtra *model.TgBotPushExtra) error
	FindByBotID(ctx context.Context, botID int64) (*model.TgBotPushExtra, error)
	FindByBotIDList(ctx context.Context, botIDList []int64) ([]*model.TgBotPushExtra, error)
	FindAll(ctx context.Context) ([]*model.TgBotPushExtra, error)
}

// 推送内容表
type TgBotPushContentsDao interface {
	FindByCategory(ctx context.Context, category int32) ([]*model.TgBotPushContent, error)
	FindAll(ctx context.Context) ([]*model.TgBotPushContent, error)
}

// 推送接收者表
type TgBotPushReceiversDao interface {
	Create(ctx context.Context, pushReceiver model.TgBotPushReceiver) error
	FindByReceiverTGID(ctx context.Context, receiverTGID int64) (*model.TgBotPushReceiver, error)
	FindByReceiverName(ctx context.Context, receiverName string) (*model.TgBotPushReceiver, error)
	FindByReceiverNameList(ctx context.Context, receiverNames []string) ([]*model.TgBotPushReceiver, error)
}

// TG Bot 充值配置
type TgBotRechargeConfigsDao interface {
	Create(ctx context.Context, data model.TgBotRechargeConfig) (int64, error)
	BatchCreate(ctx context.Context, data []model.TgBotRechargeConfig) error
	Update(ctx context.Context, data model.TgBotRechargeConfig) error
	UpdateStatus(ctx context.Context, id int64, status int32, operatorID int64) error
	SoftDeleteByID(ctx context.Context, id int64, operatorID int64) error
	SoftDeleteByMenuID(ctx context.Context, menuID int64, operatorID int64) error
	FindList(ctx context.Context, companyID int64, botID int64) ([]*model.TgBotRechargeConfig, error)
	FindByMenuID(ctx context.Context, menuID int64) ([]*model.TgBotRechargeConfig, error)
	FindByID(ctx context.Context, id int64) (*model.TgBotRechargeConfig, error)
}
