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
}
