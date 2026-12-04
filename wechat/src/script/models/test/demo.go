package test

import (
	"comm/comm"
	"comm/goError"
	info "script/webstru"
	"serApi/dllApi"
)

// 群发
type DemoServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *DemoServer) getUid() string {
	return this.Sess.Uid
}

// 开
func (this *DemoServer) Open(req *info.OpenReq, rsp *info.OpenRsp) *goError.ErrRsp {
	req1 := &dllApi.CloseOpenStatusReq{
		Ptype: int64(1),
		Url:   req.Url,
	}
	dRsp, _ := dllApi.CloseOpenStatus(req1, -1, true, 10)
	if dRsp == nil {
		rsp.Message = "执行失败"
		return nil
	}

	rsp.Message = "执行成功"
	return nil
}

// 关
func (this *DemoServer) Close(req *info.CloseReq, rsp *info.CloseRsp) *goError.ErrRsp {
	req1 := &dllApi.CloseOpenStatusReq{
		Ptype: int64(2),
	}
	dRsp, _ := dllApi.CloseOpenStatus(req1, -1, true, 10)
	if dRsp == nil {
		rsp.Message = "执行失败"
		return nil
	}

	rsp.Message = "执行成功"
	return nil
}

// 查看状态
func (this *DemoServer) Status(req *info.StatusReq, rsp *info.StatusRsp) *goError.ErrRsp {
	req1 := &dllApi.CloseOpenStatusReq{
		Ptype: int64(3),
	}
	dRsp, _ := dllApi.CloseOpenStatus(req1, -1, true, 10)
	if dRsp == nil {
		rsp.Message = "执行失败"
		return nil
	}
	if dRsp.Url == "" {
		rsp.Message = "目前处于关闭状态"
	} else {
		rsp.Message = "目前处于开启状态,目前的url:" + dRsp.Url
	}

	return nil
}
