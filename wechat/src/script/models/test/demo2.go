package test

import (
	"comm/goError"
	"encoding/base64"
	"fmt"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"proxy/ent/httpQury"
	proxyinfo "proxy/ent/info"
	info "script/webstru"
	"selfComm/wxComm"
	"utils"
)

func (this *DemoServer) Demotwo(req *info.DemoReq, rsp *info.DemoRsp) *goError.ErrRsp {
	logs.Info("进来了.....")
	para := &proxyinfo.MessageSendParam{}
	para.Account = "21690404478"
	para.Target = "355692051682@s.whatsapp.net"
	para.Type = "ad2"
	map1 := make(map[string]interface{})
	_, w, h := wxComm.GetBase64ByUrl("https://wstask.s3.ap-southeast-1.amazonaws.com/pack/server/tmp/56a22eff0f44770fb857dd513e05bb44.jpg")
	imageSmall := wxComm.GetBase64ByUrlSmall("https://wstask.s3.ap-southeast-1.amazonaws.com/pack/server/tmp/56a22eff0f44770fb857dd513e05bb44.jpg", utils.StrToInt(w), utils.StrToInt(h))
	map1["title"] = base64.StdEncoding.EncodeToString([]byte("测试"))
	map1["thumb"] = imageSmall
	str2 := utils.RandStr2(8)
	textContent := str2 + "你好"
	map1["description"] = base64.StdEncoding.EncodeToString([]byte(textContent))
	map1["url"] = base64.StdEncoding.EncodeToString([]byte("https://bit.ly/4wRY8wj"))
	para.Content = map1
	send := httpQury.MessageSendAsyn(para)
	fmt.Println(jsoniter.MarshalToString(send))
	logs.Info("执行完成")
	return nil
}
