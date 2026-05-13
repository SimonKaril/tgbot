package config

import (
	"git.168tzi.com/cash/common/database/gorm"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config 是服务的配置结构
type Config struct {
	zrpc.RpcServerConf

	DB gorm.MysqlConfig

	Kafka struct {
		Address []string
	}

	Webhook struct {
		Url string
	}

	UsersRpc     zrpc.RpcClientConf
	SystemRpc    zrpc.RpcClientConf
	FinanceRpc   zrpc.RpcClientConf
	UserGroupRpc zrpc.RpcClientConf
	ReportsRpc   zrpc.RpcClientConf
	CashflowRpc  zrpc.RpcClientConf
	Temporal     Temporal

	// CacheExpire 缓存基础 TTL（秒），默认 86400
	CacheExpire int `json:",default=86400"`
}

type Temporal struct {
	Host      string
	Namespace string
}
