package task

import (
	"comm/event"
	"data/models/stru"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	"gopkg.in/mgo.v2/bson"
	"natsRpc"
	"selfComm/db/device"
	"selfComm/db/sendmsg"
	"selfComm/wxComm/cache"
	"time"
	"utils"
)

func AccountMessageResultEventHandler(msg *natsRpc.NatsMsg) int32 {
	//错误
	req := &event.ReceiveMessagesReq{}
	err := json.Unmarshal(msg.MsgData, &req)
	if err != nil {
		logs.Info("解析错误", err)
		msg.Response(-1000, "参数错误")
		return natsRpc.ESMR_SUCCEED
	}
	defer msg.ResponeSucc(&stru.SendMsgResultRsp{})
	isSend := false
	taskId := cache.GetSetAccTargetTaskIdInfo(req.ClientReqId)
	record := cache.GetSendMsgRecordInfo(taskId, req.ClientReqId)
	if record.Uid == "" {
		return natsRpc.ESMR_SUCCEED
	}

	//发送失败
	if req.State == "FAILED" {
		cache.IncSendMsgNum(-1)
		sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(4), "reason": utils.IntToStr(int64(req.Status)) + "|" + req.Code + "|" + req.Message}, record.Uid)
		record.Status = 2
		//把数据还回去
		if record.DataPackId != "" {
			cache.SaddDataPackListErr(record.Uid, record.DataPackId, record.Target)
		}

		//ws为封号
		if req.Status == 0 && req.Code == "ok" {
			device.UpDeviceInfo(bson.M{"deviceId": record.DeviceId}, bson.M{"ws_status": 2, "ws_time": time.Now().Unix()})
		}

	}

	//发送结果已完成
	if req.State == "SUCCEEDED" && req.Status == 4 && req.DeliveryState == "sent" {
		record.MsgStatus = 1
		record.Status = 3
		if record.IsArrived != 2 {
			cache.IncSendMsgNum(-1)
			cache.IncSendMsgTaskCount(cache.SuccessNum, record.TaskId, 1)
			count := cache.IncSendMsgTaskInfoCount(cache.SuccessNum, record.TaskId, record.DeviceId, 1)
			if record.SendNum <= count {
				sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(5), "sucess_num": count}, record.Uid)
			} else {
				isSend = true
			}
		}
	}

	//发送结果已送达
	if req.State == "SUCCEEDED" && req.Status == 5 && req.DeliveryState == "delivered" {
		record.MsgStatus = 1
		record.IsArrived = 2
		cache.IncSendMsgTaskCount(cache.ArrivedNum, record.TaskId, 1)
		cache.IncSendMsgTaskInfoCount(cache.ArrivedNum, record.TaskId, record.DeviceId, 1)
		if record.Status != 3 {
			cache.IncSendMsgNum(-1)
			record.Status = 3
			cache.IncSendMsgTaskCount(cache.SuccessNum, record.TaskId, 1)
			count := cache.IncSendMsgTaskInfoCount(cache.SuccessNum, record.TaskId, record.DeviceId, 1)
			if record.SendNum <= count {
				sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(5), "sucess_num": count}, record.Uid)
			} else {
				isSend = true
			}
		}
	}

	if req.State == "SUCCEEDED" && req.DeliveryState == "succeeded" {
		cache.IncSendMsgNum(-1)
		record.Status = 4
		if record.DataPackId != "" {
			cache.SaddDataPackListErr(record.Uid, record.DataPackId, record.Target)
		}
		isSend = true
	}
	cache.SetSendMsgRecord(record)

	if isSend {
		config := cache.GetSendMsgTaskConfig(record.Uid, record.TaskId)
		if config.IsClose != 1 {
			// 继续发送
			tmp := &cache.SendMsgTaskInfo{}
			tmp.Uid = record.Uid
			tmp.TaskId = record.TaskId
			tmp.DeviceId = record.DeviceId
			tmp.TaskInfoId = record.TaskInfoId
			intervalTime := config.IntervalTime
			if intervalTime <= 0 {
				intervalTime = 10
			}
			tmp.NextTime = time.Now().Unix() + intervalTime*60
			cache.SetSendMsgTaskList(tmp)
		}
	}

	return natsRpc.ESMR_SUCCEED
}
