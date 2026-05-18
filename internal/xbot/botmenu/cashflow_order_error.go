package botmenu

import (
	"context"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	cashflowCodeTurnoverNotMet          int32 = 12103
	cashflowCodeWithdrawAccountAbnormal int32 = 12107
	cashflowCodeDepositAccountAbnormal  int32 = 12137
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
