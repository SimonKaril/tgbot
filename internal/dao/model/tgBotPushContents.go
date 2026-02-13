package model

const TableNameTgBotPushContent = "tg_bot_push_contents"

type TgBotPushContent struct {
	ID                int64  `gorm:"column:id;primaryKey;autoIncrement:true;comment:id" json:"id"`
	Category          int32  `gorm:"column:category;not null;comment:category" json:"category"`
	CategoryName      string `gorm:"column:category_name;not null;comment:category name" json:"category_name"`
	CategorySortOrder int32  `gorm:"column:category_sort_order;not null;comment:category sort order" json:"category_sort_order"`
	Title             string `gorm:"column:title;not null;comment:title" json:"title"`
	TitleSortOrder    int32  `gorm:"column:title_sort_order;not null;comment:title sort order" json:"title_sort_order"`
	Status            int32  `gorm:"column:status;not null;comment:status" json:"status"`
	CreatedAt         int64  `gorm:"column:created_at;not null;comment:created at" json:"created_at"`
	UpdatedAt         int64  `gorm:"column:updated_at;not null;comment:updated at" json:"updated_at"`
}

// TableName TgBotPushContent's table name
func (*TgBotPushContent) TableName() string {
	return TableNameTgBotPushContent
}
