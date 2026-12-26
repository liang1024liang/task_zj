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
	num := cache.GetDeviceSendMsgNum("7418c58d56c65e4d264c266ab8e37f13", "5561996982858")
	fmt.Println("num", num)
	logs.Info("执行完成")
	return nil
}
