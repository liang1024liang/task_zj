package test

import (
	"comm/comm"
	"comm/goError"
	"comm/redisDeal"
	"comm/redisKeys"
	"github.com/astaxie/beego/logs"
	"gopkg.in/mgo.v2/bson"
	info "script/webstru"
	"selfComm/db/admin"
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
	where := bson.M{}
	userList := admin.GetListAdminUser(where, -1)
	for _, userInfo := range userList {
		uid := userInfo.Id.Hex()
		redisDeal.RedisSendDel(redisKeys.GetSendMsgTaskConfig(uid))
	}
	logs.Info("执行完成")
	return nil
}
