package device

import (
	"comm/comm"
	"comm/goError"
	"comm/mgoDeal"
	"comm/tableName"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/device"
	"time"
	"utils"
	info "webface/webstru"
)

// 设备
type DeviceServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *DeviceServer) getUid() string {
	return this.Sess.Uid
}

// 设备分组-列表
func (this *DeviceServer) GetDeviceGroupList(req *info.GetDeviceGroupListReq, rsp *info.GetDeviceGroupListRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	req.Limit = 500
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceGroupListInfo()
	where := bson.M{}
	where["creator"] = uid
	if req.Name != "" {
		where["name"] = req.Name
	}
	rsp.List = []*info.GetDeviceGroupListInfo{}
	rsp.Total, _ = mgoDeal.QueryMongoCount(db, tb, where)
	if rsp.Total == 0 {
		return nil
	}
	start := (req.Page - 1) * req.Limit
	all, err := mgoDeal.RealQueryMongoAll(db, tb, where, "sort", start, req.Limit)
	if err != nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	for _, data := range all {
		tmp := &info.GetDeviceGroupListInfo{}
		if p, ok := data["_id"]; ok {
			tmp.Id = utils.GetString(p)
			count := device.GetCountDeviceInfo(bson.M{"group_id": tmp.Id})
			tmp.Count = count
		}
		if p, ok := data["name"]; ok {
			tmp.Name = utils.GetString(p)
		}
		rsp.List = append(rsp.List, tmp)
	}
	return nil
}

// 设备分组-操作
func (this *DeviceServer) DoDeviceGroup(req *info.DoDeviceGroupReq, rsp *info.NullRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	if req.Ptype == 1 {
		//新增
		tmp := &device.DeviceGroup{}
		tmp.Id = bson.NewObjectId()
		tmp.Name = req.Name
		tmp.Sort = 0 - time.Now().Unix()
		device.AddDeviceGroup(tmp, uid)
	}
	if req.Ptype == 2 {
		//编辑
		where := bson.M{}
		where["_id"] = bson.ObjectIdHex(req.Id)
		update := bson.M{}
		update["name"] = req.Name
		device.UpDeviceGroup(where, update)
	}
	if req.Ptype == 3 {
		//删除
		for _, delId := range req.DelId {
			count := device.GetCountDeviceInfo(bson.M{"group_id": delId})
			if count > 0 {
				return goError.DelDeviceGroupErr
			}
			where := bson.M{}
			where["_id"] = bson.ObjectIdHex(delId)
			device.DelDeviceGroup(where)
		}
	}
	return nil
}

// 设备-列表
func (this *DeviceServer) GetDeviceInfoList(req *info.GetDeviceInfoListReq, rsp *info.GetDeviceInfoListRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	db := comm.GetMgoDBName()
	tb := tableName.GetTableDeviceInfoListInfo()
	where := bson.M{}
	where["creator"] = uid
	if req.GroupId != "" {
		where["group_id"] = req.GroupId
	}
	if req.DeviceId != "" {
		where["deviceId"] = req.DeviceId
	}
	if req.OnlineState != "" {
		where["onlineState"] = req.OnlineState
	}
	if req.CountryCode != "" {
		where["countryCode"] = req.CountryCode
	}
	if req.ScreenState != "" {
		where["screenState"] = req.ScreenState
	}
	if req.LoadState != "" {
		where["loadState"] = req.LoadState
	}
	if req.ModuleState != "" {
		where["moduleState"] = req.ModuleState
	}
	if req.SupportedActions != "" {
		where["state"] = "background"
		where["phone"] = bson.M{"$ne": ""}
		where["supportBanAppealState"] = bson.M{"$in": []string{"UNBANNED", ""}}
	}
	if req.WsStatus > 0 {
		where["ws_status"] = req.WsStatus
	}
	if req.ModuleId != "" {
		where["moduleId"] = req.ModuleId
	}
	if req.State != "" {
		where["state"] = req.State
	}
	if req.SupportBanAppealState != "" {
		where["supportBanAppealState"] = req.SupportBanAppealState
	}

	sort := ""
	rsp.List = []*info.GetDeviceInfoListInfo{}
	rsp.Total, _ = mgoDeal.QueryMongoCount(db, tb, where)
	if rsp.Total == 0 {
		return nil
	}

	start := (req.Page - 1) * req.Limit
	all, err := mgoDeal.RealQueryMongoAll(db, tb, where, sort, start, req.Limit)
	if err != nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	for _, data := range all {
		tmp := &info.GetDeviceInfoListInfo{}
		if p, ok := data["_id"]; ok {
			tmp.Id = utils.GetString(p)
		}
		if p, ok := data["group_id"]; ok {
			tmp.GroupId = utils.GetString(p)
		}
		if p, ok := data["deviceId"]; ok {
			tmp.DeviceId = utils.GetString(p)
		}
		if p, ok := data["moduleId"]; ok {
			tmp.ModuleId = utils.GetString(p)
		}
		if p, ok := data["onlineState"]; ok {
			tmp.OnlineState = utils.GetString(p)
		}
		if p, ok := data["available"]; ok {
			tmp.Available = p
		}
		if p, ok := data["countryCode"]; ok {
			tmp.CountryCode = utils.GetString(p)
		}
		if p, ok := data["countryName"]; ok {
			tmp.CountryName = utils.GetString(p)
		}
		if p, ok := data["deviceModel"]; ok {
			tmp.DeviceModel = utils.GetString(p)
		}
		if p, ok := data["screenState"]; ok {
			tmp.ScreenState = utils.GetString(p)
		}
		if p, ok := data["loadState"]; ok {
			tmp.LoadState = utils.GetString(p)
		}
		if p, ok := data["appVersionName"]; ok {
			tmp.AppVersionName = utils.GetString(p)
		}
		if p, ok := data["moduleVersion"]; ok {
			tmp.ModuleVersion = utils.GetString(p)
		}
		if p, ok := data["moduleState"]; ok {
			tmp.ModuleState = utils.GetString(p)
		}
		if p, ok := data["supportedActions"]; ok {
			tmp.SupportedActions = utils.GetString(p)
		}
		if p, ok := data["disconnectedAtMs"]; ok {
			tmp.DisconnectedAtMs = utils.GetInt64(p)
		}
		if p, ok := data["state"]; ok {
			tmp.State = utils.GetString(p)
		}
		if p, ok := data["supportBanAppealState"]; ok {
			tmp.SupportBanAppealState = utils.GetString(p)
		}
		if p, ok := data["phone"]; ok {
			tmp.Phone = utils.GetString(p)
		}
		rsp.List = append(rsp.List, tmp)
	}
	return nil
}

// 移动至其他分组
func (this *DeviceServer) DoUpGroup(req *info.DoUpGroupReq, rsp *info.NullRsp) *goError.ErrRsp {
	device.UpDeviceInfo(bson.M{"deviceId": bson.M{"$in": req.Devices}}, bson.M{"group_id": req.GroupId})
	return nil
}

// 分组排序
func (this *DeviceServer) SortGroup(req *info.SortGroupReq, rsp *info.NullRsp) *goError.ErrRsp {
	for i, v := range req.List {
		device.UpDeviceGroup(bson.M{"_id": bson.ObjectIdHex(v)}, bson.M{"sort": i})
	}
	return nil
}

// 查看设备数量
func (this *DeviceServer) GetDevicesInfo(req *info.NullReq, rsp *info.GetDevicesInfoRsp) *goError.ErrRsp {
	uid := this.Sess.Uid

	deviceCount := device.GetCountDeviceInfo(bson.M{"creator": uid})
	rsp.DeviceNum = deviceCount
	onlineCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "onlineState": "online"})
	rsp.OnlineNum = onlineCount
	LeastCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "state": "background", "phone": bson.M{"$ne": ""}, "supportBanAppealState": bson.M{"$in": []string{"UNBANNED", ""}}})
	rsp.LeastNum = LeastCount
	offlineCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "onlineState": "offline"})
	rsp.OfflineNum = offlineCount

	unbannedCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "supportBanAppealState": "UNBANNED"})
	rsp.UnbannedNum = unbannedCount

	inReviewCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "supportBanAppealState": "IN_REVIEW"})
	rsp.InReviewNum = inReviewCount

	bannedCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "supportBanAppealState": "BANNED"})
	rsp.BannedNum = bannedCount
	noLoginCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "onlineState": "online", "supportedActions": bson.M{"$regex": "send_message", "$options": "$i"}, "phone": ""})
	rsp.NoLoginNum = noLoginCount

	begin := utils.GetTimeBegin(time.Now().Unix())

	todayDeviceCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "itime": bson.M{"$gte": begin}})
	rsp.TodayDeviceNum = todayDeviceCount
	todayOnlineCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "onlineState": "online", "itime": bson.M{"$gte": begin}})
	rsp.TodayOnlineNum = todayOnlineCount
	todayLeastCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "state": "background", "phone": bson.M{"$ne": ""}, "supportBanAppealState": bson.M{"$in": []string{"UNBANNED", ""}}, "itime": bson.M{"$gte": begin}})
	rsp.TodayLeastNum = todayLeastCount
	todayOfflineCount := device.GetCountDeviceInfo(bson.M{"creator": uid, "onlineState": "offline", "itime": bson.M{"$gte": begin}})
	rsp.TodayOfflineNum = todayOfflineCount

	return nil
}
