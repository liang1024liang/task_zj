package device

import (
	"comm/comm"
	"comm/mgoDeal"
	"comm/tableName"
	"time"

	"gopkg.in/mgo.v2/bson"
)

// 账号信息
type DeviceInfo struct {
	Id                    bson.ObjectId `json:"-" bson:"_id"`                                       //主键ID
	GroupId               string        `json:"group_id" bson:"group_id"`                           //分组id
	DeviceId              string        `json:"deviceId" bson:"deviceId"`                           //设备id
	ModuleId              string        `json:"moduleId" bson:"moduleId"`                           //模块id mod_com.whatsapp(ws个人),mod_com.whatsapp.w4b(ws商业)
	OnlineState           string        `json:"onlineState" bson:"onlineState"`                     //设备状态 `online`（Agent 终端长连接在线）、`offline`（Agent 终端已掉线）、`disabled`（已被后台禁用）。
	Available             bool          `json:"available" bson:"available"`                         //是否可用
	CountryCode           string        `json:"countryCode" bson:"countryCode"`                     //国家代码
	CountryName           string        `json:"countryName" bson:"countryName"`                     //国家
	State                 string        `json:"state" bson:"state"`                                 //当前app前后台运行状态 foreground 前台 background 后台 "" 模块离线、未上报能力或终端仍运行 `< 1.0.41` 旧版模块
	SupportBanAppealState string        `json:"supportBanAppealState" bson:"supportBanAppealState"` //WhatsApp 账号实时封号/申诉状态 UNBANNED 正常 IN_REVIEW 申诉审核中 PERMANENT_BAN 永久封禁等 "" 未登录、宿主配置键不存在、模块离线或 `< 1.0.41` 旧版模块未上报
	Phone                 string        `json:"phone" bson:"phone"`                                 //WhatsApp 账号
	DeviceModel           string        `json:"deviceModel" bson:"deviceModel"`                     //设备型号
	ScreenState           string        `json:"screenState" bson:"screenState"`                     //屏幕状态 `screen_off`（息屏） / `screen_on`（亮屏）
	LoadState             string        `json:"loadState" bson:"loadState"`                         //执行状态 `idle`（空闲可下发）、`busy`（正在执行其他指令）、`cooldown`（毫秒级冷却保护期）、`offline`（不可下发）。
	AppVersionName        string        `json:"appVersionName" bson:"appVersionName"`               //设备版本
	ModuleVersion         string        `json:"moduleVersion" bson:"moduleVersion"`                 //模块版本
	ModuleState           string        `json:"moduleState" bson:"moduleState"`                     //模块状态 `ready`（宿主模块会话已连接且能力就绪，可接收指令）、`offline`（宿主模块进程未运行或未就绪）
	SupportedActions      string        `json:"supportedActions" bson:"supportedActions"`           //支持的操作
	DisconnectedAtMs      int64         `json:"disconnectedAtMs" bson:"disconnectedAtMs"`           //最近一次掉线时间
	WsStatus              int64         `json:"ws_status" bson:"ws_status"`                         //ws状态 1-正常，2-封号
	WsTime                int64         `json:"ws_time" bson:"ws_time"`                             //封号时间

	Creator string `json:"creator" bson:"creator"` //创建者
	Itime   int64  `json:"itime" bson:"itime"`     //创建时间
	Ptime   int64  `json:"ptime" bson:"ptime"`     //更新时间
}

func AddDeviceInfo(tmp *DeviceInfo, uid string) error {
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	now := time.Now().Unix()
	tmp.Creator = uid
	tmp.Itime = now
	tmp.Ptime = now
	err := mgoDeal.InsertMgoData(db, tb, tmp)
	if err != nil {
		return err
	}
	return nil
}

// 更新
func UpDeviceInfo(where bson.M, up bson.M) error {
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	up["ptime"] = time.Now().Unix()
	err := mgoDeal.Update(db, tb, up, where)
	if err != nil {
		return err
	}
	return nil
}

// 删除
func DelDeviceInfo(where bson.M) error {
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	err := mgoDeal.MgoDelete(db, tb, where)
	if err != nil {
		return err
	}
	return nil
}

// 获取列表
func GetListDeviceInfo(where bson.M, num int64) []*DeviceInfo {
	list := []*DeviceInfo{}
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, "-itime", -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

// 获取数量
func GetCountDeviceInfo(where bson.M) int64 {
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	count, _ := mgoDeal.QueryMongoCount(db, tb, where)
	return count
}

// 获取一个
func GetOneDeviceInfo(where bson.M) *DeviceInfo {
	tmp := &DeviceInfo{}
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	mgoDeal.QueryMongoOneData(db, tb, where, "", &tmp)
	return tmp
}

// 根据id获取
func GetByIdDeviceInfo(id string) *DeviceInfo {
	tmp := &DeviceInfo{}
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	mgoDeal.QueryMongoOneData(db, tb, bson.M{"_id": bson.ObjectIdHex(id)}, "", &tmp)
	return tmp
}

// 更新
func UpNumDeviceInfo(where bson.M, up bson.M) int {
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	up["ptime"] = time.Now().Unix()
	return mgoDeal.UpdateNum(db, tb, up, where)
}
