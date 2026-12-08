package api

import (
	info "api/webstru"
	"comm/comm"
	"comm/event"
	"comm/goError"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
)

type ApiServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *ApiServer) getUid() string {
	return this.Sess.Uid
}

func (this *ApiServer) Api(req *info.ApiReq, rsp *info.NullRsp) *goError.ErrRsp {
	reqStr, _ := jsoniter.MarshalToString(req)
	logs.Info("api request:", reqStr)
	if req.Event == "module.action.receipt.batch" {
		for _, item := range req.Items {
			req1 := &event.ReceiveMessagesReq{}
			req1.RequestId = item.RequestID
			req1.ClientReqId = item.ClientReqID
			req1.DeviceId = item.DeviceID
			req1.ModuleId = item.ModuleID
			req1.Action = item.Action
			req1.State = item.State
			req1.Ok = item.OK
			req1.Code = item.Code
			req1.Status = item.Status
			req1.DeliveryState = item.DeliveryState
			req1.Message = item.Message
			event.AddMessageTaskResult(event.TaskTypeUserMessageResult, req1.DeviceId, req1)
		}
	}
	return nil
}
