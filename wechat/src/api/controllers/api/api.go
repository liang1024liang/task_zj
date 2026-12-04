package api

import (
	"api/controllers"
	"api/models/api"
	info "api/webstru"
	"comm/goError"
	"fmt"
	"github.com/json-iterator/go"
)

type DllApiController struct {
	controllers.AdminController
}

func (this *DllApiController) Api() {
	req := &info.ApiReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		fmt.Println("回调的参数: ", string(this.Ctx.Input.RequestBody))
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &api.ApiServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.Api(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}
