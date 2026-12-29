package test

import (
	"comm/comm"
	"comm/goError"
	"github.com/astaxie/beego/logs"
	"gopkg.in/mgo.v2/bson"
	info "script/webstru"
	"selfComm/db/sendmsg"
	"selfComm/wxComm/cache"
	"time"
)

// 群发
type DemoServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *DemoServer) getUid() string {
	return this.Sess.Uid
}
func (this *DemoServer) Demotwo(req *info.DemoReq, rsp *info.DemoRsp) *goError.ErrRsp {
	logs.Info("进来了.....")
	sendmsg.UpSendMsgInfo(bson.M{"status": int64(5)}, bson.M{"status": int64(2), "send_status": int64(2), "reason": ""}, "6920bdd775493f174792f0c7")
	listSendMsgInfo := sendmsg.GetListSendMsgInfo(bson.M{"status": int64(5)}, -1, "6920bdd775493f174792f0c7")
	for _, msg := range listSendMsgInfo {
		tmp := &cache.SendMsgTaskInfo{}
		tmp.Uid = "6920bdd775493f174792f0c7"
		tmp.TaskId = msg.TaskId
		tmp.DeviceId = msg.DeviceId
		tmp.Phone = msg.Phone
		tmp.TaskInfoId = msg.Id.Hex()
		tmp.NextTime = time.Now().Unix()
		cache.SetSendMsgTaskList(tmp)
	}

	logs.Info("执行完成")
	return nil
}
