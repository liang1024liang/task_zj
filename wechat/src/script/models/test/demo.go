package test

import (
	"comm/comm"
	"comm/goError"
	"github.com/astaxie/beego/logs"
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

	logs.Info("执行完成")
	return nil
}
