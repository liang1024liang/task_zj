package event

// task 事件
const (
	//发送消息
	TaskTypeSendMsgEvent     = "TaskTypeSendMsgEvent"
	TaskTypeSendMsgEventBack = "TaskTypeSendMsgEventBack"
	//处理消息发送结果
	AccountMessageResultEvent = "AccountMessageResultEvent"
	//处理消息回调
	AccountMessageCallBackEvent = "AccountMessageCallBackEvent"
)
type TaskEventTaskIdInfo struct {
	Phone    string
	TaskType int64
	TaskId   string
	TaskTime int64
}
// 发送消息
type TaskTypeSendMsgEventReq struct {
	Uid           string
	SendMsgTaskId string
	SendMsgTaskInfoId string
	DeviceId       string
	Target        string
	Type          int64 // 1-文字 2-图片 3-音频 4-视频 5-语音呼叫 6-名片
	Content       string
	Remark        string
	DataPackId    string
	MaterialListStr   string
	MaterialType      int64
	SendNum           int64
	ClientReqId string
	IsFirstSend        bool  //是否第一次发送 true 是，false 否
	TaskEventTaskIdInfo
}

type ReceiveMessagesReq struct {
	Id       string `json:"id"`
	Account  string `json:"account"`
	From     string `json:"from"`
	Type     string `json:"type"`
	Ctype    string `json:"ctype"`
	Content  string `json:"content"`
	Time     int64  `json:"time"`
	To       string `json:"to"`
	Read     bool   `json:"read"`
	FromType int64  `json:"from_type"` //from是手机号还是lid 0-lid 1-手机号
	IsSendPost bool   `json:"is_send_post"` //true 并发发送
	TaskEventTaskIdInfo
}