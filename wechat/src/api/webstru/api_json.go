package info

type NullRsp struct {
}

type ApiReq struct {
	Ptype    int64       `json:"ptype"`    //1-账号 2-消息
	Account  string      `json:"device"`   //手机号
	Callback string      `json:"callback"` //游戏台子回调地址
	Data     interface{} `json:"data"`
}
