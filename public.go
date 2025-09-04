package getui

type GeTuiResponse struct {
	Code int    `json:"code" mapstructure:"code"`
	Msg  string `json:"msg" mapstructure:"msg"`
	Data any    `json:"data,omitempty" mapstructure:"data"`
}

type Audience struct {
	Cid           []string `json:"cid,omitempty"`             // 根据cid选择推送目标用户时使用
	Alias         []string `json:"alias,omitempty"`           // 根据别名选择推送目标用户时使用
	FastCustomTag string   `json:"fast_custom_tag,omitempty"` // 为用户自定义标签，根据fast_custom_tag选择推送用户时使用，绑定标签请参考接口
	Tag           []string `json:"tag,omitempty"`             // tag 指群推接口的用户筛选条件(包含多种类型条件：phone_type 手机类型; region 省市; custom_tag 用户标签)
}

type Settings struct {
	TTL                *int64    `json:"ttl,omitempty"`                  // 消息离线时间设置，单位毫秒，-1表示不设离线，-1 ～ 3 * 24 * 3600 * 1000(3天)之间
	Strategy           *Strategy `json:"strategy,omitempty"`             // 厂商通道策略
	Speed              *int      `json:"speed,omitempty"`                // 定速推送，例如100，个推控制下发速度在100条/秒左右，0表示不限速
	ScheduleTime       *int64    `json:"schedule_time,omitempty"`        // 定时推送时间，必须是7天内的时间，格式：毫秒时间戳(实际推送时间精确到分钟)
	CustomCallback     *string   `json:"custom_callback,omitempty"`      // 自定义回执字段，传入此参数可在回执回调时附加传入的内容，用于自定义的消息标识
	FilterNotifyOff    *bool     `json:"filter_notify_off,omitempty"`    // 是否过滤通知关闭通知用户，false表示不过滤，true表示过滤
	ActiveDays         *int      `json:"active_days,omitempty"`          // 厂商智能配额策略-用户连续活跃天数，单位天，限制3 ~ 15天之间
	NeedBackup         *bool     `json:"need_backup,omitempty"`          // 厂商智能配额策略-是否需要兜底（离线消息到期后一定时间内通过厂商通道下发），false表示不需要，true表示需要
	ActivateFilterDay  *int      `json:"activate_filter_day,omitempty"`  // 活跃行为的自定义天数，近${activate_filter_day}天活跃/非活跃用户数量限制: 1~90
	ActivateFilterType *int      `json:"activate_filter_type,omitempty"` // 活跃行为的类型，1表示活跃，-1表示非活跃
}

type Strategy struct {
	Default *int `json:"default,omitempty"` // 默认所有通道的策略选择1-4
	IOS     *int `json:"ios,omitempty"`     // ios 通道策略1-4
	HW      *int `json:"hw,omitempty"`      // 华为 通道策略1-4
	HO      *int `json:"ho,omitempty"`      // 荣耀 通道策略1-4
	XM      *int `json:"xm,omitempty"`      // 小米 通道策略1-4和6
	VV      *int `json:"vv,omitempty"`      // vivo 通道策略1-4和6
	OP      *int `json:"op,omitempty"`      // oppo 通道策略1-4和6
	OPG     *int `json:"opg,omitempty"`     // oppo海外 通道策略1-4
	MZ      *int `json:"mz,omitempty"`      // 魅族 通道策略1-4和6
	HOSHW   *int `json:"hoshw,omitempty"`   // 鸿蒙华为 通道策略1-4
	ST      *int `json:"st,omitempty"`      // 锤子/坚果 通道策略1-4
	WX      *int `json:"wx,omitempty"`      // 微信 通道策略1-4
}

type PushMessage struct {
	Duration     *string       `json:"duration,omitempty"`     // 手机端通知展示时间段，毫秒时间戳段
	Notification *Notification `json:"notification,omitempty"` // 通知消息内容，安卓/鸿蒙支持，iOS不展示，与transmission、revoke三选一
	Transmission *string       `json:"transmission,omitempty"` // 纯透传消息内容，安卓/鸿蒙/iOS支持，与notification、revoke三选一，长度 ≤ 3072
	Revoke       *Revoke       `json:"revoke,omitempty"`       // 撤回消息，仅撤回个推通道，与notification、transmission三选一
}

type Notification struct {
	Title        string  `json:"title"`                   // 必填，通知消息标题，长度 ≤ 50
	Body         string  `json:"body"`                    // 必填，通知消息内容，长度 ≤ 256
	BigText      *string `json:"big_text,omitempty"`      // 可选，长文本消息内容，big_text和big_image二选一
	BigImage     *string `json:"big_image,omitempty"`     // 可选，大图URL，big_text和big_image二选一
	Logo         *string `json:"logo,omitempty"`          // 可选，图标名称，长度 ≤ 64
	LogoURL      *string `json:"logo_url,omitempty"`      // 可选，图标URL，长度 ≤ 256
	ChannelID    *string `json:"channel_id,omitempty"`    // 可选，通知渠道id，长度 ≤ 64，默认"Default"
	ChannelName  *string `json:"channel_name,omitempty"`  // 可选，通知渠道名称，默认"Default"
	ChannelLevel *int    `json:"channel_level,omitempty"` // 可选，通知渠道重要性，默认3
	SlotType     *int    `json:"slot_type,omitempty"`     // 可选，鸿蒙通知渠道类型，默认3

	ClickType string  `json:"click_type"`        // 必填，通知点击动作
	Intent    *string `json:"intent,omitempty"`  // click_type=intent时必填
	Want      *string `json:"want,omitempty"`    // click_type=intent时必填
	URL       *string `json:"url,omitempty"`     // click_type=url时必填
	Payload   *string `json:"payload,omitempty"` // click_type=payload/payload_custom时必填

	NotifyID    *int    `json:"notify_id,omitempty"`     // 可选，覆盖任务使用
	RingName    *string `json:"ring_name,omitempty"`     // 可选，自定义铃声
	BadgeAddNum *int    `json:"badge_add_num,omitempty"` // 可选，角标数
	ThreadID    *string `json:"thread_id,omitempty"`     // 可选，消息折叠分组
	Category    *string `json:"category,omitempty"`      // 可选，华为消息分类
}

type Revoke struct {
	OldTaskID string `json:"old_task_id"`     // 必填，需要撤回的 taskId
	Force     *bool  `json:"force,omitempty"` // 可选，未找到 taskId 时是否撤回该 appId 下所有通知
}

type PushChannel struct {
	IOS     *IOS     `json:"ios,omitempty"`     // 可选，iOS 通道推送消息内容
	Android *Android `json:"android,omitempty"` // 可选，Android 通道推送消息内容
	MP      *MP      `json:"mp,omitempty"`      // 可选，小程序通道透传消息
	Harmony *Harmony `json:"harmony,omitempty"` // 可选，Harmony 通道离线推送消息内容
}

type IOS struct {
	Type           *string          `json:"type,omitempty"`             // 可选，类型: voip/notify/liveactivity/controls，默认 notify
	LaID           *string          `json:"laId,omitempty"`             // 可选，liveactivity 更新或结束时指定灵动岛 ID
	ControlsID     *string          `json:"controls-id,omitempty"`      // 可选，type=controls 时必填，组件 ID
	APS            *APS             `json:"aps,omitempty"`              // 可选，通知消息内容，JSON 对象
	AutoBadge      *string          `json:"auto_badge,omitempty"`       // 可选，用于计算图标上的数字，如 "+1"、"-1"
	Payload        *string          `json:"payload,omitempty"`          // 可选，非组件推送时必填
	Multimedia     []MultimediaItem `json:"multimedia,omitempty"`       // 可选，多媒体设置，JSON 数组
	ApnsCollapseID *string          `json:"apns-collapse-id,omitempty"` // 可选，相同 id 可覆盖之前的消息
}

type APS struct {
	Alert            *Alert  `json:"alert,omitempty"`             // 通知消息内容，JSON 对象
	ContentAvailable *int    `json:"content-available,omitempty"` // 0普通通知，1静默推送
	Sound            *string `json:"sound,omitempty"`             // 自定义铃声，如 ring.mp3，系统铃声 default，无声 com.gexin.ios.silence
	Category         *string `json:"category,omitempty"`          // 通知栏触发特定 action 和 button
	ThreadID         *string `json:"thread-id,omitempty"`         // iOS 远程通知分组，仅支持 iOS 12+

	// LiveActivity（灵动岛）相关
	Timestamp      *int64  `json:"timestamp,omitempty"`       // type=liveactivity 必填，秒级时间戳
	Event          *string `json:"event,omitempty"`           // type=liveactivity 必填，start/update/end
	AttributesType *string `json:"attributes-type,omitempty"` // type=liveactivity & event=start 时必填
	Attributes     *any    `json:"attributes,omitempty"`      // type=liveactivity & event=start 时必填，自定义 kv JSON
	DismissalDate  *int64  `json:"dismissal-date,omitempty"`  // event=end 时可选，锁屏实时活动提前消失时间
	ContentState   *any    `json:"content-state,omitempty"`   // type=liveactivity 必填，透传参数

	// 组件推送相关
	ContentChanged *bool `json:"content-changed,omitempty"` // type=controls 必填，一般为 true
}

type Alert struct {
	Title           *string  `json:"title,omitempty"`             // 通知消息标题
	Body            *string  `json:"body,omitempty"`              // 通知消息内容
	ActionLocKey    *string  `json:"action-loc-key,omitempty"`    // 多语言支持，执行按钮 Localizable key
	LocKey          *string  `json:"loc-key,omitempty"`           // 多语言支持，Localizable key
	LocArgs         []string `json:"loc-args,omitempty"`          // loc-key 占位符参数
	LaunchImage     *string  `json:"launch-image,omitempty"`      // 启动界面图片名
	TitleLocKey     *string  `json:"title-loc-key,omitempty"`     // 多语言支持标题 key，仅 iOS 8.2+
	TitleLocArgs    []string `json:"title-loc-args,omitempty"`    // 标题占位符参数，仅 iOS 8.2+
	Subtitle        *string  `json:"subtitle,omitempty"`          // 通知子标题，仅 iOS 8.2+
	SubtitleLocKey  *string  `json:"subtitle-loc-key,omitempty"`  // 子标题 key，仅 iOS 8.2+
	SubtitleLocArgs []string `json:"subtitle-loc-args,omitempty"` // 子标题占位符参数，仅 iOS 8.2+
}

type MultimediaItem struct {
	URL      string `json:"url"`                 // 必填，多媒体资源地址
	Type     int    `json:"type"`                // 必填，资源类型（1.图片，2.音频，3.视频）
	OnlyWifi *bool  `json:"only_wifi,omitempty"` // 可选，是否只在 WiFi 下加载，未设置或 false 默认在任何网络加载
}

type Android struct {
	Ups *Ups `json:"ups,omitempty"` // android厂商通道推送消息内容
}

type Ups struct {
	Notification *UpsNotification `json:"notification,omitempty"` // 可选，通知消息内容，与 transmission/revoke 三选一
	Transmission *string          `json:"transmission,omitempty"` // 可选，透传消息内容，与 notification/revoke 三选一，长度 ≤ 3072
	Revoke       *UpsRevoke       `json:"revoke,omitempty"`       // 可选，撤回消息，仅支持小米、VIVO，与 notification/transmission 三选一
	Options      map[string]any   `json:"options,omitempty"`      // 可选，第三方厂商扩展内容
}

type UpsNotification struct {
	Title     string  `json:"title"`               // 必填，通知栏标题
	Body      string  `json:"body"`                // 必填，通知栏内容
	ClickType string  `json:"click_type"`          // 必填，点击通知后续动作：intent/url/startapp
	Intent    *string `json:"intent,omitempty"`    // 可选，click_type=intent 时必填，打开应用内特定页面
	URL       *string `json:"url,omitempty"`       // 可选，click_type=url 时必填，唤起浏览器打开链接
	NotifyID  *int    `json:"notify_id,omitempty"` // 可选，消息覆盖使用，范围 0-2147483647
}

type UpsRevoke struct {
	OldTaskID string `json:"old_task_id"` // 必填，需要撤回的 taskId
}

type Harmony struct {
	Notification *HarmonyNotification     `json:"notification,omitempty"` // 可选，通知消息内容，与 transmission/custom/revoke 四选一
	Transmission *string                  `json:"transmission,omitempty"` // 可选，透传消息内容，与 notification/custom/revoke 四选一，长度 ≤ 3072
	Custom       map[string]HarmonyCustom `json:"custom,omitempty"`       // 可选，自定义消息内容，与 notification/transmission/revoke 四选一
	Revoke       *HarmonyRevoke           `json:"revoke,omitempty"`       // 可选，撤回消息，仅支持华为，与 notification/transmission/custom 四选一
	Options      map[string]any           `json:"options,omitempty"`      // 可选，第三方厂商扩展内容
	NotifyID     *int                     `json:"notify_id,omitempty"`    // 可选，发送通知消息时需设置，用于消息覆盖或撤回
}

type HarmonyNotification struct {
	Title     string `json:"title"`      // 必填，通知栏标题
	Body      string `json:"body"`       // 必填，通知栏内容
	Category  string `json:"category"`   // 必填，鸿蒙华为通知消息类别
	ClickType string `json:"click_type"` // 必填，点击通知后续动作：want/startapp/payload

	// click_type = "want" 时必填
	Want *string `json:"want,omitempty"` // 针对鸿蒙系统设置点击通知打开应用特定页面，JSON 字符串格式，长度 ≤ 4096

	// click_type = "payload" 时必填
	Payload *string `json:"payload,omitempty"` // 通知扩展消息，长度 ≤ 3072

	NotifyID *int `json:"notify_id,omitempty"` // 可选，消息覆盖使用或撤回使用，范围 0-2147483647
}

type HarmonyCustom struct {
	Type    string `json:"type"`    // 必填，消息类型：subscribe/form_update/live_view/voip_call
	Payload string `json:"payload"` // 必填，消息类型对应的请求体 JSON 字符串
}

type HarmonyRevoke struct {
	OldTaskID string `json:"old_task_id"` // 必填，需要撤回的 taskId
}

type MP struct {
	WX *WX `json:"wx,omitempty"` // 微信小程序通道推送消息内容
}

type WX struct {
	TemplateID       string         `json:"template_id"`                 // 必填，下发的订阅模板ID
	Page             *string        `json:"page,omitempty"`              // 可选，点击模板卡片后的跳转页面
	MiniProgramState *string        `json:"miniprogram_state,omitempty"` // 可选，跳转小程序类型：developer/trial/formal，默认 formal
	Lang             *string        `json:"lang,omitempty"`              // 可选，语言类型：zh_CN/en_US/zh_HK/zh_TW，默认 zh_CN
	Data             map[string]any `json:"data"`                        // 必填，模板内容，JSON 对象
}
