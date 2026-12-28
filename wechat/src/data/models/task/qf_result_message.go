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
	taskId := cache.GetSetAccTargetTaskIdInfo(req.ClientReqId)
	record := cache.GetSendMsgRecordInfo(taskId, req.ClientReqId)
	if record.Uid == "" {
		return natsRpc.ESMR_SUCCEED
	}

	//发送失败
	if req.State == "FAILED" {
		//cache.IncTaskDeviceErrSendMsgNum(record.TaskId, record.DeviceId, record.Phone, 1)
		sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"reason": utils.IntToStr(int64(req.Status)) + "|" + req.Code + "|" + req.Message, "$inc": bson.M{"task_err_num": 1}}, record.Uid)
		record.Status = 2
		//把数据还回去
		if record.DataPackId != "" {
			cache.SaddDataPackList(record.Uid, record.DataPackId, record.Target)
		}
	}

	//发送结果已完成
	if req.State == "SUCCEEDED" && req.Status == 4 && req.DeliveryState == "sent" {
		if record.Status != 3 {
			record.MsgStatus = 1
			record.Status = 3
			if record.IsArrived != 2 {
				//添加设备发送条数
				cache.IncDeviceSendMsgNum(record.DeviceId, record.Phone, 1)
				cache.IncTaskSendMsgNum(record.TaskId, 1)
				cache.IncSendMsgTaskCount(cache.SuccessNum, record.TaskId, 1)
				count := cache.IncSendMsgTaskInfoCount(cache.SuccessNum, record.TaskId, record.DeviceId+"|"+record.Phone, 1)
				if record.SendNum <= count {
					sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(5), "sucess_num": count}, record.Uid)
				}
			}
		}
	}

	//发送结果已送达
	if req.State == "SUCCEEDED" && req.Status == 5 && req.DeliveryState == "delivered" {
		if record.IsArrived != 2 {
			record.MsgStatus = 1
			record.IsArrived = 2
			cache.IncSendMsgTaskCount(cache.ArrivedNum, record.TaskId, 1)
			cache.IncSendMsgTaskInfoCount(cache.ArrivedNum, record.TaskId, record.DeviceId+"|"+record.Phone, 1)
			if record.Status != 3 {
				//添加设备发送条数
				cache.IncDeviceSendMsgNum(record.DeviceId, record.Phone, 1)
				cache.IncTaskSendMsgNum(record.TaskId, 1)

				record.Status = 3
				cache.IncSendMsgTaskCount(cache.SuccessNum, record.TaskId, 1)
				count := cache.IncSendMsgTaskInfoCount(cache.SuccessNum, record.TaskId, record.DeviceId+"|"+record.Phone, 1)
				if record.SendNum <= count {
					sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(5), "sucess_num": count}, record.Uid)
				}
			}
		}
	}

	if req.State == "SUCCEEDED" && req.DeliveryState == "succeeded" {
		record.Status = 4
		if record.DataPackId != "" {
			cache.SaddDataPackList(record.Uid, record.DataPackId, record.Target)
		}
	}
	cache.SetSendMsgRecord(record)

	config := cache.GetSendMsgTaskConfig(record.Uid, record.TaskId)
	if cache.GetTaskSendMsgNum(record.TaskId) >= config.SendSumNum {
		config.Status = 2
		cache.SetSendMsgTaskConfig(record.Uid, record.TaskId, config)
		cache.DelTaskDeviceErrSendMsgNum(record.TaskId)
		sendmsg.UpSendMsgInfo(bson.M{"task_id": record.TaskId, "status": int64(2)}, bson.M{"status": int64(5), "reason": ""}, record.Uid)
		sendmsg.UpSendMsgTask(bson.M{"_id": bson.ObjectIdHex(record.TaskId), "status": int64(2)}, bson.M{"status": int64(5), "reason": ""}, record.Uid)
		return natsRpc.ESMR_SUCCEED
	}

	return natsRpc.ESMR_SUCCEED
}
