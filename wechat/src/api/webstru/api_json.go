package info

type NullRsp struct {
}

type ApiReq struct {
	Ptype    int64       `json:"ptype"`    //1-账号 2-消息
	Account  string      `json:"device"`   //手机号
	Callback string      `json:"callback"` //游戏台子回调地址
	Data     interface{} `json:"data"`
}

type AccountData struct {
	Action    string `json:"action"` //login logout
	SessionId string `json:"sessionId"`
	Node      string `json:"node"`
	Reason    string `json:"reason"`  //错误原因
	GroupId   string `json:"groupId"` //账号分组
	User      struct {
		Id string `json:"id"` //556899188271:31@s.whatsapp.net
	} `json:"user"` //账号分组
}

type MessageData struct {
	Action     string `json:"action"`
	MessageId  string `json:"messageId"`
	RemoteJid  string `json:"remoteJid"`
	PeerDigits string `json:"peerDigits"`
	Status     int64  `json:"status"` // 3-送达 4-已读
	SessionId  string `json:"sessionId"`
	Node       string `json:"node"`
}
