package task

import (
	"comm/event"
	"data/models/stru"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	"gopkg.in/mgo.v2/bson"
	"natsRpc"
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
			cache.SaddDataPackList(record.Uid, record.DataPackId, record.Target)
		}
	}

	//发送结果已完成
	if req.State == "SUCCEEDED" && req.Status == 4 && req.DeliveryState == "sent" {
		record.MsgStatus = 1
		record.Status = 3
		if record.IsArrived != 2 {

			//添加设备发送条数
			cache.IncDeviceSendMsgNum(record.DeviceId, 1)
			cache.IncTaskSendMsgNum(record.TaskId, 1)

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
			//添加设备发送条数
			cache.IncDeviceSendMsgNum(record.DeviceId, 1)
			cache.IncTaskSendMsgNum(record.TaskId, 1)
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
			cache.SaddDataPackList(record.Uid, record.DataPackId, record.Target)
		}
		isSend = true
	}
	cache.SetSendMsgRecord(record)

	config := cache.GetSendMsgTaskConfig(record.Uid, record.TaskId)
	if cache.GetTaskSendMsgNum(record.TaskId) >= config.SendSumNum {
		config.Status = 2
		sendmsg.UpSendMsgInfo(bson.M{"task_id": record.TaskId, "status": int64(2)}, bson.M{"status": int64(5), "reason": ""}, record.Uid)
		sendmsg.UpSendMsgTask(bson.M{"_id": bson.ObjectIdHex(record.TaskId), "status": int64(2)}, bson.M{"status": int64(5), "reason": ""}, record.Uid)
		return natsRpc.ESMR_SUCCEED
	}

	if isSend {
		num := cache.GetDeviceSendMsgNum(record.DeviceId)
		if config.IsClose != 1 && config.Status == 1 && num < config.SendNum {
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
