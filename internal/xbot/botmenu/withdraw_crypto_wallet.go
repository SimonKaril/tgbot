package botmenu

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
)

const withdrawCallbackSep = "\x1e" // 分隔账户 ID / 地址 / 别名，避免地址中含冒号导致解析错误

func cashflowBaseOK(br *cashFlow.BaseResponse) bool {
	if br == nil {
		return true
	}
	c := br.GetCode()
	return c == svcErr.Success || c == 0
}

// isLikelyCryptoWithdrawAddress 粗校验虚拟币链上地址（排除纯数字银行卡号形态）。
func isLikelyCryptoWithdrawAddress(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 10 || len(s) > 200 {
		return false
	}
	allDigit := true
	for _, r := range s {
		if r < '0' || r > '9' {
			allDigit = false
			break
		}
	}
	if allDigit && len(s) >= 12 && len(s) <= 19 {
		return false
	}
	for _, r := range s {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			continue
		}
		return false
	}
	return true
}

func filterWithdrawCryptoUserAccounts(list []*cashFlow.UserAccount) []*cashFlow.UserAccount {
	out := make([]*cashFlow.UserAccount, 0, len(list))
	for _, a := range list {
		if a == nil {
			continue
		}
		addr := ""
		if a.Fields != nil {
			addr = strings.TrimSpace(a.Fields["value"])
		}
		if addr == "" || !isLikelyCryptoWithdrawAddress(addr) {
			continue
		}
		out = append(out, a)
	}
	return out
}

// filterWithdrawCryptoUserAccountsForCurrency 在链上地址形态过滤后，再按收款账户币种收窄（Currency 为空则保留，兼容旧数据）。
func filterWithdrawCryptoUserAccountsForCurrency(list []*cashFlow.UserAccount, currency string) []*cashFlow.UserAccount {
	base := filterWithdrawCryptoUserAccounts(list)
	cur := strings.TrimSpace(currency)
	if cur == "" {
		return base
	}
	out := make([]*cashFlow.UserAccount, 0, len(base))
	for _, a := range base {
		if a == nil {
			continue
		}
		if ac := strings.TrimSpace(a.GetCurrency()); ac != "" && !strings.EqualFold(ac, cur) {
			continue
		}
		out = append(out, a)
	}
	return out
}

func withdrawCryptoAccountButtonLabel(alias, addr string) string {
	a := strings.TrimSpace(alias)
	if a == "" {
		a = addr
	}
	return truncateWithdrawButtonText(fmt.Sprintf("【%s%s】", a, addr))
}

const withdrawInlineButtonMaxRunes = 48

func truncateWithdrawButtonText(s string) string {
	r := []rune(s)
	if len(r) <= withdrawInlineButtonMaxRunes {
		return s
	}
	return string(r[:withdrawInlineButtonMaxRunes-1]) + "…"
}

func financeBaseOK(br *finance.BaseResponse) bool {
	if br == nil {
		return true
	}
	c := br.GetCode()
	return c == svcErr.Success || c == 0
}

// resolveFinanceWalletTypeByCurrency 按币种从财务侧钱包列表解析实际钱包类型（等价于按 currency 查余额列表后取 type）。
func resolveFinanceWalletTypeByCurrency(ctx context.Context, rpc *rpcclient.RpcClient, userId int64, currency string) finance.WalletType {
	currency = strings.TrimSpace(currency)
	if currency == "" {
		return finance.WalletType_Cash
	}
	for _, wt := range []finance.WalletType{
		finance.WalletType_Cash,
		finance.WalletType_Bonus,
		finance.WalletType_Promotion,
	} {
		resp, err := rpc.GetFinanceRpcClient().ListUserWallet(ctx, &finance.ListUserWalletRequest{
			UserId:   userId,
			Currency: currency,
			Type:     wt,
		})
		if err != nil || resp == nil || !financeBaseOK(resp.GetBaseResp()) {
			continue
		}
		for _, w := range resp.GetWalletList() {
			if w == nil {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(w.GetCurrency()), currency) {
				if t := w.GetType(); t != finance.WalletType_UnknownType {
					return t
				}
				return wt
			}
		}
	}
	return finance.WalletType_Cash
}

func listWithdrawBoundAccountTypeIDs(ctx context.Context, rpc *rpcclient.RpcClient, companyId int64, currency string) ([]int64, error) {
	currency = strings.TrimSpace(currency)
	if currency == "" {
		return nil, fmt.Errorf("empty currency")
	}
	resp, err := rpc.GetCashflowClient().ListAccountType(ctx, &cashFlow.ListAccountTypeRequest{
		CompanyId:  companyId,
		Currencies: []string{currency},
		Bound:      1, // 提现绑定账户类型
		On:         1,
	})
	if err != nil {
		return nil, err
	}
	if !cashflowBaseOK(resp.GetBaseResp()) {
		code := int32(0)
		if br := resp.GetBaseResp(); br != nil {
			code = br.GetCode()
		}
		return nil, fmt.Errorf("ListAccountType code=%d", code)
	}
	var ids []int64
	for _, at := range resp.GetAccountTypes() {
		if at != nil && at.GetId() > 0 {
			ids = append(ids, at.GetId())
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no withdraw account type for currency %s", currency)
	}
	return ids, nil
}

func resolveWithdrawCryptoAccountTypeID(ctx context.Context, rpc *rpcclient.RpcClient, companyId int64, currency string) (int64, error) {
	ids, err := listWithdrawBoundAccountTypeIDs(ctx, rpc, companyId, currency)
	if err != nil {
		return 0, err
	}
	return ids[0], nil
}

const withdrawListUserAccountPageSize int64 = 100

func listUserAccountsByTypePaged(ctx context.Context, rpc *rpcclient.RpcClient, userId, companyId, accountTypeId int64) []*cashFlow.UserAccount {
	var out []*cashFlow.UserAccount
	for page := int64(1); page <= 20; page++ {
		resp, err := rpc.GetCashflowClient().ListUserAccount(ctx, &cashFlow.ListUserAccountRequest{
			UserId:        userId,
			CompanyId:     companyId,
			AccountTypeId: accountTypeId,
			Pagination:    &cashFlow.Pagination{Page: page, PageSize: withdrawListUserAccountPageSize},
		})
		if err != nil || !cashflowBaseOK(resp.GetBaseResp()) {
			break
		}
		batch := resp.GetUserAccounts()
		if len(batch) == 0 {
			break
		}
		out = append(out, batch...)
		if int64(len(batch)) < withdrawListUserAccountPageSize {
			break
		}
		if pg := resp.GetPagination(); pg != nil && pg.GetTotal() > 0 && page*withdrawListUserAccountPageSize >= pg.GetTotal() {
			break
		}
	}
	return out
}

// listWithdrawCryptoUserAccountsForCurrency 先按 ListAccountType（提现绑定类型）再按类型拉 ListUserAccount，等价于「账户类型下的 userAccountList」；失败时回退为全量 ListUserAccount。
func listWithdrawCryptoUserAccountsForCurrency(ctx context.Context, rpc *rpcclient.RpcClient, userId, companyId int64, currency string) []*cashFlow.UserAccount {
	currency = strings.TrimSpace(currency)
	seen := make(map[int64]struct{})
	var merged []*cashFlow.UserAccount

	if currency != "" {
		typeIDs, err := listWithdrawBoundAccountTypeIDs(ctx, rpc, companyId, currency)
		if err == nil && len(typeIDs) > 0 {
			for _, tid := range typeIDs {
				for _, ua := range listUserAccountsByTypePaged(ctx, rpc, userId, companyId, tid) {
					if ua == nil || ua.GetId() <= 0 {
						continue
					}
					if _, ok := seen[ua.GetId()]; ok {
						continue
					}
					seen[ua.GetId()] = struct{}{}
					merged = append(merged, ua)
				}
			}
		}
	}

	if len(merged) == 0 {
		for _, ua := range listUserAccountsByTypePaged(ctx, rpc, userId, companyId, 0) {
			if ua == nil || ua.GetId() <= 0 {
				continue
			}
			if _, ok := seen[ua.GetId()]; ok {
				continue
			}
			seen[ua.GetId()] = struct{}{}
			merged = append(merged, ua)
		}
	}

	return filterWithdrawCryptoUserAccountsForCurrency(merged, currency)
}

func aliasForNewWithdrawCryptoAccount(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "wallet"
	}
	runes := []rune(addr)
	if len(runes) <= 10 {
		return string(runes)
	}
	return string(runes[:4]) + "…" + string(runes[len(runes)-4:])
}

func saveWithdrawCryptoUserAccount(ctx context.Context, rpc *rpcclient.RpcClient, userId, companyId int64, currency, address string) (accountID int64, err error) {
	typeID, err := resolveWithdrawCryptoAccountTypeID(ctx, rpc, companyId, currency)
	if err != nil {
		return 0, err
	}
	req := &cashFlow.CreateUserAccountRequest{
		Alias:         aliasForNewWithdrawCryptoAccount(address),
		UserId:        userId,
		AccountTypeId: typeID,
		Currency:      currency,
		Fields:        map[string]string{"value": strings.TrimSpace(address)},
		CompanyId:     companyId,
		MultiCard:     true,
	}
	resp, err := rpc.GetCashflowClient().CreateUserAccount(ctx, req)
	if err != nil {
		return 0, err
	}
	if resp.GetBaseResp() != nil && !cashflowBaseOK(resp.GetBaseResp()) {
		return 0, fmt.Errorf("CreateUserAccount code=%d msg=%s", resp.GetBaseResp().GetCode(), resp.GetBaseResp().GetMessage())
	}
	if resp.GetId() <= 0 {
		return 0, fmt.Errorf("CreateUserAccount empty id")
	}
	return resp.GetId(), nil
}

// parseWithdrawAddressSelectCallback 解析 address_select 回调：新格式 id\x1eaddr\x1ealias；旧格式 addr:alias（无账户 id）。
func parseWithdrawAddressSelectCallback(parts []string) (userAccountID int64, addr, alias string, ok bool) {
	if len(parts) < 2 {
		return 0, "", "", false
	}
	payload := parts[1]
	if strings.Contains(payload, withdrawCallbackSep) {
		segs := strings.SplitN(payload, withdrawCallbackSep, 3)
		if len(segs) != 3 {
			return 0, "", "", false
		}
		id, err := strconv.ParseInt(strings.TrimSpace(segs[0]), 10, 64)
		if err != nil || id <= 0 {
			return 0, "", "", false
		}
		return id, strings.TrimSpace(segs[1]), strings.TrimSpace(segs[2]), true
	}
	if len(parts) >= 3 {
		return 0, strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2]), true
	}
	return 0, "", "", false
}

func withdrawSanitizeCryptoAddressInput(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
}
