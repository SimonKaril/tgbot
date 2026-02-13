package model

import "gorm.io/datatypes"

const TableNameTgBotPushExtra = "tg_bot_push_extra"

type TgBotPushExtra struct {
	ID              int64                                   `gorm:"column:id;primaryKey;autoIncrement:true;comment:id" json:"id"`
	BotID           int64                                   `gorm:"column:bot_id;not null;comment:bot id" json:"bot_id"`
	ReceiverType    int32                                   `gorm:"column:receiver_type;not null;comment:receiver type" json:"receiver_type"`
	ReceiverIDs     datatypes.JSONSlice[string]             `gorm:"column:receiver_ids;not null;comment:receiver ids" json:"receiver_ids"`
	ContentType     int32                                   `gorm:"column:content_type;not null;comment:content type" json:"content_type"`
	PushContent     datatypes.JSONType[[]*TgBotPushContent] `gorm:"column:push_content;not null;comment:push content" json:"push_content"`
	PushCycle       int32                                   `gorm:"column:push_cycle;not null;comment:push cycle" json:"push_cycle"`
	PublishTimeZone string                                  `gorm:"column:publish_time_zone;not null;comment:publish time zone" json:"publish_time_zone"`
	PublishTime     int32                                   `gorm:"column:publish_time;not null;comment:publish time" json:"publish_time"`
}

// TableName TgBotPushExtra's table name
func (*TgBotPushExtra) TableName() string {
	return TableNameTgBotPushExtra
}
