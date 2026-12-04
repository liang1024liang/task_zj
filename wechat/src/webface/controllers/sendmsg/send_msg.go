package sendmsg

import (
	"comm/goError"
	"github.com/json-iterator/go"
	"webface/controllers"
	"webface/models/sendmsg"
	"webface/webstru"
)

type SendMsgController struct {
	controllers.AdminController
}

// 群发任务-列表
func (this *SendMsgController) GetSendMsgTaskList() {
	req := &info.GetSendMsgTaskListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.GetSendMsgTaskListRsp{}
	erro := member.GetSendMsgTaskList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 群发任务-详情
func (this *SendMsgController) GetSendMsgInfoList() {
	req := &info.GetSendMsgInfoListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.GetSendMsgInfoListRsp{}
	erro := member.GetSendMsgInfoList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 群发任务-添加
func (this *SendMsgController) AddSendMsgTask() {
	req := &info.AddSendMsgTaskReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.AddSendMsgTask(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 获取群发分组
func (this *SendMsgController) GetSendMsgGroup() {
	req := &info.NullReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.GetSendMsgGroupRsp{}
	erro := member.GetSendMsgGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 批量删除
func (this *SendMsgController) DoBatchDelSendMsgTask() {
	req := &info.DoBatchDelSendMsgTaskReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBatchDelSendMsgTask(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

// 关闭群发
func (this *SendMsgController) DoBatchCloseSendMsgTask() {
	req := &info.DoBatchCloseSendMsgTaskReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBatchCloseSendMsgTask(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

func (this *SendMsgController) DoOutTaskExcel() {
	req := &info.DoOutTaskExcelReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.DoOutTaskExcelRsp{}
	erro := member.DoOutTaskExcel(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

func (this *SendMsgController) DoOutTaskRecordExcel() {
	req := &info.DoOutTaskRecordExcelReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.DoOutTaskRecordExcelRsp{}
	erro := member.DoOutTaskRecordExcel(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

func (this *SendMsgController) GetDataSum() {
	req := &info.GetDataSumReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &sendmsg.SendMsgServer{
		Sess: this.Sess,
	}
	rsp := &info.GetDataSumRsp{}
	erro := member.GetDataSum(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}
