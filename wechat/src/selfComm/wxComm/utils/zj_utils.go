package utils

import (
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"selfComm/wxComm/wxHttp"
	"utils"
)

var apiUrl = "https://api.qialcu.com/"
var apiKey = "xyk_7a74c553f2b9f79a48efbdbb6673179d66ba70e1d352d452"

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
	ret := &SendMsgDeviceRsp{}
	fmt.Println(string(rsp.Body))
	if rsp.Err == nil {
		jsoniter.UnmarshalFromString(string(rsp.Body), &ret)
	} else {
		return ret, rsp.Err
	}
	return ret, nil
}
