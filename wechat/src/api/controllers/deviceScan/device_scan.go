package deviceScan

import (
	"api/controllers"
	"api/models/deviceScan"
	info "api/webstru"
	"comm/goError"
	"github.com/json-iterator/go"
)

type DeviceScanController struct {
	controllers.AdminController
}

func (this *DeviceScanController) Api() {
	req := &info.DeviceScanReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &deviceScan.DeviceScanServer{
		Sess: this.Sess,
	}
	rsp := &info.DeviceScanRsp{}
	erro := member.Api(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}
