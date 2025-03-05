package svc

import (
	"git.168tzi.com/cash/tgbot/internal/tgCallBackServer"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"git.168tzi.com/cash/tgbot/internal/botmanager"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
)

type RpcClient struct {
	UsersCli zrpc.Client
}

// ServiceContext 包含服务所需的上下文
type ServiceContext struct {
	Config           config.Config
	BotManager       *botmanager.BotManager
	BotTokenModel    model.BotTokenModel
	TgCallBackServer *tgCallBackServer.TgCallBackServer
	RpcCli           *RpcClient
}

// NewServiceContext 创建一个新的ServiceContext
func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库连接
	db, err := gorm.Open(mysql.Open(c.DB.DataSource[0]), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// 初始化模型
	botTokenModel := model.NewBotTokenModel(db)

	// 初始化Bot管理器
	botManager := botmanager.NewBotManager(botTokenModel, c)

	httpServer := tgCallBackServer.NewBotManager(botManager, c)

	usersCli, err := zrpc.NewClient(c.UsersRpc)
	if err != nil {
		logx.Errorf("sms rpc err(%+v)", err)
	}
	rpcCli := &RpcClient{
		UsersCli: usersCli,
	}
	return &ServiceContext{
		Config:           c,
		BotManager:       botManager,
		BotTokenModel:    botTokenModel,
		TgCallBackServer: httpServer,
		RpcCli:           rpcCli,
	}
}
