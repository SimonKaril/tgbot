package base

type TgUpdateStruct struct {
	UserChatId   int64
	LangCode     string // 该字段会换成我们内部语言格式
	InitLangCode string
	FirstName    string
	LastName     string
	UserName     string
	Text         string
	UserId       int64
}
