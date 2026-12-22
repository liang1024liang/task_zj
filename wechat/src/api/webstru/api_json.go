package info

type NullRsp struct {
}

type ApiReq struct {
	AppID        string       `json:"appId"`
	Count        int          `json:"count"`
	DeliveryID   string       `json:"deliveryId"`
	Event        string       `json:"event"`
	Items        []ActionItem `json:"items"`
	TimestampMs  int64        `json:"timestampMs"`
	PrevCursorMs int64        `json:"prevCursorMs"`
	CursorMs     int64        `json:"cursorMs"`
}

type ActionItem struct {
	//消息回调的数据
	RequestID     string     `json:"requestId"`
	ClientReqID   string     `json:"clientReqId"`
	DeviceID      string     `json:"deviceId"`
	ModuleID      string     `json:"moduleId"`
	Action        string     `json:"action"`
	State         string     `json:"state"`
	OK            bool       `json:"ok"`
	Code          string     `json:"code"`
	Status        int        `json:"status"`
	DeliveryState string     `json:"deliveryState"`
	Message       string     `json:"message"`
	Data          ActionData `json:"data"`
	CreatedAtMs   int64      `json:"createdAtMs"`
	FinishedAtMs  int64      `json:"finishedAtMs"`
	//设备回调的数据
	OnlineState           string   `json:"onlineState"`           //设备状态 `online`（Agent 终端长连接在线）、`offline`（Agent 终端已掉线）、`disabled`（已被后台禁用）。
	Available             bool     `json:"available"`             //是否可用
	CountryCode           string   `json:"countryCode"`           //国家代码
	CountryName           string   `json:"countryName"`           //国家
	DeviceModel           string   `json:"deviceModel"`           //设备型号
	ScreenState           string   `json:"screenState"`           //屏幕状态 `screen_off`（息屏） / `screen_on`（亮屏）
	LoadState             string   `json:"loadState"`             //执行状态 `idle`（空闲可下发）、`busy`（正在执行其他指令）、`cooldown`（毫秒级冷却保护期）、`offline`（不可下发）。
	AppVersionName        string   `json:"appVersionName"`        //设备版本
	ModuleVersion         string   `json:"moduleVersion"`         //模块版本
	ModuleState           string   `json:"moduleState"`           //模块状态 `ready`（宿主模块会话已连接且能力就绪，可接收指令）、`offline`（宿主模块进程未运行或未就绪）
	SupportedActions      []string `json:"supportedActions"`      //支持的操作
	DisconnectedAtMs      int64    `json:"disconnectedAtMs"`      //最近一次掉线时间
	SupportBanAppealState string   `json:"supportBanAppealState"` //WhatsApp 账号实时封号/申诉状态 UNBANNED 正常 IN_REVIEW 申诉审核中 PERMANENT_BAN 永久封禁等 "" 未登录、宿主配置键不存在、模块离线或 `< 1.0.41` 旧版模块未上报
	Phone                 string   `json:"phone"`                 //WhatsApp 账号
}

type ActionData struct {
	Action           string `json:"action"`
	RequestID        string `json:"request_id"`
	Code             string `json:"code"`
	Message          string `json:"message"`
	ModuleID         string `json:"module_id"`
	ModulePackage    string `json:"module_package"`
	ModuleVersion    string `json:"module_version"`
	TargetAppPackage string `json:"target_app_package"`
	BootID           string `json:"boot_id"`
	RunID            string `json:"run_id"`
	Status           int    `json:"status"`
}
