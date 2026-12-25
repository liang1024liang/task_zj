package event

// task 事件
const (
	//发送消息
	TaskTypeSendMsgEvent     = "TaskTypeSendMsgEvent"
	TaskTypeSendMsgEventBack = "TaskTypeSendMsgEventBack"
	//处理消息发送结果
	AccountMessageResultEvent = "AccountMessageResultEvent"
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
	PhoneId        string
	ModuleId        string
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
	RequestId       string `json:"requestId"`
	ClientReqId  string `json:"clientReqId"`
	DeviceId     string `json:"deviceId"`
	ModuleId     string `json:"moduleId"`
	Action    string `json:"action"`
	State     string  `json:"state"` //SUCCEEDED FAILED
	Ok       bool `json:"ok"`
	Code       string `json:"code"`
	Status     int   `json:"status"` // 4-服务端已发出 / 单勾 5对端设备已确认送达 / 双勾
	DeliveryState     string   `json:"deliveryState"`//  succeeded  sent  delivered
	Message string  `json:"message"`
	TaskEventTaskIdInfo
}