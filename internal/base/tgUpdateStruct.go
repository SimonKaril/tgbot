package base

type TgUpdateStruct struct {
	UserChatId       int64
	LangCode         string // 该字段会换成我们内部语言格式
	InitLangCode     string
	FirstName        string
	LastName         string
	UserName         string
	Text             string
	UserId           int64
	MessageID        int    // 消息ID，用于删除消息等操作
	CallBackType     int32  // 1: 聊天框消息(包括主菜单触发) 2: 内联按钮消息
	CommandArguments string // 命令参数
}
