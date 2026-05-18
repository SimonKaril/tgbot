package botmenu

import (
	"context"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

const (
	cashflowCodeTurnoverNotMet          int32 = 12103
	cashflowCodeWithdrawAccountAbnormal int32 = 12107
	cashflowCodeDepositAccountAbnormal  int32 = 12137
)

func cashflowBaseRespCode(br *cashFlow.BaseResponse) int32 {
	if br == nil {
		return 0
	}
	return br.GetCode()
}

func localizeCashflowOrderError(localizer *i18n.Localizer, code int32) (string, bool) {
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

func sendCashflowOrderError(ctx context.Context, b *bot.Bot, chatID int64, localizer *i18n.Localizer, code int32) error {
	msg, ok := localizeCashflowOrderError(localizer, code)
	if !ok {
		return nil
	}
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: msg})
	return err
}
