package getui

// const (
// 	NOTICE_LEVEL_LOW    = 2
// 	NOTICE_LEVEL_MIDDLE = 3
// 	NOTICE_LEVEL_HIGH   = 4
// )

const (
	Strategy_OnlineGtOfflineVendor = 1 // 用户在线时推个推，离线推厂商
	Strategy_VendorOnly            = 2 // 只通过厂商通道
	Strategy_GtOnly                = 3 // 只通过个推通道
	Strategy_VendorFirst           = 4 // 优先厂商，失败后走个推
)

const (
	ClickType_None           = "none"           // 纯通知，无后续动作
	ClickType_Url            = "url"            // 打开网页地址
	ClickType_Want           = "want"           // 打开应用内特定页面
	ClickType_Intent         = "intent"         // 打开应用内特定页面
	ClickType_StartApp       = "startapp"       // 打开应用首页
	ClickType_Payload        = "payload"        // 通知扩展消息
	ClickType_Payload_Custom = "payload_custom" // 自定义消息内容不启动应用
)

const (
	ApsEvent_Start  = "start"  // 创建灵动岛
	ApsEvent_Update = "update" // 更新灵动岛
	ApsEvent_End    = "end"    // 关闭灵动岛
)

const (
	HarmonyCustom_Subscribe  = "subscribe"   // 授权订阅消息（仅支持 toSingle 推送 API）
	HarmonyCustom_FormUpdate = "form_update" // 卡片刷新消息（仅支持 toSingle 推送 API）
	HarmonyCustom_LiveView   = "live_view"   // 实况窗消息
	HarmonyCustom_VoIPCall   = "voip_call"   // VoIP 呼叫消息
)

const (
	WXMiniProgram_Developer = "developer" // 开发版
	WXMiniProgram_Trial     = "trial"     // 体验版
	WXMiniProgram_Formal    = "formal"    // 正式版
)

const (
	WXLang_ZH_CN = "zh_CN" // 简体中文
	WXLang_EN_US = "en_US" // 英文
	WXLang_ZH_HK = "zh_HK" // 繁体中文（香港）
	WXLang_ZH_TW = "zh_TW" // 繁体中文（台湾）
)
