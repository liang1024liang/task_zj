package utils

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"selfComm/wxComm/wxHttp"
	"utils"
)

var apiUrl = "https://api.qialcu.com/"
var apiKey = beego.AppConfig.String("apiKey")

//获取真机列表
func GetDeviceList(modId string, page int64) (*GetDeviceListRsp, error) {
	api := apiUrl + "api/v1/open/modules/" + modId + "/agents?page=" + utils.IntToStr(page) + "&pageSize=200&includeOffline=true"
	headerMap := make(map[string]string)
	headerMap["Content-Type"] = "application/json"
	headerMap["X-Api-Key"] = apiKey
	rsp := wxHttp.ZHttp(wxHttp.ZHttpReqParam{
		Url:     api,
		Headers: headerMap,
		Method:  "get",
		Timeout: 120,
	})
	ret := &GetDeviceListRsp{}
	if rsp.Err == nil {
		jsoniter.UnmarshalFromString(string(rsp.Body), &ret)
	} else {
		return ret, rsp.Err
	}
	return ret, nil
}

//发送真机消息
func SendMsgDevice(req *SendMsgDeviceReq) (*SendMsgDeviceRsp, error) {
	/*reqStr, _ := jsoniter.MarshalToString(req)
	logs.Info("SendMsgDevice req:", reqStr)*/
	req.ModuleId = "mod_com.whatsapp"
	/*if req.ModuleId == "" {
	}*/
	api := apiUrl + "api/v1/open/modules/" + req.ModuleId + "/actions/send_message/dispatch"
	headerMap := make(map[string]string)
	headerMap["Content-Type"] = "application/json"
	headerMap["X-Api-Key"] = apiKey
	rsp := wxHttp.ZHttp(wxHttp.ZHttpReqParam{
		Url:     api,
		Headers: headerMap,
		Method:  "post",
		Content: req,
		Timeout: 60,
	})
	ret := &SendMsgDeviceRsp{}
	if rsp.Err == nil {
		//logs.Info("SendMsgDevice rsp:", string(rsp.Body))
		jsoniter.UnmarshalFromString(string(rsp.Body), &ret)
	} else {
		logs.Error("SendMsgDevice rsp:", rsp.Err.Error())
		return ret, rsp.Err
	}
	return ret, nil
}
