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
	NameTime = "cash:tgbot:name_time:%d"
)

type tgBotOpr struct {
	rdsCli *redis.Redis
}

func (p *tgBotOpr) SetNameTime(ctx context.Context, companyId int64) error {
	key := p.getNameTimeKey(companyId)
	currentTime := time.Now().Format(base.TimeFormatLayout)
	return p.rdsCli.SetexCtx(ctx, key, currentTime, base.GetNameExpire)
}

func (p *tgBotOpr) GetNameTime(ctx context.Context, companyId int64) (string, error) {
	key := p.getNameTimeKey(companyId)
	rest, err := p.rdsCli.GetCtx(ctx, key)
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

func (p *tgBotOpr) getNameTimeKey(companyId int64) string {
	return fmt.Sprintf(NameTime, companyId)
}
