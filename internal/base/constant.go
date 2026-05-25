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

// 菜单类型 1=信息，2=子菜单，3=网页链接 4=充值 5=提款
const (
	MenuTypeInformation = 1
	MenuTypeSubMenu     = 2
	MenuTypeWebLink     = 3
	MenuTypeTopup       = 4
	MenuTypeWithdraw    = 5
)

// 充值回调数据前缀
const (
	TopupCallbackPrefix = "topup:"
)

// 充值 i18n Key
const (
	TopupRequireOneConfig    = "topup_require_one_config"
	TopupAmountExceedLimit   = "topup_amount_exceed_limit"
	TopupAmountBelowMinimum  = "topup_amount_below_minimum"
	TopupAmountMustInteger   = "topup_amount_must_integer"
	TopupSelectWallet        = "topup_select_wallet"
	TopupSelectType          = "topup_select_type"
	TopupSelectMethod        = "topup_select_method"
	TopupSelectOrEnterAmount = "topup_select_or_enter_amount"
	TopupNoChannel           = "topup_no_channel"
	TopupConfirm             = "topup_confirm"
	TopupSelfOperated        = "topup_self_operated"
	TopupThirdParty          = "topup_third_party"
	TopupAmountLimit         = "topup_amount_limit"
	TopupChannelInfo         = "topup_channel_info"
	TopupRedirecting         = "topup_redirecting"
	TopupAccountAbnormal     = "topup_account_abnormal"
)

// 支付密码（提现流程）
const (
	PayPasswordWrong = "pay_password_wrong"
)

// 提款回调数据前缀
const (
	WithdrawCallbackPrefix = "withdraw:"
)

// 提款会话步骤
const (
	WithdrawStepPhone          = "phone"
	WithdrawStepPhoneCode      = "phone_code"
	WithdrawStepPassword1      = "password_1"
	WithdrawStepPassword2      = "password_2"
	WithdrawStepRealName       = "realname"
	WithdrawStepCurrency       = "currency"
	WithdrawStepAmount         = "amount"
	WithdrawStepAddress        = "address"
	WithdrawStepPasswordVerify = "password_verify"
)

// 提款 i18n Key
const (
	WithdrawSubmitResult            = "withdraw_submit_result"
	WithdrawOrderCompletePush       = "withdraw_order_complete_push"
	WithdrawRequirePhone            = "withdraw_require_phone"
	WithdrawBindPhone               = "withdraw_bind_phone"
	WithdrawPhoneSetSuccess         = "withdraw_phone_set_success"
	WithdrawEnterPayPassword        = "withdraw_enter_pay_password"
	WithdrawReenterPayPassword      = "withdraw_reenter_pay_password"
	WithdrawPayPasswordSuccess      = "withdraw_pay_password_set_success"
	WithdrawFormatError             = "withdraw_format_error"
	WithdrawPhoneInvalidFormat      = "withdraw_phone_invalid_format"
	WithdrawPhoneRegionNotSupported = "withdraw_phone_region_not_supported"
	WithdrawEnterSmsCode            = "withdraw_enter_sms_code"
	WithdrawSmsCodeInvalid          = "withdraw_sms_code_invalid"
	WithdrawSmsSendFail             = "withdraw_sms_send_fail"
	WithdrawSmsSendCooldown         = "withdraw_sms_send_cooldown"
	WithdrawSmsVerifyFail           = "withdraw_sms_verify_fail"
	WithdrawPromptDefault           = "withdraw_default_prompt"
	WithdrawSelectCryptoAddress     = "withdraw_select_crypto_address"
	WithdrawEnterCryptoAddress      = "withdraw_enter_crypto_address"
	WithdrawInvalidAmount           = "withdraw_invalid_amount"
	WithdrawAmountExceedLimit       = "withdraw_amount_exceed_limit"
	WithdrawInsufficientBalance     = "withdraw_insufficient_balance"
	WithdrawWrongPassword           = PayPasswordWrong
	WithdrawTurnoverNotMet          = "withdraw_turnover_not_met"
	WithdrawAccountAbnormal         = "withdraw_account_abnormal"
	WithdrawSetRealName             = "withdraw_set_real_name"
	WithdrawEnterRealName           = "withdraw_enter_real_name"
	WithdrawSetRealNameButton       = "withdraw_set_real_name_button"
	WithdrawRealNameWebButton       = "withdraw_realname_web_button"
	WithdrawSelectWalletCurrency    = "withdraw_select_wallet_currency"
	WithdrawUseButtonSelectCurrency = "withdraw_use_button_select_currency"
	WithdrawAddressTextDisabled     = "withdraw_address_text_disabled"
	WithdrawNoSelectableCurrency    = "withdraw_no_selectable_currency"
)

const (
	FunctionKeyGetUserID            = "getUserID"
	FunctionKeyGetUserAccount       = "getUserAccount"
	FunctionKeyGetDefaultCurrency   = "getDefaultCurrency"
	FunctionKeyGetVipLevel          = "getVipLevel"
	FunctionKeyGetInviteCount       = "getInviteCount"
	FunctionKeyGetReferralLink      = "getReferralLink"
	FunctionKeyGetDateTime          = "getDateTime"          // 获取当前系统时间
	FunctionKeyGetDefaultBalance    = "getDefaultBalance"    // 获取用户当前余额
	FunctionKeyGetTopupAddress      = "getTopupAddress"      // 获取充值地址
	FunctionKeyGenerateTopupQRImg   = "generateTopupQRImg"   // 生成充值二维码图片
	FunctionKeyGetSecondaryCurrency = "getSecondaryCurrency" // 获取第二币种
	FunctionKeyGetSecondaryBalance  = "getSecondaryBalance"  // 获取第二币种余额
	FunctionKeyGetBankDetail        = "getBankDetail"        // 获取充值通道信息详情
	FunctionKeyGetBankName          = "getBankName"          // 获取充值通道名称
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
	//cashflow的多语言key
	CashflowLangEN = "en-US"
	CashflowLangVI = "vi-VN"
	CashflowLangZH = "zh-CN"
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

const (
	PushCycleHour = 1
	PushCycleDay  = 2
)

const (
	PushCategoryOperation     = 1
	PushCategoryFinancial     = 2
	PushCategoryBetting       = 3
	PushCategoryRegisterLogin = 4
)

const (
	PushContentStatusEnable  = 1
	PushContentStatusDisable = 2
)

const (
	TotaUserCount        = "总人数"
	TotalUserCountSuffix = "人"
	NoData               = "暂无数据"

	OperationDataCategoryTitle                     = "C端运营数据"
	OperationDataTodayWinLossTitle                 = "当日输赢"
	OperationDataYesterdayWinLossTitle             = "昨日输赢"
	OperationDataTodayDepositWithdrawDiffTitle     = "当日充提差"
	OperationDataYesterdayDepositWithdrawDiffTitle = "昨日充提差"
	OperationDataTodayDepositTotalTitle            = "当日充值总额"
	OperationDataYesterdayDepositTotalTitle        = "昨日充值总额"
	OperationDataTodayFirstDepositTitle            = "今日首存金额/人数"
	OperationDataYesterdayFirstDepositTitle        = "昨日首存金额/人数"
	OperationDataTodaySecondDepositTitle           = "今日二存金额/人数"
	OperationDataYesterdaySecondDepositTitle       = "昨日二存金额/人数"
	OperationDataTodayThirdDepositTitle            = "今日三存金额/人数"
	OperationDataYesterdayThirdDepositTitle        = "昨日三存金额/人数"
	OperationDataTodayWithdrawTotalTitle           = "当日提款值总额/人数"
	OperationDataYesterdayWithdrawTotalTitle       = "昨日提款值总额/人数"
	OperationDataTodayActivityBonusTitle           = "当日活动彩金"
	OperationDataYesterdayActivityBonusTitle       = "昨日活动彩金"

	FinancialDataCategoryTitle                   = "财务数据"
	FinancialDataTodayThirdPartyDepositTitle     = "今日三方存款"
	FinancialDataYesterdayThirdPartyDepositTitle = "昨日三方存款"
	FinancialDataTodaySelfDepositTitle           = "今日自营存款"
	FinancialDataYesterdaySelfDepositTitle       = "昨日自营存款"
	FinancialDataTodayCompanyDepositTitle        = "今日公司存款"
	FinancialDataYesterdayCompanyDepositTitle    = "昨日公司存款"

	BettingDataCategoryTitle                   = "投注数据"
	BettingDataTodayUserCountTitle             = "今日投注人数"
	BettingDataYesterdayUserCountTitle         = "昨日投注人数"
	BettingDataTodayValidBetTitle              = "今日有效投注"
	BettingDataYesterdayValidBetTitle          = "昨日有效投注"
	BettingDataTodayRebateAmountTitle          = "今日会员返水金额"
	BettingDataYesterdayRebateAmountTitle      = "昨日会员返水金额"
	BettingDataTodayAgentRebateAmountTitle     = "今日代理返水金额"
	BettingDataYesterdayAgentRebateAmountTitle = "昨日代理返水金额"

	RegisterLoginDataCategoryTitle                          = "注册登录数据"
	RegisterLoginDataTodayLoginUserCountTitle               = "今日登录人数"
	RegisterLoginDataYesterdayLoginUserCountTitle           = "昨日登录人数"
	RegisterLoginDataTodayMaxOnlineUserCountTitle           = "今日在线最大人数"
	RegisterLoginDataYesterdayMaxOnlineUserCountTitle       = "昨日在线最大人数"
	RegisterLoginDataTodayRegisterUserCountTitle            = "今日注册数"
	RegisterLoginDataYesterdayRegisterUserCountTitle        = "昨日注册数"
	RegisterLoginDataTodayBindPhoneUserCountTitle           = "今日绑定手机数"
	RegisterLoginDataYesterdayBindPhoneUserCountTitle       = "昨日绑定手机数"
	RegisterLoginDataTodayAndroidRegisterUserCountTitle     = "安卓今日注册"
	RegisterLoginDataYesterdayAndroidRegisterUserCountTitle = "安卓昨日注册"
	RegisterLoginDataTodayIosRegisterUserCountTitle         = "ios今日注册"
	RegisterLoginDataYesterdayIosRegisterUserCountTitle     = "ios昨日注册"
)

const (
	TotalUserCountKey       = "total_user_count"
	TotalUserCountSuffixKey = "total_user_count_suffix"
	NoDataKey               = "no_data"

	OperationDataCategoryTitleKey                     = "operation_data_category_title"
	OperationDataTodayWinLossTitleKey                 = "operation_data_today_win_loss_title"
	OperationDataYesterdayWinLossTitleKey             = "operation_data_yesterday_win_loss_title"
	OperationDataTodayDepositWithdrawDiffTitleKey     = "operation_data_today_deposit_withdraw_diff_title"
	OperationDataYesterdayDepositWithdrawDiffTitleKey = "operation_data_yesterday_deposit_withdraw_diff_title"
	OperationDataTodayDepositTotalTitleKey            = "operation_data_today_deposit_total_title"
	OperationDataYesterdayDepositTotalTitleKey        = "operation_data_yesterday_deposit_total_title"
	OperationDataTodayFirstDepositTitleKey            = "operation_data_today_first_deposit_title"
	OperationDataYesterdayFirstDepositTitleKey        = "operation_data_yesterday_first_deposit_title"
	OperationDataTodaySecondDepositTitleKey           = "operation_data_today_second_deposit_title"
	OperationDataYesterdaySecondDepositTitleKey       = "operation_data_yesterday_second_deposit_title"
	OperationDataTodayThirdDepositTitleKey            = "operation_data_today_third_deposit_title"
	OperationDataYesterdayThirdDepositTitleKey        = "operation_data_yesterday_third_deposit_title"
	OperationDataTodayWithdrawTotalTitleKey           = "operation_data_today_withdraw_total_title"
	OperationDataYesterdayWithdrawTotalTitleKey       = "operation_data_yesterday_withdraw_total_title"
	OperationDataTodayActivityBonusTitleKey           = "operation_data_today_activity_bonus_title"
	OperationDataYesterdayActivityBonusTitleKey       = "operation_data_yesterday_activity_bonus_title"

	FinancialDataCategoryTitleKey                   = "financial_data_category_title"
	FinancialDataTodayThirdPartyDepositTitleKey     = "financial_data_today_third_party_deposit_title"
	FinancialDataYesterdayThirdPartyDepositTitleKey = "financial_data_yesterday_third_party_deposit_title"
	FinancialDataTodaySelfDepositTitleKey           = "financial_data_today_self_deposit_title"
	FinancialDataYesterdaySelfDepositTitleKey       = "financial_data_yesterday_self_deposit_title"
	FinancialDataTodayCompanyDepositTitleKey        = "financial_data_today_company_deposit_title"
	FinancialDataYesterdayCompanyDepositTitleKey    = "financial_data_yesterday_company_deposit_title"

	BettingDataCategoryTitleKey                   = "betting_data_category_title"
	BettingDataTodayUserCountTitleKey             = "betting_data_today_user_count_title"
	BettingDataYesterdayUserCountTitleKey         = "betting_data_yesterday_user_count_title"
	BettingDataTodayValidBetTitleKey              = "betting_data_today_valid_bet_title"
	BettingDataYesterdayValidBetTitleKey          = "betting_data_yesterday_valid_bet_title"
	BettingDataTodayRebateAmountTitleKey          = "betting_data_today_rebate_amount_title"
	BettingDataYesterdayRebateAmountTitleKey      = "betting_data_yesterday_rebate_amount_title"
	BettingDataTodayAgentRebateAmountTitleKey     = "betting_data_today_agent_rebate_amount_title"
	BettingDataYesterdayAgentRebateAmountTitleKey = "betting_data_yesterday_agent_rebate_amount_title"

	RegisterLoginDataCategoryTitleKey                          = "register_login_data_category_title"
	RegisterLoginDataTodayLoginUserCountTitleKey               = "register_login_data_today_login_user_count_title"
	RegisterLoginDataYesterdayLoginUserCountTitleKey           = "register_login_data_yesterday_login_user_count_title"
	RegisterLoginDataTodayMaxOnlineUserCountTitleKey           = "register_login_data_today_max_online_user_count_title"
	RegisterLoginDataYesterdayMaxOnlineUserCountTitleKey       = "register_login_data_yesterday_max_online_user_count_title"
	RegisterLoginDataTodayRegisterUserCountTitleKey            = "register_login_data_today_register_user_count_title"
	RegisterLoginDataYesterdayRegisterUserCountTitleKey        = "register_login_data_yesterday_register_user_count_title"
	RegisterLoginDataTodayBindPhoneUserCountTitleKey           = "register_login_data_today_bind_phone_user_count_title"
	RegisterLoginDataYesterdayBindPhoneUserCountTitleKey       = "register_login_data_yesterday_bind_phone_user_count_title"
	RegisterLoginDataTodayAndroidRegisterUserCountTitleKey     = "register_login_data_today_android_register_user_count_title"
	RegisterLoginDataYesterdayAndroidRegisterUserCountTitleKey = "register_login_data_yesterday_android_register_user_count_title"
	RegisterLoginDataTodayIosRegisterUserCountTitleKey         = "register_login_data_today_ios_register_user_count_title"
	RegisterLoginDataYesterdayIosRegisterUserCountTitleKey     = "register_login_data_yesterday_ios_register_user_count_title"
)

var TitleKeyMap = map[string]string{
	TotaUserCount:        TotalUserCountKey,
	TotalUserCountSuffix: TotalUserCountSuffixKey,
	NoData:               NoDataKey,

	OperationDataCategoryTitle:                     OperationDataCategoryTitleKey,
	OperationDataTodayWinLossTitle:                 OperationDataTodayWinLossTitleKey,
	OperationDataYesterdayWinLossTitle:             OperationDataYesterdayWinLossTitleKey,
	OperationDataTodayDepositWithdrawDiffTitle:     OperationDataTodayDepositWithdrawDiffTitleKey,
	OperationDataYesterdayDepositWithdrawDiffTitle: OperationDataYesterdayDepositWithdrawDiffTitleKey,
	OperationDataTodayDepositTotalTitle:            OperationDataTodayDepositTotalTitleKey,
	OperationDataYesterdayDepositTotalTitle:        OperationDataYesterdayDepositTotalTitleKey,
	OperationDataTodayFirstDepositTitle:            OperationDataTodayFirstDepositTitleKey,
	OperationDataYesterdayFirstDepositTitle:        OperationDataYesterdayFirstDepositTitleKey,
	OperationDataTodaySecondDepositTitle:           OperationDataTodaySecondDepositTitleKey,
	OperationDataYesterdaySecondDepositTitle:       OperationDataYesterdaySecondDepositTitleKey,
	OperationDataTodayThirdDepositTitle:            OperationDataTodayThirdDepositTitleKey,
	OperationDataYesterdayThirdDepositTitle:        OperationDataYesterdayThirdDepositTitleKey,
	OperationDataTodayWithdrawTotalTitle:           OperationDataTodayWithdrawTotalTitleKey,
	OperationDataYesterdayWithdrawTotalTitle:       OperationDataYesterdayWithdrawTotalTitleKey,
	OperationDataTodayActivityBonusTitle:           OperationDataTodayActivityBonusTitleKey,
	OperationDataYesterdayActivityBonusTitle:       OperationDataYesterdayActivityBonusTitleKey,

	FinancialDataCategoryTitle:                   FinancialDataCategoryTitleKey,
	FinancialDataTodayThirdPartyDepositTitle:     FinancialDataTodayThirdPartyDepositTitleKey,
	FinancialDataYesterdayThirdPartyDepositTitle: FinancialDataYesterdayThirdPartyDepositTitleKey,
	FinancialDataTodaySelfDepositTitle:           FinancialDataTodaySelfDepositTitleKey,
	FinancialDataYesterdaySelfDepositTitle:       FinancialDataYesterdaySelfDepositTitleKey,
	FinancialDataTodayCompanyDepositTitle:        FinancialDataTodayCompanyDepositTitleKey,
	FinancialDataYesterdayCompanyDepositTitle:    FinancialDataYesterdayCompanyDepositTitleKey,

	BettingDataCategoryTitle:                   BettingDataCategoryTitleKey,
	BettingDataTodayUserCountTitle:             BettingDataTodayUserCountTitleKey,
	BettingDataYesterdayUserCountTitle:         BettingDataYesterdayUserCountTitleKey,
	BettingDataTodayRebateAmountTitle:          BettingDataTodayRebateAmountTitleKey,
	BettingDataYesterdayRebateAmountTitle:      BettingDataYesterdayRebateAmountTitleKey,
	BettingDataTodayAgentRebateAmountTitle:     BettingDataTodayAgentRebateAmountTitleKey,
	BettingDataYesterdayAgentRebateAmountTitle: BettingDataYesterdayAgentRebateAmountTitleKey,

	RegisterLoginDataCategoryTitle:                          RegisterLoginDataCategoryTitleKey,
	RegisterLoginDataTodayLoginUserCountTitle:               RegisterLoginDataTodayLoginUserCountTitleKey,
	RegisterLoginDataYesterdayLoginUserCountTitle:           RegisterLoginDataYesterdayLoginUserCountTitleKey,
	RegisterLoginDataTodayMaxOnlineUserCountTitle:           RegisterLoginDataTodayMaxOnlineUserCountTitleKey,
	RegisterLoginDataYesterdayMaxOnlineUserCountTitle:       RegisterLoginDataYesterdayMaxOnlineUserCountTitleKey,
	RegisterLoginDataTodayRegisterUserCountTitle:            RegisterLoginDataTodayRegisterUserCountTitleKey,
	RegisterLoginDataYesterdayRegisterUserCountTitle:        RegisterLoginDataYesterdayRegisterUserCountTitleKey,
	RegisterLoginDataTodayBindPhoneUserCountTitle:           RegisterLoginDataTodayBindPhoneUserCountTitleKey,
	RegisterLoginDataYesterdayBindPhoneUserCountTitle:       RegisterLoginDataYesterdayBindPhoneUserCountTitleKey,
	RegisterLoginDataTodayAndroidRegisterUserCountTitle:     RegisterLoginDataTodayAndroidRegisterUserCountTitleKey,
	RegisterLoginDataYesterdayAndroidRegisterUserCountTitle: RegisterLoginDataYesterdayAndroidRegisterUserCountTitleKey,
	RegisterLoginDataTodayIosRegisterUserCountTitle:         RegisterLoginDataTodayIosRegisterUserCountTitleKey,
	RegisterLoginDataYesterdayIosRegisterUserCountTitle:     RegisterLoginDataYesterdayIosRegisterUserCountTitleKey,
}

const (
	CurrencyVND  = "VND"
	CurrencyKVND = "KVND"
)

const (
	BotTagAnnouncement    = 1
	BotTagCustomerService = 2
	BotTagPush            = 3
	BotTagOther           = 99
)

const (
	IsAdd    = 1
	IsUpdate = 2
)

const (
	CacheExpireJitter = 180 // 防雪崩随机抖动上限（秒）
)
