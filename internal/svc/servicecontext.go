package svc

import (
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/bothandler"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ServiceContext 包含服务所需的上下文
type ServiceContext struct {
	Config        config.Config
	BotManager    *botmanager.BotManager
	BotTokenModel model.BotTokenModel
	RpcCli        *rpcclient.RpcClient
}

// NewServiceContext 创建一个新的ServiceContext
func NewServiceContext(c config.Config) *ServiceContext {

	// 初始化数据库连接
	db, err := gorm.Open(mysql.Open(c.DB.DataSource[0]), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	usersCli, err := zrpc.NewClient(c.UsersRpc)
	if err != nil {
		panic(err)
	}

	sysCli, err := zrpc.NewClient(c.SystemRpc)
	if err != nil {
		panic(err)
	}

	rpcCli := &rpcclient.RpcClient{
		UsersCli: usersCli,
		SysCli:   sysCli,
	}

	// 初始化模型
	botTokenModel := model.NewBotTokenModel(db)

	// 初始化Bot管理器
	botManager := botmanager.NewBotManager(botTokenModel, c.Webhook.Url)

	botManager.SetBotHandlerFunc(bothandler.NewBotHandlerFunc(rpcCli, botManager))

	return &ServiceContext{
		Config:        c,
		BotManager:    botManager,
		BotTokenModel: botTokenModel,
		RpcCli:        rpcCli,
	}
}
