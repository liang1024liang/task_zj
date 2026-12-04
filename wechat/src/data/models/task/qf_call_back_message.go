package task

import (
	"comm/event"
	"data/models/stru"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	"natsRpc"
	"sync"
)

var lock = sync.Mutex{}

func AccountMessageCallBackEventHandler(msg *natsRpc.NatsMsg) int32 {
	//错误
	req := &event.ReceiveMessagesReq{}
	err := json.Unmarshal(msg.MsgData, &req)
	if err != nil {
		logs.Info("解析错误", err)
		msg.Response(-1000, "参数错误")
		return natsRpc.ESMR_SUCCEED
	}
	defer msg.ResponeSucc(&stru.AccountSendMsgResultRsp{})

	return natsRpc.ESMR_SUCCEED
}
