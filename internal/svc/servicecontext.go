package svc

import (
	"encoding/json"
	"git.168tzi.com/cash/common/mq/kafka"
	"git.168tzi.com/cash/common/plugin/mq/broker"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/bothandler"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"golang.org/x/text/language"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var langFile = "etc/lang/"

// ServiceContext 包含服务所需的上下文
type ServiceContext struct {
	Config     config.Config
	BotManager *botmanager.BotManager
	DBOperator *db.DBOperator
	RpcCli     *rpcclient.RpcClient
	I18nBundle *i18n.Bundle
	Kafka      broker.Broker
}

// NewServiceContext 创建一个新的ServiceContext
func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化自然语言配置
	base.NaturalLangInit()

	// 初始化数据库连接
	_conn, err := gorm.Open(mysql.Open(c.DB.DataSource[0]), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	bk, err := kafka.NewKafkaBroker(c.Kafka.Address, kafka.PttRandom, kafka.CnmNewest)
	if err != nil {
		logx.Errorf("init kafka broker err (%+v)", err)
		panic(0)
	}

	usersCli, err := zrpc.NewClient(c.UsersRpc)
	if err != nil {
		panic(err)
	}

	sysCli, err := zrpc.NewClient(c.SystemRpc)
	if err != nil {
		panic(err)
	}

	financeCli, err := zrpc.NewClient(c.FinanceRpc)
	if err != nil {
		panic(err)
	}

	userGroupCli, err := zrpc.NewClient(c.UserGroupRpc)
	if err != nil {
		panic(err)
	}

	rpcCli := &rpcclient.RpcClient{
		UsersCli:     usersCli,
		SysCli:       sysCli,
		FinanceCli:   financeCli,
		UserGroupCli: userGroupCli,
	}

	conn := *_conn

	// 初始化模型
	dBOperator := &db.DBOperator{
		TgBotMenusDao:        db.NewTgBotMenusOpr(conn),
		TgBotTokensDao:       db.NewTgBotTokensOpr(conn),
		TgBotMenuContentsDao: db.NewTgBotMenuContentsOpr(conn),
		TgBotFunctionTypeDao: db.NewTgBotFunctionTypeOpr(conn),
	}

	// 初始化Bot管理器
	botManager := botmanager.NewBotManager(dBOperator, c.Webhook.Url)

	// 初始化i18n
	i18nBundle := i18n.NewBundle(language.English)
	i18nBundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	// 加载翻译文件
	i18nBundle.MustLoadMessageFile(langFile + "en.json")
	i18nBundle.MustLoadMessageFile(langFile + "zh.json")
	i18nBundle.MustLoadMessageFile(langFile + "vi.json")

	botManager.SetBotHandlerFunc(bothandler.NewBotHandlerFunc(rpcCli, botManager, i18nBundle, dBOperator))

	return &ServiceContext{
		Config:     c,
		BotManager: botManager,
		DBOperator: dBOperator,
		RpcCli:     rpcCli,
		Kafka:      bk,
	}
}
