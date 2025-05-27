package cache

import (
	"context"
)

type TgBotCache interface {
	SetNameTime(ctx context.Context, key string) error
	GetNameTime(ctx context.Context, key string) (string, error)
}
