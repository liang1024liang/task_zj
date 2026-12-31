package test

import (
	"comm/comm"
	"comm/goError"
	"comm/mgoDeal"
	"comm/tableName"
	"fmt"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	info "script/webstru"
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
	db := comm.GetUserMgoDBName("6920bdd775493f174792f0c7")
	tb := tableName.GetTableSendMsgInfoListInfo()
	session := mgoDeal.GetRealSession()
	table := session.DB(db).C(tb)
	table.DropIndexName("deviceId_1_phone_1")
	indexes, _ := table.Indexes()
	for _, index := range indexes {
		fmt.Println(jsoniter.MarshalToString(index))
	}
	logs.Info("执行完成")

	return nil
}
