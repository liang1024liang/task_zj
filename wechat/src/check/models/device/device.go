package device

import (
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/admin"
	"selfComm/db/device"
	"selfComm/wxComm/utils"
	"time"
)

func TaskRun() {
	go func() {
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(1 * time.Hour)
		for {
			select {
			case t := <-ticker.C:
				val := GetStaticData("getDeviceList")
				if val != "" {
					//正在执行
					continue
				}
				go getDeviceList(t, "getDeviceList")
			}
		}
	}()

	go func() {
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(1 * time.Hour)
		for {
			select {
			case t := <-ticker.C:
				val := GetStaticData("resetWsStatus")
				if val != "" {
					//正在执行
					continue
				}
				go resetWsStatus(t, "resetWsStatus")
			}
		}
	}()
}

// 群发任务-默认模式
func getDeviceList(t time.Time, lock string) {
	defer DelStaticData(lock)
	SetStaticData(lock, lock)
	//获取全部真机
	GetAllDeviceList()
}

// 获取全部真机列表
func GetAllDeviceList() {
	user := admin.GetOneAdminUser(bson.M{"account": "admin"})
	group := device.GetOneDeviceGroup(bson.M{"creator": user.Id.Hex(), "name": "未分组"})
	uid := user.Id.Hex()
	//device.DelDeviceInfo(bson.M{})
	modIds := []string{"mod_com.whatsapp", "mod_com.whatsapp.w4b"}
	for i, modId := range modIds {
		var page int64 = 1
		for {
			//个人版
			rsp, err := utils.GetDeviceList(modId, page)
			if err != nil {
				logs.Info("GetAllDeviceList:", err)
				return
			}
			if rsp == nil {
				logs.Info("GetAllDeviceList rsp is nil")
				return
			}
			if len(rsp.Data.List) != 0 {
				for _, deviceInfo := range rsp.Data.List {
					info := device.GetOneDeviceInfo(bson.M{"deviceId": deviceInfo.DeviceID})
					if info.DeviceId == "" {
						//新增
						tmp := &device.DeviceInfo{}
						tmp.Id = bson.NewObjectId()
						tmp.DeviceId = deviceInfo.DeviceID
						tmp.ModuleId = modIds[i]
						tmp.OnlineState = deviceInfo.OnlineState
						tmp.Available = deviceInfo.Available
						tmp.CountryCode = deviceInfo.CountryCode
						tmp.CountryName = deviceInfo.CountryName
						tmp.DeviceModel = deviceInfo.DeviceModel
						tmp.ScreenState = deviceInfo.ScreenState
						tmp.LoadState = deviceInfo.LoadState
						tmp.AppVersionName = deviceInfo.AppVersionName
						tmp.ModuleVersion = deviceInfo.ModuleVersion
						tmp.ModuleState = deviceInfo.ModuleState
						supportedActionsStr, _ := jsoniter.MarshalToString(deviceInfo.SupportedActions)
						tmp.SupportedActions = supportedActionsStr
						tmp.DisconnectedAtMs = deviceInfo.DisconnectedAtMs
						tmp.State = deviceInfo.State
						tmp.SupportBanAppealState = deviceInfo.SupportBanAppealState
						tmp.Phone = deviceInfo.Phone
						tmp.WsStatus = 1
						tmp.GroupId = group.Id.Hex()
						device.AddDeviceInfo(tmp, uid)
					} else {
						update := bson.M{}
						update["deviceId"] = deviceInfo.DeviceID
						update["moduleId"] = modIds[i]
						update["onlineState"] = deviceInfo.OnlineState
						update["available"] = deviceInfo.Available
						update["countryCode"] = deviceInfo.CountryCode
						update["countryName"] = deviceInfo.CountryName
						update["deviceModel"] = deviceInfo.DeviceModel
						update["screenState"] = deviceInfo.ScreenState
						update["loadState"] = deviceInfo.LoadState
						update["appVersionName"] = deviceInfo.AppVersionName
						update["moduleVersion"] = deviceInfo.ModuleVersion
						update["moduleState"] = deviceInfo.ModuleState
						supportedActionsStr, _ := jsoniter.MarshalToString(deviceInfo.SupportedActions)
						update["supportedActions"] = supportedActionsStr
						update["disconnectedAtMs"] = deviceInfo.DisconnectedAtMs
						update["state"] = deviceInfo.State
						update["supportBanAppealState"] = deviceInfo.SupportBanAppealState
						update["phone"] = deviceInfo.Phone
						//更新
						device.UpDeviceInfo(bson.M{"_id": info.Id}, update)
					}
				}
			}
			// 没有数据，停止循环
			if len(rsp.Data.List) == 0 {
				break
			}
			page++
		}
	}

}

func resetWsStatus(t time.Time, lock string) {
	defer DelStaticData(lock)
	SetStaticData(lock, lock)
	deviceInfoList := device.GetListDeviceInfo(bson.M{"ws_status": 2, "ws_time": bson.M{"$lt": time.Now().Unix() - 60*60*24}}, -1)
	for _, deviceInfo := range deviceInfoList {
		device.UpDeviceInfo(bson.M{"_id": deviceInfo.Id}, bson.M{"ws_status": 2, "ws_time": 0})
	}
}
