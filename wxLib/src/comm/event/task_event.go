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
	Account       string
	Target        string
	Lid           string
	Jid           string
	Type          int64 // 1-文字 2-图片 3-音频 4-视频 5-语音呼叫 6-名片
	Content       string
	Remark        string
	DataPackId    string
	//Chaos         bool

	//================
	IsUp              bool //是否上传通讯了 false-否 true-是
	SendMsgTaskInfoId string
	MaterialListStr   string
	MaterialType      int64
	UpErrNum          int64 `json:"up_err_num"` //上传通讯录失败次数
	SendNum           int64
	IsAddFriend       int64 //0-需要添加好友 1-不需要添加好友
	Cname   string
	Cdesc string
	Cpicture string
	ChannelJid    string
	SendType     int64      //1-系统默认模式 2-快打模式 3-动态发送模式 4-频道快发模式 5-频道慢打模式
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