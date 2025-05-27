package cache

import (
	"context"
	"fmt"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"time"
)

const (
	NameTime = "cash:tgbot:name_time:%s"
)

type tgBotOpr struct {
	rdsCli *redis.Redis
}

func (p *tgBotOpr) SetNameTime(ctx context.Context, key string) error {
	currentTime := time.Now().Format(base.TimeFormatLayout)
	return p.rdsCli.SetexCtx(ctx, p.getNameTimeKey(key), currentTime, base.GetNameExpire)
}

func (p *tgBotOpr) GetNameTime(ctx context.Context, key string) (string, error) {
	rest, err := p.rdsCli.GetCtx(ctx, p.getNameTimeKey(key))
	if err != nil {
		return "", err
	}
	return rest, nil
}

func NewTgBotOpr(cli *redis.Redis) TgBotCache {
	opr := &tgBotOpr{
		rdsCli: cli,
	}
	if !opr.rdsCli.Ping() {
		logx.Errorf("connection error")
		panic(0)
	}
	return opr
}

var _ TgBotCache = (*tgBotOpr)(nil)

func (p *tgBotOpr) getNameTimeKey(key string) string {
	return fmt.Sprintf(NameTime, key)
}
