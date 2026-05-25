package cache

import (
	"context"

	"git.168tzi.com/cash/tgbot/internal/dao/model"
)

type TgBotCache interface {
	SetNameTime(ctx context.Context, key string) error
	GetNameTime(ctx context.Context, key string) (string, error)

	// 充值流程：自定义金额输入的会话暂存
	SetTopupPending(ctx context.Context, userId int64, configID int64, walletCurrency string, menuID int64) error
	GetTopupPending(ctx context.Context, userId int64) (configID int64, walletCurrency string, menuID int64, err error)
	DeleteTopupPending(ctx context.Context, userId int64) error

	// 提款流程：会话状态管理
	SetWithdrawSession(ctx context.Context, userId int64, session *WithdrawSession) error
	GetWithdrawSession(ctx context.Context, userId int64) (*WithdrawSession, error)
	DeleteWithdrawSession(ctx context.Context, userId int64) error
}

// WithdrawSession 提款流程会话
type WithdrawSession struct {
	Step          string `json:"step"`            // 当前步骤
	MenuID        int64  `json:"menu_id"`         // 关联的菜单ID
	Phone         string `json:"phone"`           // 已输入的手机号，格式：区号-号码，如 86-14545678945
	Password      string `json:"password"`        // 第一次输入的密码（Step4比对）
	Amount        string `json:"amount"`          // 提现金额
	Address       string `json:"address"`         // 提现地址
	AddressName   string `json:"address_name"`    // 地址别名
	UserAccountId int64  `json:"user_account_id"` // 提现绑定的用户账户（C 端保存的虚拟币账户）
	// WithdrawCurrency 本次提现选中的钱包币种（用户开放币种与公司开放币种交集内），大写存储。
	WithdrawCurrency string `json:"withdraw_currency"`
	// FinanceWalletType 对应 finance.WalletType（与 cashFlow.WalletType 数值一致），按选中币种从 ListUserWallet 解析；0 表示未写入，调用方按币种再解析。
	FinanceWalletType int32 `json:"finance_wallet_type"`
	CreatedAt         int64 `json:"created_at"` // 创建时间
}

// BotTokenCache bot token info 缓存接口（按 bot_token 维度缓存 *model.TgBotToken）
type BotTokenCache interface {
	SetBotInfo(ctx context.Context, token string, info *model.TgBotToken) error
	GetBotInfo(ctx context.Context, token string) (*model.TgBotToken, bool, error)
	DeleteBotInfo(ctx context.Context, token string) error
	DeleteBotInfos(ctx context.Context, tokens []string) error
}

// MenuCache 菜单缓存接口（两层粒度：单菜单 item + parentId/all 索引）
type MenuCache interface {
	// 单菜单 item
	SetMenuItem(ctx context.Context, menuId int64, item *MenuItem) error
	GetMenuItem(ctx context.Context, menuId int64) (*MenuItem, bool, error)
	MGetMenuItems(ctx context.Context, ids []int64) (map[int64]*MenuItem, []int64, error)
	SetMenuItems(ctx context.Context, items []*MenuItem) error
	DeleteMenuItem(ctx context.Context, menuId int64) error
	DeleteMenuItems(ctx context.Context, ids []int64) error

	// 子菜单 ID 索引（按 parentId 维度）
	SetChildrenIndex(ctx context.Context, companyId, agentId, parentId int64, ids []int64) error
	GetChildrenIndex(ctx context.Context, companyId, agentId, parentId int64) ([]int64, bool, error)
	DeleteChildrenIndex(ctx context.Context, companyId, agentId, parentId int64) error
	DeleteChildrenIndexes(ctx context.Context, companyId, agentId int64, parentIds []int64) error

	// 全集索引（per company/agent）
	SetAllIndex(ctx context.Context, companyId, agentId int64, ids []int64) error
	GetAllIndex(ctx context.Context, companyId, agentId int64) ([]int64, bool, error)
	DeleteAllIndex(ctx context.Context, companyId, agentId int64) error
}
