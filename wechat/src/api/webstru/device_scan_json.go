package info

type DeviceScanReq struct {
	Account string `json:"device"` //账号
	Qrcode  string `json:"qrcode"` //二维码
}

type DeviceScanRsp struct {
	Code   int64
	ErrMsg string
}
