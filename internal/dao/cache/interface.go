package cache

import (
	"context"
)

type TgBotCache interface {
	SetNameTime(ctx context.Context, key string) error
	GetNameTime(ctx context.Context, key string) (string, error)

	// 充值流程：自定义金额输入的会话暂存
	SetTopupPending(ctx context.Context, userId int64, configID int64, walletCurrency string, menuID int64) error
	GetTopupPending(ctx context.Context, userId int64) (configID int64, walletCurrency string, menuID int64, err error)
	DeleteTopupPending(ctx context.Context, userId int64) error

	// 提款流程：会话状态管理
	SetWithdrawSession(ctx context.Context, userId int64, session *WithdrawSession) error
	GetWithdrawSession(ctx context.Context, userId int64) (*WithdrawSession, error)
	DeleteWithdrawSession(ctx context.Context, userId int64) error
}

// WithdrawSession 提款流程会话
type WithdrawSession struct {
	Step        string `json:"step"`         // 当前步骤
	MenuID      int64  `json:"menu_id"`      // 关联的菜单ID
	Phone       string `json:"phone"`        // 已输入的手机号
	Password    string `json:"password"`     // 第一次输入的密码（Step4比对）
	Amount      string `json:"amount"`       // 提现金额
	Address     string `json:"address"`      // 提现地址
	AddressName string `json:"address_name"` // 地址别名
	CreatedAt   int64  `json:"created_at"`   // 创建时间
}
