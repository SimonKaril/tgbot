package db

import (
	"context"

	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
)

type DBOperator struct {
	TgBotTokensDao       TgBotTokensDao
	TgBotMenusDao        TgBotMenusDao
	TgBotMenuContentsDao TgBotMenuContentsDao
	TgBotFunctionTypeDao TgBotFunctionTypeDao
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
	FindByCompanyIDAndAgentID(ctx context.Context, companyID int64, agentID int64) (*model.TgBotToken, error)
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
	FindByIDAndParentId(ctx context.Context, id int64) (*[]model.TgBotMenu, error)
	FindByParentId(ctx context.Context, id int64) (*[]model.TgBotMenu, error)
	UpdateSortOrderAndEnabledAndSortByByID(ctx context.Context, menus []model.TgBotMenu) error
	FindByCompanyIDAndParentIdAndAgentId(ctx context.Context, companyId, parentId, agentId int64) (*[]model.TgBotMenu, error)
	FindByCompanyIDAndAgentIDAndParentId(ctx context.Context, companyId int64, agentId int64, parentId int64) (*[]model.TgBotMenu, error)
	// 开事务删除所有子订单
	DeleteSubMenusRecursively(ctx context.Context, menuId int64) error

	UpdateMenus(ctx context.Context, menus *[]model.TgBotMenu) error
	UpdateBotTokenByCompanyId(ctx context.Context, companyId int64, botToken string, updateBy int64) error
}

// tgBot菜单内容
type TgBotMenuContentsDao interface {
	Create(ctx context.Context, menu model.TgBotMenuContent) error
	Update(ctx context.Context, menu model.TgBotMenuContent) error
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
