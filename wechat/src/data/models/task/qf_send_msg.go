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
			record.ErrNum++
			if record.ErrNum >= 3 {
				//联系3次错误
				sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(4), "reason": rsp.Message}, record.Uid)
				record.Status = 2
				//把数据还回去
				if record.DataPackId != "" {
					target := req.Target
					cache.SaddDataPackList(req.Uid, record.DataPackId, target)
				}
			} else {
				//重试
				config := cache.GetSendMsgTaskConfig(record.Uid, record.TaskId)
				materialListStr, _ := jsoniter.MarshalToString(config.MaterialList)
				e := &event.TaskTypeSendMsgEventReq{
					DeviceId:          record.DeviceId,
					Uid:               record.Uid,
					SendMsgTaskId:     record.TaskId,
					Target:            record.Target,
					SendMsgTaskInfoId: record.TaskInfoId,
					MaterialListStr:   materialListStr,
					SendNum:           record.SendNum,
					DataPackId:        record.DataPackId,
				}
				event.AddTask(event.TaskTypeUserSendMsg, record.DeviceId, e)
			}
			cache.SetSendMsgRecord(record)
		}
	}
	return natsRpc.ESMR_SUCCEED
}
