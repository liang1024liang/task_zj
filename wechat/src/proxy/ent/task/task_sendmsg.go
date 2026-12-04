package task

import (
	"comm/comm"
	"comm/event"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	"natsRpc"
	"proxy/ent/info"
	"selfComm/wxComm/cache"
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

	if cache.GetSendMsgTaskInfo(req.SendMsgTaskId).IsClose == 1 {
		cache.DelSendMsgTaskList(req.SendMsgTaskId)
		//删除任务
		cache.DelDoTask(req.TaskId)
		return natsRpc.ESMR_SUCCEED
	}

	ret := &info.ResponseResult{}

	ret.Req = req
	ret.TaskId = req.TaskId
	msg.ResponeSucc(ret)

	err = natsRpc.NrpcCallNoReply(comm.ServerData, -1, event.TaskTypeSendMsgEventBack, ret)
	if err != nil {
		logs.Error("请求%s:%d->%s 失败", comm.ServerData, -1, event.TaskTypeSendMsgEventBack)
	}
	return natsRpc.ESMR_SUCCEED
}
