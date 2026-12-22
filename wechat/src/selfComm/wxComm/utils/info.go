package utils

type GetDeviceListRsp struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    DeviceListData `json:"data"`
	TraceID string         `json:"traceId"`
}

type DeviceListData struct {
	Total int      `json:"total"`
	Page  int      `json:"page"`
	List  []Device `json:"list"`
}

type Device struct {
	DeviceID              string   `json:"deviceId"`
	ModuleId              string   `json:"moduleId"`
	OnlineState           string   `json:"onlineState"`
	ModuleState           string   `json:"moduleState"`
	Available             bool     `json:"available"`
	CountryCode           string   `json:"countryCode"`
	CountryName           string   `json:"countryName"`
	DeviceModel           string   `json:"deviceModel"`
	ScreenState           string   `json:"screenState"`
	LoadState             string   `json:"loadState"`
	ModuleVersion         string   `json:"moduleVersion"`
	AppVersionName        string   `json:"appVersionName"`
	SupportedActions      []string `json:"supportedActions"`
	DisconnectedAtMs      int64    `json:"disconnectedAtMs"`
	State                 string   `json:"state"`                 //当前app前后台运行状态 foreground 前台 background 后台 "" 模块离线、未上报能力或终端仍运行 `< 1.0.41` 旧版模块
	SupportBanAppealState string   `json:"supportBanAppealState"` //WhatsApp 账号实时封号/申诉状态 UNBANNED 正常 IN_REVIEW 申诉审核中 PERMANENT_BAN 永久封禁等 "" 未登录、宿主配置键不存在、模块离线或 `< 1.0.41` 旧版模块未上报
	Phone                 string   `json:"phone"`                 //WhatsApp 账号
}

type SendMsgDeviceReq struct {
	DeviceID    string `json:"deviceId"`
	ModuleId    string `json:"moduleId"`
	ClientReqId string `json:"clientReqId"`
	TimeoutSec  int64  `json:"timeoutSec"`
	Args        struct {
		Phone    string `json:"phone"`
		Title    string `json:"title"`
		SubTitle string `json:"subTitle"`
		Content  string `json:"content"`
		Url      string `json:"url"`
		B64      string `json:"b64"`
	} `json:"args"`
}

type SendMsgDeviceRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
