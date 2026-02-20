package model

const TableNameTgBotPushReceiver = "tg_bot_push_receivers"

type TgBotPushReceiver struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement:true;comment:id" json:"id"`
	ReceiverType int32  `gorm:"column:receiver_type;not null;comment:receiver type" json:"receiver_type"`
	ReceiverName string `gorm:"column:receiver_name;not null;comment:receiver name" json:"receiver_name"`
	ReceiverTGID int64  `gorm:"column:receiver_tg_id;not null;comment:receiver tg id" json:"receiver_tg_id"`
	CreatedAt    int64  `gorm:"column:created_at;not null;comment:created at" json:"created_at"`
	UpdatedAt    int64  `gorm:"column:updated_at;not null;comment:updated at" json:"updated_at"`
}

func (*TgBotPushReceiver) TableName() string {
	return TableNameTgBotPushReceiver
}
