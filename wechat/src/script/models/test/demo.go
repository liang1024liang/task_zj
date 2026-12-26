package test

import (
	"comm/comm"
	"comm/goError"
	"fmt"
	"github.com/astaxie/beego/logs"
	info "script/webstru"
	"selfComm/wxComm/cache"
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
	num := cache.GetDeviceSendMsgNum("dcbbbf038544b6c680f3fa0d727f8c0d", "558594341244")
	fmt.Println("num", num)
	logs.Info("执行完成")
	return nil
}
