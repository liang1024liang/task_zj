package device

import (
	"comm/comm"
	"comm/mgoDeal"
	"comm/tableName"
	"sync"
	"time"

	"gopkg.in/mgo.v2/bson"
)

// 账号信息
type DeviceInfo struct {
	Id               bson.ObjectId `json:"-" bson:"_id"`                             //主键ID
	GroupId          string        `json:"group_id" bson:"group_id"`                 //分组id
	DeviceId         string        `json:"deviceId" bson:"deviceId"`                 //设备id
	OnlineState      string        `json:"onlineState" bson:"onlineState"`           //设备状态 `online`（Agent 终端长连接在线）、`offline`（Agent 终端已掉线）、`disabled`（已被后台禁用）。
	CountryCode      string        `json:"countryCode" bson:"countryCode"`           //国家代码
	CountryName      string        `json:"countryName" bson:"countryName"`           //国家
	DeviceModel      string        `json:"deviceModel" bson:"deviceModel"`           //设备型号
	ScreenState      string        `json:"screenState" bson:"screenState"`           //屏幕状态 `screen_off`（息屏） / `screen_on`（亮屏）
	LoadState        string        `json:"loadState" bson:"loadState"`               //执行状态 `idle`（空闲可下发）、`busy`（正在执行其他指令）、`cooldown`（毫秒级冷却保护期）、`offline`（不可下发）。
	AppVersionName   string        `json:"appVersionName" bson:"appVersionName"`     //设备版本
	ModuleVersion    string        `json:"moduleVersion" bson:"moduleVersion"`       //模块版本
	ModuleState      string        `json:"moduleState" bson:"moduleState"`           //模块状态 `ready`（宿主模块会话已连接且能力就绪，可接收指令）、`offline`（宿主模块进程未运行或未就绪）
	SupportedActions string        `json:"supportedActions" bson:"supportedActions"` //支持的操作
	DisconnectedAtMs int64         `json:"disconnectedAtMs" bson:"disconnectedAtMs"` //最近一次掉线时间

	Creator string `json:"creator" bson:"creator"` //创建者
	Itime   int64  `json:"itime" bson:"itime"`     //创建时间
	Ptime   int64  `json:"ptime" bson:"ptime"`     //更新时间
}

// 批量新增
func AddBatchDeviceInfo(tmpList []interface{}, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	err := mgoDeal.InsertMgoData(db, tb, tmpList...)
	if err != nil {
		return err
	}
	return nil
}

func AddDeviceInfo(tmp *DeviceInfo, uid string) error {
	db := comm.GetUserMgoDBName(uid)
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
func UpDeviceInfo(where bson.M, up bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	up["ptime"] = time.Now().Unix()
	err := mgoDeal.Update(db, tb, up, where)
	if err != nil {
		return err
	}
	return nil
}

// 删除
func DelDeviceInfo(where bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	err := mgoDeal.MgoDelete(db, tb, where)
	if err != nil {
		return err
	}
	return nil
}

// 获取列表
func GetListDeviceInfo(where bson.M, num int64, uid string) []*DeviceInfo {
	list := []*DeviceInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, "-itime", -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

// 获取数量
func GetCountDeviceInfo(where bson.M, uid string) int64 {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	count, _ := mgoDeal.QueryMongoCount(db, tb, where)
	return count
}

// 获取一个
func GetOneDeviceInfo(where bson.M, uid string) *DeviceInfo {
	tmp := &DeviceInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	mgoDeal.QueryMongoOneData(db, tb, where, "", &tmp)
	return tmp
}

// 根据id获取
func GetByIdDeviceInfo(id string, uid string) *DeviceInfo {
	tmp := &DeviceInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	mgoDeal.QueryMongoOneData(db, tb, bson.M{"_id": bson.ObjectIdHex(id)}, "", &tmp)
	return tmp
}

// 更新
func UpNumDeviceInfo(where bson.M, up bson.M, uid string) int {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	up["ptime"] = time.Now().Unix()
	return mgoDeal.UpdateNum(db, tb, up, where)
}

// 获取列表
func GetListDeviceInfoSort(where bson.M, num int64, uid string, sort string) []*DeviceInfo {
	list := []*DeviceInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, sort, -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

var accLock = sync.Mutex{}

func GetOneDeviceLock(uid, workId string) *DeviceInfo {
	accLock.Lock()
	defer accLock.Unlock()
	info := &DeviceInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	find := bson.M{}
	find["work_id"] = workId
	find["status"] = int64(2)
	find["distribute_status"] = int64(1)
	err := mgoDeal.QueryMongoOneData(db, tb, find, "distribute_num", &info)
	if err != nil {
		return info
	}
	if info.Id != "" {
		//使用数加一
		where := bson.M{"_id": info.Id}
		UpDeviceInfo(where, bson.M{"distribute_num": time.Now().Unix()}, uid)
	}
	return info
}

var accPullLock = sync.Mutex{}

func GetOnePullDeviceLock(uid, groupId string, num int64) []*DeviceInfo {
	accPullLock.Lock()
	defer accPullLock.Unlock()
	list := []*DeviceInfo{}
	find := bson.M{}
	find["group_id"] = groupId
	find["status"] = int64(2)
	find["distribute_status"] = int64(1)
	list = GetListDeviceInfoSort(find, num, uid, "pull_distribute_num")
	if len(list) <= 0 {
		return list
	}
	for i, DeviceInfo := range list {
		where := bson.M{"_id": DeviceInfo.Id}
		UpDeviceInfo(where, bson.M{"pull_distribute_num": time.Now().Unix() + int64(i)}, uid)
	}
	return list
}

// 服务于script下的查询群成员接口
func GetOneDeviceLockTest(uid string) *DeviceInfo {
	accLock.Lock()
	defer accLock.Unlock()
	info := &DeviceInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceInfoListInfo()
	find := bson.M{}
	find["status"] = int64(2)
	err := mgoDeal.QueryMongoOneData(db, tb, find, "distribute_num", &info)
	if err != nil {
		return info
	}
	if info.Id != "" {
		//使用数加一
		where := bson.M{"_id": info.Id}
		UpDeviceInfo(where, bson.M{"distribute_num": time.Now().Unix()}, uid)
	}
	return info
}
