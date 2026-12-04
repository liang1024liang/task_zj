package deviceScan

import (
	info "api/webstru"
	"comm/comm"
	"comm/goError"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"serApi/dllApi"
)

type DeviceScanServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *DeviceScanServer) getUid() string {
	return this.Sess.Uid
}

func (this *DeviceScanServer) Api(req *info.DeviceScanReq, rsp *info.DeviceScanRsp) *goError.ErrRsp {
	reqStr, _ := jsoniter.MarshalToString(req)
	logs.Info("DeviceScanServer.Api req:", reqStr)
	deviceScanReq := &dllApi.DeviceScanReq{
		Account: req.Account,
		Qrcode:  req.Qrcode,
	}
	deviceScanRsp, _ := dllApi.DeviceScan(deviceScanReq, -1, true, 120)
	if deviceScanRsp == nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	rspStr, _ := jsoniter.MarshalToString(deviceScanRsp)
	logs.Info("DeviceScanServer.Api rsp:", rspStr)
	rsp.Code = deviceScanRsp.Code
	rsp.ErrMsg = deviceScanRsp.ErrMsg
	return nil
}
