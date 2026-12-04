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

	if rsp.Code == -2 {
		//粉丝数据不足
		sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(req.SendMsgTaskInfoId)}, bson.M{"status": int64(4), "reason": "粉丝数据不足"}, req.Uid)
		return natsRpc.ESMR_SUCCEED
	}

	if rsp.Code == -6 {
		//频道消息目前只支持纯文本
		sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(req.SendMsgTaskInfoId)}, bson.M{"status": int64(4), "reason": rsp.Message}, req.Uid)
		return natsRpc.ESMR_SUCCEED
	}

	if rsp.Code == -3 || rsp.Code == -4 || rsp.Code == -5 {
		//上传通讯录失败
		target := req.Target
		cache.SaddDataPackList(req.Uid, req.DataPackId, target)
		if req.UpErrNum >= 3 {
			//联系3次错误
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(req.SendMsgTaskInfoId)}, bson.M{"status": int64(4), "reason": rsp.Message}, req.Uid)
		} else {
			req.Target = ""
			req.UpErrNum = req.UpErrNum + 1
			event.AddTask(event.TaskTypeUserSendMsg, req.Account, req)
		}
		return natsRpc.ESMR_SUCCEED
	}

	if rsp.Code != 0 && req.Account != "" {
		//失败
		record := cache.GetSendMsgRecordInfo(req.SendMsgTaskId, req.Account+"_"+req.Target)
		if record.Uid != "" {
			record.ErrNum++
			if record.ErrNum >= 3 {
				//联系3次错误
				sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(record.TaskInfoId)}, bson.M{"status": int64(4), "reason": rsp.Message}, record.Uid)
				if record.Step == 1 {
					record.Status = 2
					//把数据还回去
					if record.DataPackId != "" {
						target := req.Target
						cache.SaddDataPackList(req.Uid, req.DataPackId, target)
					}
				}
				cache.SetSendMsgRecord(record)
			} else {
				//重试
				e := &event.TaskTypeSendMsgEventReq{
					Account:       record.Account,
					Uid:           record.Uid,
					SendMsgTaskId: record.TaskId,
					Type:          record.MaterialType,
					Target:        record.Target,
					Lid:           record.Lid,
					Jid:           record.Jid,
					Content:       record.Content,
					DataPackId:    record.DataPackId,
					SendType:      record.SendType,
				}

				event.AddTask(event.TaskTypeUserSendMsg, record.Account, e)

				cache.SetSendMsgRecord(record)
			}
		}

	}
	return natsRpc.ESMR_SUCCEED
}
