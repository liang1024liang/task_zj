package api

import (
	info "api/webstru"
	"comm/comm"
	"comm/event"
	"comm/goError"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/admin"
	"selfComm/db/device"
)

type ApiServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *ApiServer) getUid() string {
	return this.Sess.Uid
}

func (this *ApiServer) Api(req *info.ApiReq, rsp *info.NullRsp) *goError.ErrRsp {
	/*reqStr, _ := jsoniter.MarshalToString(req)
	logs.Info("api request:", reqStr)*/
	//设备回调
	if req.Event == "agent.state.changed.batch" {
		user := admin.GetOneAdminUser(bson.M{"account": "admin"})
		group := device.GetOneDeviceGroup(bson.M{"creator": user.Id.Hex(), "name": "未分组"})
		uid := user.Id.Hex()
		for _, item := range req.Items {
			info := device.GetOneDeviceInfo(bson.M{"deviceId": item.DeviceID})
			if info.DeviceId == "" {
				//新增
				tmp := &device.DeviceInfo{}
				tmp.Id = bson.NewObjectId()
				tmp.DeviceId = item.DeviceID
				tmp.ModuleId = item.ModuleID
				tmp.OnlineState = item.OnlineState
				tmp.Available = item.Available
				tmp.CountryCode = item.CountryCode
				tmp.CountryName = item.CountryName
				tmp.DeviceModel = item.DeviceModel
				tmp.ScreenState = item.ScreenState
				tmp.LoadState = item.LoadState
				tmp.AppVersionName = item.AppVersionName
				tmp.ModuleVersion = item.ModuleVersion
				tmp.ModuleState = item.ModuleState
				supportedActionsStr, _ := jsoniter.MarshalToString(item.SupportedActions)
				tmp.SupportedActions = supportedActionsStr
				tmp.DisconnectedAtMs = item.DisconnectedAtMs
				tmp.State = item.State
				tmp.SupportBanAppealState = item.SupportBanAppealState
				tmp.Phone = item.Phone
				tmp.WsStatus = 1
				tmp.GroupId = group.Id.Hex()
				device.AddDeviceInfo(tmp, uid)
			} else {
				update := bson.M{}
				update["deviceId"] = item.DeviceID
				update["moduleId"] = item.ModuleID
				update["onlineState"] = item.OnlineState
				update["available"] = item.Available
				update["countryCode"] = item.CountryCode
				update["countryName"] = item.CountryName
				update["deviceModel"] = item.DeviceModel
				update["screenState"] = item.ScreenState
				update["loadState"] = item.LoadState
				update["appVersionName"] = item.AppVersionName
				update["moduleVersion"] = item.ModuleVersion
				update["moduleState"] = item.ModuleState
				supportedActionsStr, _ := jsoniter.MarshalToString(item.SupportedActions)
				update["supportedActions"] = supportedActionsStr
				update["disconnectedAtMs"] = item.DisconnectedAtMs
				update["state"] = item.State
				update["supportBanAppealState"] = item.SupportBanAppealState
				update["phone"] = item.Phone
				//更新
				device.UpDeviceInfo(bson.M{"_id": info.Id}, update)
			}
		}
	}
	//消息回调
	if req.Event == "module.action.receipt.batch" {

		for _, item := range req.Items {
			req1 := &event.ReceiveMessagesReq{}
			req1.RequestId = item.RequestID
			req1.ClientReqId = item.ClientReqID
			req1.DeviceId = item.DeviceID
			req1.ModuleId = item.ModuleID
			req1.Action = item.Action
			req1.State = item.State
			req1.Ok = item.OK
			req1.Code = item.Code
			req1.Status = item.Status
			req1.DeliveryState = item.DeliveryState
			req1.Message = item.Message
			event.AddMessageTaskResult(event.TaskTypeUserMessageResult, req1.DeviceId, req1)
		}
	}
	return nil
}
