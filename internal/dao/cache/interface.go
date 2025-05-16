package cache

import (
	"context"
)

type TgBotCache interface {
	SetNameTime(ctx context.Context, companyId int64) error
	GetNameTime(ctx context.Context, companyId int64) (string, error)
}
