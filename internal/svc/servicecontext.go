package svc

import (
	"encoding/json"
	"sync"

	"git.168tzi.com/cash/common/database/gorm"
	"git.168tzi.com/cash/common/mq/kafka"
	"git.168tzi.com/cash/common/plugin/mq/broker"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/dao/cache"
	"git.168tzi.com/cash/tgbot/internal/dao/cacheSync"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"git.168tzi.com/cash/tgbot/internal/xbot/bothandler"
	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"go.temporal.io/sdk/client"
	"golang.org/x/text/language"
)

var langFile = "etc/lang/"

// ServiceContext 包含服务所需的上下文
type ServiceContext struct {
	Config        config.Config
	BotManager    *botmanager.BotManager
	DBOperator    *db.DBOperator
	RpcCli        *rpcclient.RpcClient
	I18nBundle    *i18n.Bundle
	Kafka         broker.Broker
	CacheOperator *CacheOperator
	TemporalCli   client.Client
	MenuCacheSync *cacheSync.MenuCacheSync
}

// 缓存
type CacheOperator struct {
	TgBotCache cache.TgBotCache
}

// NewServiceContext 创建一个新的ServiceContext
func NewServiceContext(c config.Config) *ServiceContext {
	config.RegisterAppConfig(&c)

	// 初始化自然语言配置
	base.NaturalLangInit()

	// 初始化数据库连接
	_conn, err := gorm.Connect(&c.DB)
	if err != nil {
		logx.Errorf("db connection err(%+v)", err)
		panic(0)
	}

	redisCli, err := redis.NewRedis(c.Redis.RedisConf)
	if err != nil || !redisCli.Ping() {
		logx.Errorf("redis connect err(%+v)", err)
		panic(0)
	}

	cacheOpr := &CacheOperator{
		TgBotCache: cache.NewTgBotOpr(redisCli),
	}

	bk, err := kafka.NewKafkaBroker(c.Kafka.Address, kafka.PttRandom, kafka.CnmNewest)
	if err != nil {
		logx.Errorf("init kafka broker err (%+v)", err)
		panic(0)
	}

	rpcCli := loadRpcClient(c)
	conn := *_conn

	// 初始化模型
	dBOperator := &db.DBOperator{
		TgBotMenusDao:         db.NewTgBotMenusOpr(conn),
		TgBotTokensDao:        db.NewTgBotTokensOpr(conn),
		TgBotMenuContentsDao:  db.NewTgBotMenuContentsOpr(conn),
		TgBotFunctionTypeDao:  db.NewTgBotFunctionTypeOpr(conn),
		TgBotPushContentsDao:  db.NewTgBotPushContentsOpr(conn),
		TgBotPushExtraDao:     db.NewTgBotPushExtraOpr(conn),
		TgBotPushReceiversDao: db.NewTgBotPushReceiverOpr(conn),
		TgBotRechargeCfgDao:   db.NewTgBotRechargeConfigsOpr(conn),
	}

	// 初始化Bot管理器
	botManager := botmanager.NewBotManager(dBOperator, c.Webhook.Url, redisCli)

	// 初始化菜单缓存同步层
	menuCacheSync := cacheSync.NewMenuCacheSync(&c, redisCli, _conn)

	i18nBundle := loadI18nBundle()

	botManager.SetBotHandlerFunc(bothandler.NewBotHandlerFunc(rpcCli, botManager, i18nBundle, dBOperator, cacheOpr.TgBotCache, menuCacheSync))

	cli, err := client.Dial(client.Options{
		HostPort:  c.Temporal.Host,
		Namespace: c.Temporal.Namespace,
	})
	if err != nil {
		logx.Errorf("Unable to create Temporal client (%+v)", err)
		panic(0)
	}
	return &ServiceContext{
		Config:        c,
		BotManager:    botManager,
		DBOperator:    dBOperator,
		RpcCli:        rpcCli,
		Kafka:         bk,
		CacheOperator: cacheOpr,
		TemporalCli:   cli,
		I18nBundle:    i18nBundle,
		MenuCacheSync: menuCacheSync,
	}
}

func loadRpcClient(c config.Config) *rpcclient.RpcClient {
	rpcCli := &rpcclient.RpcClient{
		UserCli: nil,
		UserCfg: c.UsersRpc,
		UserMtx: new(sync.Mutex),

		SystemCli: nil,
		SystemCfg: c.SystemRpc,
		SystemMtx: new(sync.Mutex),

		FinanceCli: nil,
		FinanceCfg: c.FinanceRpc,
		FinanceMtx: new(sync.Mutex),

		CashflowCli: nil,
		CashflowCfg: c.CashflowRpc,
		CashflowMtx: new(sync.Mutex),

		UserGroupMemberVipCli: nil,
		UserGroupMemberVipCfg: c.UserGroupRpc,
		UserGroupMemberVipMtx: new(sync.Mutex),

		ReportsCli: nil,
		ReportsCfg: c.ReportsRpc,
		ReportsMtx: new(sync.Mutex),

		SmsCli: nil,
		SmsCfg: c.SmsRpc,
		SmsMtx: new(sync.Mutex),
	}

	return rpcCli
}

func loadI18nBundle() *i18n.Bundle {
	// 初始化i18n
	i18nBundle := i18n.NewBundle(language.English)
	i18nBundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	// 加载翻译文件
	i18nBundle.MustLoadMessageFile(langFile + "en.json")
	i18nBundle.MustLoadMessageFile(langFile + "zh.json")
	i18nBundle.MustLoadMessageFile(langFile + "vi.json")
	i18nBundle.MustLoadMessageFile(langFile + "es.json")
	i18nBundle.MustLoadMessageFile(langFile + "ko.json")
	return i18nBundle
}
