package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	NameTime           = "cash:tgbot:name_time:%s"
	TopupPending       = "cash:tgbot:topup_pending:%d"
	TopupPendingTTL    = 10 * 60 // 10 分钟过期
	WithdrawSessionKey = "cash:tgbot:withdraw_session:%d"
	WithdrawSessionTTL = 30 * 60 // 30 分钟过期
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

// SetTopupPending 保存充值自定义金额的会话上下文
// value 格式: "configID:walletCurrency:menuID"
func (p *tgBotOpr) SetTopupPending(ctx context.Context, userId int64, configID int64, walletCurrency string, menuID int64) error {
	value := fmt.Sprintf("%d:%s:%d", configID, walletCurrency, menuID)
	return p.rdsCli.SetexCtx(ctx, fmt.Sprintf(TopupPending, userId), value, TopupPendingTTL)
}

// GetTopupPending 获取充值自定义金额的会话上下文
func (p *tgBotOpr) GetTopupPending(ctx context.Context, userId int64) (configID int64, walletCurrency string, menuID int64, err error) {
	value, err := p.rdsCli.GetCtx(ctx, fmt.Sprintf(TopupPending, userId))
	if err != nil {
		return 0, "", 0, err
	}
	if value == "" {
		return 0, "", 0, fmt.Errorf("no pending topup session")
	}
	parts := strings.SplitN(value, ":", 3)
	if len(parts) < 3 {
		return 0, "", 0, fmt.Errorf("invalid topup pending value: %s", value)
	}
	configID, _ = strconv.ParseInt(parts[0], 10, 64)
	walletCurrency = parts[1]
	menuID, _ = strconv.ParseInt(parts[2], 10, 64)
	return
}

// DeleteTopupPending 删除充值会话上下文
func (p *tgBotOpr) DeleteTopupPending(ctx context.Context, userId int64) error {
	_, err := p.rdsCli.DelCtx(ctx, fmt.Sprintf(TopupPending, userId))
	return err
}

// SetWithdrawSession 保存提款会话
func (p *tgBotOpr) SetWithdrawSession(ctx context.Context, userId int64, session *WithdrawSession) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return p.rdsCli.SetexCtx(ctx, fmt.Sprintf(WithdrawSessionKey, userId), string(data), WithdrawSessionTTL)
}

// GetWithdrawSession 获取提款会话
func (p *tgBotOpr) GetWithdrawSession(ctx context.Context, userId int64) (*WithdrawSession, error) {
	data, err := p.rdsCli.GetCtx(ctx, fmt.Sprintf(WithdrawSessionKey, userId))
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, fmt.Errorf("no withdraw session")
	}
	var session WithdrawSession
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return nil, err
	}
	// 检查30分钟超时
	if time.Now().Unix()-session.CreatedAt > WithdrawSessionTTL {
		p.DeleteWithdrawSession(ctx, userId)
		return nil, fmt.Errorf("withdraw session expired")
	}
	return &session, nil
}

// DeleteWithdrawSession 删除提款会话
func (p *tgBotOpr) DeleteWithdrawSession(ctx context.Context, userId int64) error {
	_, err := p.rdsCli.DelCtx(ctx, fmt.Sprintf(WithdrawSessionKey, userId))
	return err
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
