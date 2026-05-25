package botmenu

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"

	"github.com/go-telegram/bot"
	"github.com/nyaruka/phonenumbers"
)

// loadWithdrawPhoneRegionLimits 从系统配置拉取支持的国际区号；value 为该国手机号的位数要求（0 表示不校验位数，仅依赖 libphonenumber）。
func loadWithdrawPhoneRegionLimits(ctx context.Context, rpc *rpcclient.RpcClient) (map[string]int32, error) {
	resp, err := rpc.GetSystemRpcClient().ListCountryPhoneCodeInfo(ctx, &system.ListCountryPhoneCodeInfoRequest{})
	if err != nil {
		return nil, err
	}
	br := resp.GetBaseResp()
	if br == nil || br.GetCode() != svcErr.Success {
		code, msg := int32(0), ""
		if br != nil {
			code, msg = br.GetCode(), br.GetMessage()
		}
		return nil, fmt.Errorf("ListCountryPhoneCodeInfo code=%d msg=%s", code, msg)
	}
	out := make(map[string]int32)
	for _, row := range resp.GetListCountryPhoneCodeInfo() {
		key := normalizeCallingCodeDigits(row.GetPhoneCode())
		if key == "" || !isNumericOnly(key) {
			continue
		}
		out[key] = row.GetLimitLength()
	}
	return out, nil
}

func normalizeCallingCodeDigits(code string) string {
	code = strings.TrimSpace(code)
	code = strings.TrimPrefix(code, "+")
	for strings.HasPrefix(code, "0") && len(code) > 1 {
		code = strings.TrimPrefix(code, "0")
	}
	return code
}

// normalizeWithdrawPhoneInput 将用户输入规范为仅含数字的字符串：允许 +、空白、横线、括号、点等常见分隔符；出现其他字符则视为不合法。
func normalizeWithdrawPhoneInput(raw string) (digits string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
			continue
		}
		if unicode.IsSpace(r) || r == '+' || r == '-' || r == '(' || r == ')' || r == '.' {
			continue
		}
		return "", false
	}
	out := b.String()
	if out == "" {
		return "", false
	}
	return out, true
}

// validateWithdrawPhone 先匹配系统支持的区号，再用 libphonenumber 校验号码格式。
// 返回区号-号码格式（如 86-14545678945）供 SendSmsCode / PutMemberPhone；unsupported 表示区号不在系统配置中；invalidFormat 表示号码不合法或与配置位数不一致。
func validateWithdrawPhone(phoneDigits string, regionLimits map[string]int32) (formatted string, unsupportedRegion, invalidFormat bool) {
	phoneDigits = strings.TrimSpace(phoneDigits)
	if phoneDigits == "" || !isNumericOnly(phoneDigits) {
		return "", false, true
	}
	if len(regionLimits) == 0 {
		return "", true, false
	}

	matchedCode := ""
	for code := range regionLimits {
		if len(code) == 0 {
			continue
		}
		if strings.HasPrefix(phoneDigits, code) {
			if len(code) > len(matchedCode) {
				matchedCode = code
			}
		}
	}
	if matchedCode == "" {
		return "", true, false
	}

	national := phoneDigits[len(matchedCode):]
	if national == "" || !isNumericOnly(national) {
		return "", false, true
	}

	num, err := phonenumbers.Parse("+"+phoneDigits, "")
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", false, true
	}
	cc := int(num.GetCountryCode())
	if cc <= 0 {
		return "", false, true
	}
	ccKey := strconv.Itoa(cc)
	lim, inList := regionLimits[ccKey]
	if !inList {
		return "", true, false
	}
	nsn := phonenumbers.GetNationalSignificantNumber(num)
	if nsn == "" {
		return "", false, true
	}
	if lim > 0 && int32(len(nsn)) != lim {
		return "", false, true
	}

	return strconv.Itoa(cc) + "-" + nsn, false, false
}

func withdrawSendPhoneHint(ctx context.Context, b *bot.Bot, chatID int64, text string) {
	if text == "" {
		return
	}
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: text})
}
