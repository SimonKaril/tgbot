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
		Url string
	}

	GateWay struct {
		Url string
	}

	HttpCallBack struct {
		Port string
	}

	UsersRpc zrpc.RpcClientConf
	SysRpc   zrpc.RpcClientConf
}
