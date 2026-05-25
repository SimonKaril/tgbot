package config

import (
	"strings"

	"git.168tzi.com/cash/common/database/gorm"
	"github.com/zeromicro/go-zero/zrpc"
)

// WithdrawConfig 提款相关配置
type WithdrawConfig struct {
	SelectableCurrencies []string `json:",optional"`
}

// NormalizeWithdrawSelectableCurrencies 去空、大写、按首次出现去重；若结果为空则默认 USDT。
func NormalizeWithdrawSelectableCurrencies(raw []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(raw))
	for _, c := range raw {
		key := strings.TrimSpace(strings.ToUpper(c))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	if len(out) == 0 {
		return []string{"USDT"}
	}
	return out
}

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
	SmsRpc       zrpc.RpcClientConf
	Temporal     Temporal

	// CacheExpire 缓存基础 TTL（秒），默认 86400
	CacheExpire int            `json:",default=86400"`
	Withdraw    WithdrawConfig `json:",optional"`
}

type Temporal struct {
	Host      string
	Namespace string
}
