package test

import (
	"comm/comm"
	"comm/goError"
	"fmt"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	info "script/webstru"
	"selfComm/db/sendmsg"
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
	err := sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex("6b2fdd0f4da16112a5cba9e1")}, bson.M{"execution_time": time.Now().Unix(), "$inc": bson.M{"execution_num": 1}}, "6920bdd775493f174792f0c7")
	fmt.Println(err)
	msgInfo := sendmsg.GetByIdSendMsgInfo("6b2fdd0f4da16112a5cba9e1", "6920bdd775493f174792f0c7")
	fmt.Println(jsoniter.MarshalToString(msgInfo))
	logs.Info("执行完成")
	return nil
}
