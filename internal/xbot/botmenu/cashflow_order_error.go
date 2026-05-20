package botmenu

import (
	"context"
	"fmt"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"github.com/go-telegram/bot"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	cashflowCodeTurnoverNotMet          = svcErr.SvcErrorInsufficientAmountFlow // 12103 流水不足（仅建单后）
	cashflowCodeWithdrawAccountAbnormal = svcErr.SvcErrorUserNotAllowWithdraw   // 12107
	cashflowCodeDepositAccountAbnormal  = svcErr.SvcErrorUserDepositNotAllow    // 12137
)

type cashflowBaseRespGetter interface {
	GetBaseResp() *cashFlow.BaseResponse
}

// cashflowCreateOrderBaseCode 直接从 BaseResp 读取业务错误码。
func cashflowCreateOrderBaseCode(br *cashFlow.BaseResponse) int32 {
	if br == nil {
		return 0
	}
	return br.GetCode()
}

func cashflowCreateOrderSucceeded(code int32) bool {
	return code == svcErr.Success || code == 0
}

// evaluateCashflowCreateOrderResult 判断创建充值/提现订单是否应中断（直接依据 BaseResp.Code）。
func evaluateCashflowCreateOrderResult(resp cashflowBaseRespGetter, err error) (code int32, shouldAbort bool) {
	code = 0
	if resp != nil {
		code = cashflowCreateOrderBaseCode(resp.GetBaseResp())
	}
	if err != nil {
		return code, true
	}
	if resp == nil {
		return code, true
	}
	return code, !cashflowCreateOrderSucceeded(code)
}

// cashflowOrderErrorMessage 按错误码直接映射 i18n 文案。
func cashflowOrderErrorMessage(localizer *i18n.Localizer, code int32) (string, bool) {
	var messageID string
	switch code {
	case cashflowCodeTurnoverNotMet:
		messageID = base.WithdrawTurnoverNotMet
	case cashflowCodeWithdrawAccountAbnormal:
		messageID = base.WithdrawAccountAbnormal
	case cashflowCodeDepositAccountAbnormal:
		messageID = base.TopupAccountAbnormal
	case svcErr.SvcErrorPayPassword:
		messageID = base.PayPasswordWrong
	default:
		return "", false
	}
	return localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: messageID}), true
}

// notifyCashflowCreateOrderErrorByCode 根据错误码向用户发送已知提示；返回是否已发送映射文案。
func notifyCashflowCreateOrderErrorByCode(ctx context.Context, b *bot.Bot, chatID int64, localizer *i18n.Localizer, code int32) bool {
	msg, ok := cashflowOrderErrorMessage(localizer, code)
	if !ok {
		return false
	}
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: msg})
	if err != nil {
		logx.WithContext(ctx).Errorf("notifyCashflowCreateOrderErrorByCode SendMessage err: %v, code: %d, chatID: %d", err, code, chatID)
	}
	return true
}

// notifyCashflowCreateOrderErrorHintByCode 提款流程使用（与 notify 相同映射，走 hint 发送）。
func notifyCashflowCreateOrderErrorHintByCode(ctx context.Context, b *bot.Bot, chatID int64, localizer *i18n.Localizer, code int32) bool {
	msg, ok := cashflowOrderErrorMessage(localizer, code)
	if !ok {
		return false
	}
	withdrawSendPhoneHint(ctx, b, chatID, msg)
	return true
}

// handleCashflowCreateOrderFailure 创建订单失败时：记录日志并按 code 提示用户。
func handleCashflowCreateOrderFailure(ctx context.Context, b *bot.Bot, chatID int64, localizer *i18n.Localizer,
	code int32, rpcErr error, logPrefix string, useHint bool) {
	if rpcErr != nil {
		logx.WithContext(ctx).Errorf("%s rpc err: %v, code: %d, chatID: %d", logPrefix, rpcErr, code, chatID)
	}
	if code != 0 && !cashflowCreateOrderSucceeded(code) {
		logx.WithContext(ctx).Infof("%s business code: %d, chatID: %d", logPrefix, code, chatID)
	}
	if useHint {
		notifyCashflowCreateOrderErrorHintByCode(ctx, b, chatID, localizer, code)
		return
	}
	notifyCashflowCreateOrderErrorByCode(ctx, b, chatID, localizer, code)
}

// cashflowUserStatusBlockCode 建单前按账号状态拦截（流水 12103 不在此处理，由建单后 cashflow 返回）。
func cashflowUserStatusBlockCode(status users.UserStatus, forWithdraw bool) (int32, bool) {
	switch status {
	case users.UserStatus_UserStatusFreezeFunds, users.UserStatus_UserStatusDeactivated, users.UserStatus_UserStatusAbnormal:
		if forWithdraw {
			return cashflowCodeWithdrawAccountAbnormal, true
		}
		return cashflowCodeDepositAccountAbnormal, true
	case users.UserStatus_UserStatusPauseWithdraw:
		if forWithdraw {
			return cashflowCodeWithdrawAccountAbnormal, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// checkUserBeforeCashflowOrder 建单前查询用户状态；allowed=false 时 blockCode 为应提示的业务码。
func checkUserBeforeCashflowOrder(ctx context.Context, rpc *rpcclient.RpcClient, userId int64, forWithdraw bool) (blockCode int32, rpcErr error, allowed bool) {
	if userId <= 0 {
		return 0, fmt.Errorf("invalid user id"), false
	}
	resp, err := rpc.GetUserRpcClient().GetUserInfoByUserId(ctx, &users.GetUserInfoByUserIdRequest{UserId: userId})
	if err != nil {
		return 0, err, false
	}
	if resp == nil || resp.GetBaseResp() == nil || resp.GetBaseResp().GetCode() != svcErr.Success || resp.GetUser() == nil {
		code := int32(0)
		if resp != nil && resp.GetBaseResp() != nil {
			code = resp.GetBaseResp().GetCode()
		}
		return code, fmt.Errorf("get user info failed"), false
	}
	if code, blocked := cashflowUserStatusBlockCode(resp.GetUser().GetStatus(), forWithdraw); blocked {
		return code, nil, false
	}
	return 0, nil, true
}

// abortIfUserBlockedBeforeCashflowOrder 建单前校验用户状态；若应拦截则发提示并返回 true。
func abortIfUserBlockedBeforeCashflowOrder(ctx context.Context, rpc *rpcclient.RpcClient, b *bot.Bot, chatID int64,
	localizer *i18n.Localizer, userId int64, forWithdraw bool, useHint bool, logPrefix string) bool {
	blockCode, rpcErr, allowed := checkUserBeforeCashflowOrder(ctx, rpc, userId, forWithdraw)
	if allowed {
		return false
	}
	handleCashflowCreateOrderFailure(ctx, b, chatID, localizer, blockCode, rpcErr, logPrefix, useHint)
	return true
}
