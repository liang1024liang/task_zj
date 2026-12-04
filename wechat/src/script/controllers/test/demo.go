package test

import (
	"comm/goError"
	"script/controllers"
	"script/models/test"
	info "script/webstru"

	"github.com/json-iterator/go"
)

type DemoController struct {
	controllers.AdminController
}

// 开
func (this *DemoController) Open() {
	req := &info.OpenReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &test.DemoServer{
		Sess: this.Sess,
	}
	rsp := &info.OpenRsp{}
	erro := member.Open(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 关
func (this *DemoController) Close() {
	req := &info.CloseReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &test.DemoServer{
		Sess: this.Sess,
	}
	rsp := &info.CloseRsp{}
	erro := member.Close(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 查询目前打开还是关闭
func (this *DemoController) Status() {
	req := &info.StatusReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &test.DemoServer{
		Sess: this.Sess,
	}
	rsp := &info.StatusRsp{}
	erro := member.Status(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 测试1
func (this *DemoController) Demo() {
	req := &info.DemoReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &test.DemoServer{
		Sess: this.Sess,
	}
	rsp := &info.DemoRsp{}
	erro := member.Demotwo(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}
