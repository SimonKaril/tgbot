package botmenu

import (
	"context"

	"git.168tzi.com/cash/tgbot/internal/dao/cache"
)

// clearWithdrawSessionForTopup 进入充值流程时清除提现会话，避免文本输入被提现逻辑拦截。
func clearWithdrawSessionForTopup(ctx context.Context, tgBotCache cache.TgBotCache, userId int64) {
	if tgBotCache == nil {
		return
	}
	_ = tgBotCache.DeleteWithdrawSession(ctx, userId)
}

// clearTopupPendingForWithdraw 进入提现流程时清除充值 pending，避免文本输入被充值逻辑拦截。
func clearTopupPendingForWithdraw(ctx context.Context, tgBotCache cache.TgBotCache, userId int64) {
	clearTopupPending(ctx, tgBotCache, userId)
}

// clearTopupPending 清除充值自定义金额会话（金额已提交或流程结束）。
func clearTopupPending(ctx context.Context, tgBotCache cache.TgBotCache, userId int64) {
	if tgBotCache == nil {
		return
	}
	_ = tgBotCache.DeleteTopupPending(ctx, userId)
}
