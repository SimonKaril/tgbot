package config

import (
	"git.168tzi.com/cash/common/database/gorm"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config 是服务的配置结构
type Config struct {
	zrpc.RpcServerConf

	DB gorm.MysqlConfig

	Webhook struct {
		Domain string
	}

	GateWay struct {
		Domain string
	}

	HttpCallBack struct {
		Domain string
	}
}
