package test

import (
	"comm/goError"
	"github.com/astaxie/beego/logs"
	info "script/webstru"
)

func (this *DemoServer) Demotwo(req *info.DemoReq, rsp *info.DemoRsp) *goError.ErrRsp {
	logs.Info("进来了.....")

	logs.Info("执行完成")
	return nil
}
