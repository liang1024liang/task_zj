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
	DeviceID         string   `json:"deviceId"`
	ModuleId         string   `json:"moduleId"`
	OnlineState      string   `json:"onlineState"`
	ModuleState      string   `json:"moduleState"`
	Available        bool     `json:"available"`
	CountryCode      string   `json:"countryCode"`
	CountryName      string   `json:"countryName"`
	DeviceModel      string   `json:"deviceModel"`
	ScreenState      string   `json:"screenState"`
	LoadState        string   `json:"loadState"`
	ModuleVersion    string   `json:"moduleVersion"`
	AppVersionName   string   `json:"appVersionName"`
	SupportedActions []string `json:"supportedActions"`
	DisconnectedAtMs int64    `json:"disconnectedAtMs"`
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
