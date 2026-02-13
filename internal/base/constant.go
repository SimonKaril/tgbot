package base

const (
	StartMenuButtonOpenGame = "start_game_button"
	WelcomeText             = "welcome_text"
	ClickOpenGame           = "click_open_game"
	SelectAnOption          = "select_an_option"
	ClickButtonBelow        = "click_button_below"
	NoFunctionsFound        = "no_functions_found"
)

const (
	Switch_On  = 1 // 开启
	Switch_Off = 2 // 关闭
)

// 菜单类型 1=信息，2=子菜单，3=网页链接
const (
	MenuTypeInformation = 1
	MenuTypeSubMenu     = 2
	MenuTypeWebLink     = 3
)

const (
	FunctionKeyGetUserID          = "getUserID"
	FunctionKeyGetUserAccount     = "getUserAccount"
	FunctionKeyGetDefaultCurrency = "getDefaultCurrency"
	FunctionKeyGetVipLevel        = "getVipLevel"
)

const (
	MaximumNumberOfMenus = 10
)

const (
	TgBotMenuStart = "/start"
)

const (
	TgBotDefaultLangEN     = "en"
	TgBotDefaultLangEG     = "eg"
	TgBotDefaultLangZH     = "zh"
	TgBotDefaultLangZHHANS = "zh-hans"
)

const (
	TgBotSortStart = 1
)

const (
	GetNameExpire = 30
)

const (
	TimeFormatLayout = "2006-01-02 15:04:05"
	DateFormatLayout = "2006-01-02"
)

const (
	ChatCallBackTypeChatText     = 1
	ChatCallBackTypeInlineButton = 2
)

const (
	ReceiverTypeTgAccount = 1
	ReceiverTypeTgGroup   = 2
)

const (
	ContentTypeText  = 1
	ContentTypeImage = 2
	ContentTypeVideo = 3
	ContentTypeAudio = 4
	ContentTypeFile  = 5
)
