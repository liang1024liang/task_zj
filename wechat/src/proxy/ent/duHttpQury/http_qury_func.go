package duHttpQury

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"selfComm/wxComm/wxHttp"
)

var apiUrl = "https://tls.v168.vip"

// 导入json号
func ImportJson(account, ipType, host, port, user, pwd string, param interface{}) (*ImportJsonRsp, error) {
	api := apiUrl + "/api/login/import-json"
	headerMap := make(map[string]string)
	headerMap["Content-Type"] = "application/json"
	channel := beego.AppConfig.String("channel")
	ant := &Ant{
		SessionId: GenerateUniqueString(),
		Channel:   channel,
		Type:      ipType,
		Host:      host,
		Port:      port,
		User:      user,
		Pwd:       pwd,
		Data:      param,
	}
	//paramStr, _ := jsoniter.MarshalToString(ant)
	//logs.Info("ImportJson req device:" + device + " param :" + paramStr)
	rsp := wxHttp.ZHttp(wxHttp.ZHttpReqParam{
		Url:     api,
		Headers: headerMap,
		Method:  "post",
		Content: ant,
		Timeout: 30,
	})
	//logs.Info("ImportJson device: " + device + " result: " + string(rsp.Body))
	ret := &ImportJsonRsp{}
	if rsp.Err == nil {
		jsoniter.UnmarshalFromString(string(rsp.Body), &ret)
	} else {
		logs.Info("ImportJson err  device: " + account + rsp.Err.Error())
		return ret, rsp.Err
	}

	return ret, nil
}
