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
