package svc

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"git.168tzi.com/cash/tgbot/internal/botmanager"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
)

// ServiceContext 包含服务所需的上下文
type ServiceContext struct {
	Config        config.Config
	BotManager    *botmanager.BotManager
	BotTokenModel model.BotTokenModel
	RedisClient   *redis.Redis
}

// NewServiceContext 创建一个新的ServiceContext
func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库连接
	db, err := gorm.Open(mysql.Open(c.DB.DataSource[0]), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// 初始化Redis客户端
	redisCli, err := redis.NewRedis(c.Redis.RedisConf)

	// 初始化模型
	botTokenModel := model.NewBotTokenModel(db)

	// 初始化Bot管理器
	botManager := botmanager.NewBotManager(botTokenModel, redisCli, c)

	return &ServiceContext{
		Config:        c,
		BotManager:    botManager,
		BotTokenModel: botTokenModel,
		RedisClient:   redisCli,
	}
}
