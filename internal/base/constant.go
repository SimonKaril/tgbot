package base

const (
	StartMenuButtonOpenGame = "start_game_button"
	WelcomeText             = "welcome_text"
	ClickOpenGame           = "click_open_game"
)

const (
	CURRENCY_NAME_CNY  = "CNY"
	CURRENCY_NAME_USDT = "USDT"
	CURRENCY_NAME_VND  = "VND"
	CURRENCY_NAME_INR  = "INR"
)

var Currency2TryAmount = map[string]string{
	CURRENCY_NAME_CNY:  "10000000",
	CURRENCY_NAME_USDT: "10000000",
	CURRENCY_NAME_VND:  "35000000",
	CURRENCY_NAME_INR:  "10000000",
}
