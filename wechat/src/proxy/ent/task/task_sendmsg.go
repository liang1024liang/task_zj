package task

import (
	"comm/comm"
	"comm/event"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"natsRpc"
	"proxy/ent/info"
	"selfComm/wxComm"
	"selfComm/wxComm/cache"
	"selfComm/wxComm/utils"
	"time"
)

// 发送消息-默认模式
func TaskTypeSendMsgEventHandler(msg *natsRpc.NatsMsg) int32 {
	req := &event.TaskTypeSendMsgEventReq{}
	err := json.Unmarshal(msg.MsgData, &req)
	if err != nil {
		logs.Error("解析错误", err)
		msg.Response(-1000, "参数错误")
		return natsRpc.ESMR_SUCCEED
	}

	ret := &info.ResponseResult{}

	config := cache.GetSendMsgTaskConfig(req.Uid, req.SendMsgTaskId)
	if config.IsClose == 1 {
		cache.SaddDataPackList(req.Uid, req.DataPackId, req.Target)
		cache.DelSendMsgTaskList(req.SendMsgTaskInfoId)
		return natsRpc.ESMR_SUCCEED
	}
	if config.Status == 2 {
		cache.SaddDataPackList(req.Uid, req.DataPackId, req.Target)
		cache.DelSendMsgTaskList(req.SendMsgTaskInfoId)
		return natsRpc.ESMR_SUCCEED
	}

	//获取素材
	mList := []cache.Material{}
	jsoniter.UnmarshalFromString(req.MaterialListStr, &mList)
	material := mList[0]

	if material.Type != 7 {
		ret.Code = -1
		ret.Message = "目前支持文本超链"
	}
	req.Type = material.Type
	req.Content = material.Content
	req.Remark = material.Remark

	advertise := info.Advertise{}
	jsoniter.UnmarshalFromString(req.Content, &advertise)
	if advertise.UrlType != 1 {
		ret.Code = -1
		ret.Message = "目前支持文本超链"
	}
	if ret.Code == 0 {

		clientReqId := ""
		if req.ClientReqId == "" {
			clientReqId = bson.NewObjectId().Hex()
			req.ClientReqId = clientReqId
		} else {
			clientReqId = req.ClientReqId
		}

		if req.IsFirstSend == true {
			tmp := cache.SendMsgRecord{}
			tmp.Uid = req.Uid
			tmp.TaskId = req.SendMsgTaskId
			tmp.TaskInfoId = req.SendMsgTaskInfoId
			tmp.ClientReqId = clientReqId
			tmp.DeviceId = req.DeviceId
			tmp.Phone = req.PhoneId
			tmp.Target = req.Target
			tmp.SendTime = time.Now().Unix()
			tmp.IsRead = 1
			tmp.IsReply = 1
			tmp.Status = 1
			tmp.DataPackId = req.DataPackId
			tmp.SendNum = req.SendNum
			cache.SetSendMsgRecord(&tmp)
			cache.SetAccTargetTaskId(clientReqId, tmp.TaskId)
		}
		bStr, _, _ := wxComm.GetBase64ByUrl(advertise.Img)
		//发送真机消息
		sendParam := &utils.SendMsgDeviceReq{}
		sendParam.DeviceID = req.DeviceId
		sendParam.ModuleId = req.ModuleId
		sendParam.ClientReqId = clientReqId
		sendParam.TimeoutSec = 30
		sendParam.Args.Phone = req.Target
		sendParam.Args.Url = advertise.Url
		sendParam.Args.Title = advertise.Title
		sendParam.Args.SubTitle = advertise.Title
		sendParam.Args.Content = advertise.Remark + "\n" + advertise.Url
		sendParam.Args.B64 = bStr
		sendResult, err1 := utils.SendMsgDevice(sendParam)
		if err1 != nil {
			ret.Code = -2
			ret.Message = "请求错误"
		} else {
			ret.Code = int64(sendResult.Code)
			ret.Message = sendResult.Message
		}
	}

	ret.Req = req
	ret.TaskId = req.TaskId
	msg.ResponeSucc(ret)

	err = natsRpc.NrpcCallNoReply(comm.ServerData, -1, event.TaskTypeSendMsgEventBack, ret)
	if err != nil {
		logs.Error("请求%s:%d->%s 失败", comm.ServerData, -1, event.TaskTypeSendMsgEventBack)
	}
	return natsRpc.ESMR_SUCCEED
}
