package utils

import (
	"fmt"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"selfComm/wxComm/wxHttp"
	"utils"
)

var apiUrl = "https://api.qialcu.com/"
var apiKey = "xyk_0442f59b6ea07fcf8acd1159f917b5d971670ebe2eba5f58"

//获取真机列表
func GetDeviceList(page int64) (*GetDeviceListRsp, error) {
	api := apiUrl + "api/v1/open/modules/mod_com.whatsapp/agents?page=" + utils.IntToStr(page) + "&pageSize=200&includeOffline=true"
	headerMap := make(map[string]string)
	headerMap["Content-Type"] = "application/json"
	headerMap["X-Api-Key"] = apiKey
	rsp := wxHttp.ZHttp(wxHttp.ZHttpReqParam{
		Url:     api,
		Headers: headerMap,
		Method:  "get",
		Timeout: 60,
	})
	ret := &GetDeviceListRsp{}
	fmt.Println(string(rsp.Body))
	if rsp.Err == nil {
		jsoniter.UnmarshalFromString(string(rsp.Body), &ret)
	} else {
		return ret, rsp.Err
	}
	return ret, nil
}

//发送真机消息
func SendMsgDevice(req *SendMsgDeviceReq) (*SendMsgDeviceRsp, error) {
	reqStr, _ := jsoniter.MarshalToString(req)
	logs.Info("SendMsgDevice req:", reqStr)
	api := apiUrl + "api/v1/open/modules/mod_com.whatsapp/actions/send_message/dispatch"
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
	logs.Info("SendMsgDevice rsp:", reqStr)
	ret := &SendMsgDeviceRsp{}
	if rsp.Err == nil {
		logs.Info("SendMsgDevice rsp:", string(rsp.Body))
		jsoniter.UnmarshalFromString(string(rsp.Body), &ret)
	} else {
		logs.Error("SendMsgDevice rsp:", rsp.Err.Error())
		return ret, rsp.Err
	}
	return ret, nil
}
