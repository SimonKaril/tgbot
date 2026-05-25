package model

const TableNameTgBotRechargeConfig = "tg_bot_recharge_configs"

const (
	RechargeConfigStatusNormal   int32 = 1 // 正常
	RechargeConfigStatusDisabled int32 = 2 // 停用
	RechargeConfigStatusDeleted  int32 = 3 // 删除
)

// TgBotRechargeConfig TG Bot 充值配置明细表
type TgBotRechargeConfig struct {
	ID              int64  `gorm:"column:id;primaryKey;autoIncrement:true;comment:主键ID" json:"id"`
	MenuID          int64  `gorm:"column:menu_id;not null;default:0;comment:关联的 tg_bot_menus 表的 id" json:"menu_id"`
	BotID           int64  `gorm:"column:bot_id;not null;default:0;comment:关联的 tg_bot_tokens 表的 id" json:"bot_id"`
	CompanyID       int64  `gorm:"column:company_id;not null;default:0;comment:公司 id" json:"company_id"`
	WalletType      string `gorm:"column:wallet_type;type:varchar(16);not null;default:'';comment:钱包类型: CNY, USDT" json:"wallet_type"`
	ChannelType     int32  `gorm:"column:channel_type;not null;default:1;comment:通道类型: 1=自营通道 2=三方通道" json:"channel_type"`
	DepositConfigID int64  `gorm:"column:deposit_config_id;not null;default:0;comment:对应充值配置ID(关联具体的支付配置表)" json:"deposit_config_id"`
	PayMode         string `gorm:"column:pay_mode;type:varchar(32);not null;default:'';comment:支付类型/模式" json:"pay_mode"`
	AliasName       string `gorm:"column:alias_name;type:varchar(126);not null;default:'';comment:前台别名(TG界面按钮显示的名称)" json:"alias_name"`
	SortOrder       int32  `gorm:"column:sort_order;not null;default:0;comment:排序: 数值越小越靠前" json:"sort_order"`
	Status          int32  `gorm:"column:status;not null;default:1;comment:状态: 1=正常 2=停用 3=删除" json:"status"`
	OperatorID      int64  `gorm:"column:operator_id;not null;default:0;comment:最后操作者 id" json:"operator_id"`
	CreatedAt       int64  `gorm:"column:created_at;not null;autoCreateTime:milli;comment:创建时间" json:"created_at"`
	UpdatedAt       int64  `gorm:"column:updated_at;not null;autoUpdateTime:milli;comment:更新时间" json:"updated_at"`
	CreateBy        int64  `gorm:"column:create_by;not null;default:0;comment:创建者" json:"create_by"`
	DeletedAt       int64  `gorm:"column:deleted_at;not null;default:0;comment:删除时间: 0=未删除" json:"deleted_at"`
}

func (*TgBotRechargeConfig) TableName() string {
	return TableNameTgBotRechargeConfig
}
