package task

import (
	"comm/event"
	"data/models/stru"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"natsRpc"
	"selfComm/db/sendmsg"
	"selfComm/wxComm/cache"
	"time"
)

// 消息发送
func TaskTypeSendMsgEventBackHandler(msg *natsRpc.NatsMsg) int32 {
	//解析
	rsp := &stru.ResponseResult{}
	err := json.Unmarshal(msg.MsgData, &rsp)
	if err != nil {
		logs.Error("解析错误", err)
		msg.Response(-1000, "参数错误")
		return natsRpc.ESMR_SUCCEED
	}
	msg.ResponeSucc("")
	if rsp.TaskId == "" {
		logs.Error("数据错误", rsp)
		return natsRpc.ESMR_SUCCEED
	}
	//解析req
	req := &event.TaskTypeSendMsgEventReq{}
	reqStr, _ := jsoniter.MarshalToString(rsp.Req)
	err = jsoniter.UnmarshalFromString(reqStr, &req)

	if rsp.Code != 0 && req.DeviceId != "" {
		//失败
		record := cache.GetSendMsgRecordInfo(req.SendMsgTaskId, req.ClientReqId)
		if record.Uid != "" {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"reason": rsp.Message, "$inc": bson.M{"task_err_num": 1}, "send_status": int64(2)}, record.Uid)
			record.Status = 2
			//把数据还回去
			if record.DataPackId != "" {
				target := req.Target
				cache.SaddDataPackList(req.Uid, record.DataPackId, target)
			}
		}
		cache.SetSendMsgRecord(record)
	}

	//每个账号发送成功之后接着下次执行
	if req.DeviceId != "" {
		//更新设备的执行时间和执行次数
		sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(req.SendMsgTaskInfoId)}, bson.M{"execution_time": time.Now().Unix(), "send_status": 2, "$inc": bson.M{"execution_num": 1}}, req.Uid)
	}

	return natsRpc.ESMR_SUCCEED
}
