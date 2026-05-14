package config

import "sync/atomic"

var appCfg atomic.Pointer[Config]

// RegisterAppConfig 在进程启动时注册已加载的配置（例如 NewServiceContext 内调用一次）。
func RegisterAppConfig(c *Config) {
	if c != nil {
		appCfg.Store(c)
	}
}

// WithdrawSelectableCurrencies 返回提款可选虚拟币列表（来自已注册配置，未注册时默认 USDT）。
func WithdrawSelectableCurrencies() []string {
	p := appCfg.Load()
	if p == nil {
		return []string{"USDT"}
	}
	return NormalizeWithdrawSelectableCurrencies(p.Withdraw.SelectableCurrencies)
}
