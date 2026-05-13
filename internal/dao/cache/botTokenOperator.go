package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"git.168tzi.com/cash/common/utils"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	// botTokenInfoKey 单 bot 信息 key（按 bot_token 维度）
	botTokenInfoKey = "cash:tgbot:bot_token:info:%s"
)

type botTokenOpr struct {
	rdsCli      *redis.Redis
	cacheExpire int
	jitter      int
}

// NewBotTokenOpr 创建 BotTokenCache 实例
func NewBotTokenOpr(cli *redis.Redis, expire, jitter int) BotTokenCache {
	if expire <= 0 {
		expire = 1800
	}
	if jitter < 0 {
		jitter = 0
	}
	opr := &botTokenOpr{
		rdsCli:      cli,
		cacheExpire: expire,
		jitter:      jitter,
	}
	if !opr.rdsCli.Ping() {
		logx.Errorf("botTokenOpr redis connection error")
		panic(0)
	}
	return opr
}

var _ BotTokenCache = (*botTokenOpr)(nil)

func (p *botTokenOpr) expireWithJitter() int {
	if p.jitter <= 0 {
		return p.cacheExpire
	}
	return p.cacheExpire + utils.GetRandomNumber(0, p.jitter)
}

func getBotTokenInfoKey(token string) string {
	return fmt.Sprintf(botTokenInfoKey, token)
}

// SetBotInfo 缓存单 bot info；info 为 nil 写入哨兵防穿透
func (p *botTokenOpr) SetBotInfo(ctx context.Context, token string, info *model.TgBotToken) error {
	if token == "" {
		return nil
	}
	key := getBotTokenInfoKey(token)
	if info == nil {
		return p.rdsCli.SetexCtx(ctx, key, emptySentinel, sentinelExpireWithJitter())
	}
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return p.rdsCli.SetexCtx(ctx, key, string(data), p.expireWithJitter())
}

// GetBotInfo 获取 bot info；hit=true 表示缓存命中（含哨兵），info==nil 且 hit=true 表示哨兵值
func (p *botTokenOpr) GetBotInfo(ctx context.Context, token string) (*model.TgBotToken, bool, error) {
	if token == "" {
		return nil, false, nil
	}
	key := getBotTokenInfoKey(token)
	val, err := p.rdsCli.GetCtx(ctx, key)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, false, err
	}
	if len(val) == 0 {
		return nil, false, nil
	}
	if val == emptySentinel {
		return nil, true, nil
	}
	info := new(model.TgBotToken)
	if err := json.Unmarshal([]byte(val), info); err != nil {
		logx.WithContext(ctx).Errorf("GetBotInfo unmarshal err key(%s) err(%+v)", key, err)
		return nil, false, err
	}
	return info, true, nil
}

// DeleteBotInfo 删除单 bot info 缓存
func (p *botTokenOpr) DeleteBotInfo(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := p.rdsCli.DelCtx(ctx, getBotTokenInfoKey(token))
	return err
}

// DeleteBotInfos 批量删除 bot info 缓存（pipeline）
func (p *botTokenOpr) DeleteBotInfos(ctx context.Context, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}
	return p.rdsCli.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		for _, t := range tokens {
			if t == "" {
				continue
			}
			pipe.Del(ctx, getBotTokenInfoKey(t))
		}
		_, err := pipe.Exec(ctx)
		if err != nil && !errors.Is(err, redis.Nil) {
			logx.WithContext(ctx).Errorf("DeleteBotInfos pipeline exec err(%+v)", err)
		}
		return err
	})
}
