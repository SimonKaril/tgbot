package botmenu

import (
	"context"
	"strconv"
	"strings"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/go-telegram/bot"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// IsPositiveIntegerText 判断是否为正整数文本（仅数字，不含小数点、符号、空格）。
func IsPositiveIntegerText(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// validateTopupAmount 校验充值金额：正整数 + 可选限额。失败返回提示文案，成功 ok=true。
func validateTopupAmount(amount string, depositConfig *cashFlow.GetDepositConfigResponse, localizer *i18n.Localizer) (ok bool, errText string) {
	if !IsPositiveIntegerText(amount) {
		return false, localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupAmountMustInteger})
	}
	amountInt, err := strconv.ParseInt(strings.TrimSpace(amount), 10, 64)
	if err != nil || amountInt <= 0 {
		return false, localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupAmountMustInteger})
	}
	if depositConfig != nil && depositConfig.DepositConfig != nil && depositConfig.DepositConfig.Extra != nil {
		extra := depositConfig.DepositConfig.Extra
		if extra.LowestAmount > 0 && amountInt < extra.LowestAmount {
			return false, localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupAmountBelowMinimum})
		}
		if extra.HighestAmount > 0 && amountInt > extra.HighestAmount {
			return false, localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupAmountExceedLimit})
		}
	}
	return true, ""
}

// SendTopupAmountFormatError 发送充值金额格式错误提示（保留 pending，供用户重新输入）。
func SendTopupAmountFormatError(ctx context.Context, b *bot.Bot, chatID int64, userLang string, i18nBundle *i18n.Bundle) error {
	localizer := i18n.NewLocalizer(i18nBundle, userLang)
	text := localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: base.TopupAmountMustInteger})
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: text})
	return err
}

// sendTopupAmountValidationError 发送校验失败提示（不清理 pending）。
func sendTopupAmountValidationError(ctx context.Context, b *bot.Bot, chatID int64, errText string) error {
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: errText})
	return err
}
