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
}

type Temporal struct {
	Host      string
	Namespace string
}
