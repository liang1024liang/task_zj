package device

import (
	"comm/goError"
	jsoniter "github.com/json-iterator/go"
	"webface/controllers"
	"webface/models/device"
	info "webface/webstru"
)

type DeviceController struct {
	controllers.AdminController
}

//账号分组-列表
func (this *DeviceController) GetDeviceGroupList() {
	req := &info.GetDeviceGroupListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.DeviceServer{
		Sess: this.Sess,
	}
	rsp := &info.GetDeviceGroupListRsp{}
	erro := member.GetDeviceGroupList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//账号分组-操作
func (this *DeviceController) DoDeviceGroup() {
	req := &info.DoDeviceGroupReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.DeviceServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoDeviceGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//账号列表
func (this *DeviceController) GetDeviceInfoList() {
	req := &info.GetDeviceInfoListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.DeviceServer{
		Sess: this.Sess,
	}
	rsp := &info.GetDeviceInfoListRsp{}
	erro := member.GetDeviceInfoList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//移动至其他分组
func (this *DeviceController) DoUpGroup() {
	req := &info.DoUpGroupReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.DeviceServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoUpGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//分组排序
func (this *DeviceController) SortGroup() {
	req := &info.SortGroupReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.DeviceServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.SortGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 查看设备数量
func (this *DeviceController) GetDevicesInfo() {
	req := &info.NullReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.DeviceServer{
		Sess: this.Sess,
	}
	rsp := &info.GetDevicesInfoRsp{}
	erro := member.GetDevicesInfo(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}
