package info

type GetDeviceGroupListReq struct {
	Name  string `json:"name"`
	Page  int64  `json:"page"`
	Limit int64  `json:"limit"`
}

type GetDeviceGroupListRsp struct {
	Total int64                     `json:"total"`
	List  []*GetDeviceGroupListInfo `json:"list"`
}
type GetDeviceGroupListInfo struct {
	Id    string `json:"id"`
	Name  string `json:"name"`  //名称
	Count int64  `json:"count"` //数量
}

type DoDeviceGroupReq struct {
	Ptype int64    `json:"ptype"`  // 1-新增 2-编辑 3-删除
	DelId []string `json:"del_id"` //删除id
	Id    string   `json:"id"`     //编辑id
	Name  string   `json:"name"`   //名称
}

type GetDeviceInfoListReq struct {
	GroupId               string `json:"group_id"`
	DeviceId              string `json:"deviceId"`                                           //设备id
	OnlineState           string `json:"onlineState"`                                        //设备状态`online`（Agent 终端长连接在线）、`offline`（Agent 终端已掉线）、`disabled`（已被后台禁用）。
	CountryCode           string `json:"countryCode"`                                        //国家代码
	ScreenState           string `json:"screenState"`                                        //屏幕状态`screen_off`（息屏） /`screen_on`（亮屏）
	LoadState             string `json:"loadState"`                                          //执行状态`idle`（空闲可下发）、`busy`（正在执行其他指令）、`cooldown`（毫秒级冷却保护期）、`offline`（不可下发）。
	ModuleState           string `json:"moduleState"`                                        //模块状态`ready`（宿主模块会话已连接且能力就绪，可接收指令）、`offline`（宿主模块进程未运行或未就绪）
	SupportedActions      string `json:"supportedActions"`                                   //支持的操作
	WsStatus              int64  `json:"ws_status"`                                          //ws状态：0-全部， 1-正常，2-封号
	ModuleId              string `json:"moduleId"`                                           //模块id mod_com.whatsapp(ws个人),mod_com.whatsapp.w4b(ws商业)
	State                 string `json:"state" bson:"state"`                                 //当前app前后台运行状态 foreground 前台 background 后台 "" 模块离线、未上报能力或终端仍运行 `< 1.0.41` 旧版模块
	SupportBanAppealState string `json:"supportBanAppealState" bson:"supportBanAppealState"` //WhatsApp 账号实时封号/申诉状态 UNBANNED 正常 IN_REVIEW 申诉审核中 PERMANENT_BAN 永久封禁等 "" 未登录、宿主配置键不存在、模块离线或 `< 1.0.41` 旧版模块未上报
	Page                  int64  `json:"page"`
	Limit                 int64  `json:"limit"`
}

type GetDeviceInfoListRsp struct {
	Total int64                    `json:"total"`
	List  []*GetDeviceInfoListInfo `json:"list"`
}
type GetDeviceInfoListInfo struct {
	Id                    string      `json:"id"`
	GroupId               string      `json:"group_id"`              //分组id
	DeviceId              string      `json:"deviceId"`              //设备id
	OnlineState           string      `json:"onlineState"`           //设备状态`online`（Agent 终端长连接在线）、`offline`（Agent 终端已掉线）、`disabled`（已被后台禁用）。
	Available             interface{} `json:"available"`             //是否可用
	CountryCode           string      `json:"countryCode"`           //国家代码
	CountryName           string      `json:"countryName"`           //国家
	DeviceModel           string      `json:"deviceModel"`           //设备型号
	ScreenState           string      `json:"screenState"`           //屏幕状态`screen_off`（息屏） /`screen_on`（亮屏）
	LoadState             string      `json:"loadState"`             //执行状态`idle`（空闲可下发）、`busy`（正在执行其他指令）、`cooldown`（毫秒级冷却保护期）、`offline`（不可下发）。
	AppVersionName        string      `json:"appVersionName"`        //设备版本
	ModuleVersion         string      `json:"moduleVersion"`         //模块版本
	ModuleState           string      `json:"moduleState"`           //模块状态`ready`（宿主模块会话已连接且能力就绪，可接收指令）、`offline`（宿主模块进程未运行或未就绪）
	SupportedActions      string      `json:"supportedActions"`      //支持的操作
	DisconnectedAtMs      int64       `json:"disconnectedAtMs"`      //最近一次掉线时间
	ModuleId              string      `json:"moduleId"`              //模块id mod_com.whatsapp(ws个人),mod_com.whatsapp.w4b(ws商业)
	State                 string      `json:"state"`                 //当前app前后台运行状态 foreground 前台 background 后台 "" 模块离线、未上报能力或终端仍运行 `< 1.0.41` 旧版模块
	SupportBanAppealState string      `json:"supportBanAppealState"` //WhatsApp 账号实时封号/申诉状态 UNBANNED 正常 IN_REVIEW 申诉审核中 PERMANENT_BAN 永久封禁等 "" 未登录、宿主配置键不存在、模块离线或 `< 1.0.41` 旧版模块未上报
	Phone                 string      `json:"phone"`                 //WhatsApp 账号
}

type DoUpGroupReq struct {
	Devices []string `json:"devices"` //账号列表
	GroupId string   `json:"group_id"`
}

type SortGroupReq struct {
	List []string `json:"list"`
}

type GetDevicesInfoRsp struct {
	DeviceNum   int64 `json:"device_num"`    //设备数
	OnlineNum   int64 `json:"online_num"`    //在线数
	LeastNum    int64 `json:"least_num"`     //可用数
	OfflineNum  int64 `json:"offline_num"`   //离线数
	UnbannedNum int64 `json:"unbanned_num"`  //已解封恢复
	InReviewNum int64 `json:"in_review_num"` //申请解封中
	BannedNum   int64 `json:"banned_num"`    //已封号
	NoLoginNum  int64 `json:"no_login_num"`  //未登录空号

	TodayDeviceNum  int64 `json:"today_device_num"`  //当日设备数
	TodayOnlineNum  int64 `json:"today_online_num"`  //当日在线数
	TodayLeastNum   int64 `json:"today_least_num"`   //当日可用数
	TodayOfflineNum int64 `json:"today_offline_num"` //当日离线数
}
