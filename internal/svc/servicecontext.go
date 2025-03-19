package svc

import (
	"encoding/json"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/bothandler"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/zrpc"
	"golang.org/x/text/language"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var langFile = "etc/lang/"

// ServiceContext 包含服务所需的上下文
type ServiceContext struct {
	Config        config.Config
	BotManager    *botmanager.BotManager
	BotTokenModel model.BotTokenModel
	RpcCli        *rpcclient.RpcClient
	I18nBundle    *i18n.Bundle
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

	acCli, err := zrpc.NewClient(c.AcRpc)
	if err != nil {
		panic(err)
	}
	financeCli, err := zrpc.NewClient(c.FinanceRpc)
	if err != nil {
		panic(err)
	}

	rpcCli := &rpcclient.RpcClient{
		UsersCli:   usersCli,
		SysCli:     sysCli,
		AcCli:      acCli,
		FinanceCli: financeCli,
	}

	// 初始化模型
	botTokenModel := model.NewBotTokenModel(db)

	// 初始化Bot管理器
	botManager := botmanager.NewBotManager(botTokenModel, c.Webhook.Url)

	// 初始化i18n
	i18nBundle := i18n.NewBundle(language.English)
	i18nBundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	// 加载翻译文件
	i18nBundle.MustLoadMessageFile(langFile + "en.json")
	i18nBundle.MustLoadMessageFile(langFile + "zh.json")
	i18nBundle.MustLoadMessageFile(langFile + "vi.json")

	botManager.SetBotHandlerFunc(bothandler.NewBotHandlerFunc(rpcCli, botManager, i18nBundle))

	return &ServiceContext{
		Config:        c,
		BotManager:    botManager,
		BotTokenModel: botTokenModel,
		RpcCli:        rpcCli,
	}
}
