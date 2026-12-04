package event

// task 事件
const (
	//发送消息
	TaskTypeSendMsgEvent     = "TaskTypeSendMsgEvent"
	//处理消息发送结果
	AccountMessageResultEvent = "AccountMessageResultEvent"
	//处理消息回调
	AccountMessageCallBackEvent = "AccountMessageCallBackEvent"
)

// 都有的字段
type TaskEventTaskIdInfo struct {
	Phone    string
	TaskType int64
	TaskId   string
	TaskTime int64
}

// 登录
type TaskUserLoginEventReq struct {
	Ptype   int64 //0-上线 1-修改昵称 2-获取7段
	Uid     string
	Account []string
	TaskEventTaskIdInfo
}

// 下线
type TaskUserLogoutEventReq struct {
	Uid     string
	Account []string
	TaskEventTaskIdInfo
}

// 移除
type TaskUserRemoveEventReq struct {
	Uid     string
	Account []string
	Dllmod  string
	TaskEventTaskIdInfo
}

// 设置商店名称
type TaskTypeShopNameEventReq struct {
	Uid      string
	Account  string
	NickName string
	LogId    string //修改昵称日志id
	IsCheck  bool   //是否检测 false 否 true 是
	TaskEventTaskIdInfo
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

type TaskTypeAccountHeadimgEventReq struct {
	Uid      string
	Account  string
	ImageUrl string
	LogId    string
	TaskEventTaskIdInfo
}

type TaskTypeContactHeadimgEventReq struct {
	Uid     string
	Account string
	Target  string
	TaskEventTaskIdInfo
}

type TaskTypeInheritAccountEventReq struct {
	Uid         string
	FromAccount string
	FromWorkId  string
	FromStaffNo string
	ToAccount   string
	TaskEventTaskIdInfo
}

type TaskTypeVerifyTwostepEventReq struct {
	Uid     string
	Account string
	Pincode string
	TaskEventTaskIdInfo
}

type TaskTypePullGroupEventReq struct {
	Uid          string
	Qid          string
	SessionId    string //新增参数
	Node    string //新增参数
	Account      string
	AccountLid   string
	PfAccount   string
	PfAccountLid   string
	PfAccountSessionId   string
	PfAccountNode   string
	AdAccount    string
	AdAccountSessionId    string //新增参数
	AdAccountNode    string //新增参数
	AdAccountLid string
	SendAccount  string
	YmAccount    string
	YmAccountLid    string
	Qname        string
	Ad           string
	Members         []string //群成员
	ErrMembers      []string //异常的群成员
	PullGroupInfoId string
	PullNum         int64
	DataPackId      string
	ErrNum          int64
	SendMsgErr      int64
	PullGroupTaskId string
	IsAnnouncement  int64  //是否禁言 0-否 1-是
	Mindex          int    //素材索引
	AutoAd          string //炒群话术
	InviteLink      string //邀请链接
	Qremark         string //群描述
	Qavatar         string //群头像
	TaskConf        int    //拉群人数
	IsCreateGroup   bool   //是否开始建群,如果未开始建群 user_pull_group 要还全部数据
	Mod             int64  //1-模式1 2-模式2
	AccountImportType  int64      //账号导入类型 1-6段号 2-5段号  //新增参数
	MonitorAccount  string //监控号
	JidMap   map[string]string //jid
	LidMap   map[string]string //lid
	DataPackList []string          //数据包获取的数据


	TaskEventTaskIdInfo
}

// 炸群
type TaskTypeZhaGroupEventReq struct {
	Uid         string
	Ad          string
	SendAccount string
	Qid         string
	AutoAd      string //炒群话术
	Mindex      int    //素材索引
	TaskEventTaskIdInfo
}

type TaskTypeKeepEventReq struct {
	Uid        string
	KeepTaskId string
	Account    string
	Qurl       string
	Qid        string
	Ad         []string
	EndTime    int64
	IsInGroup  int64 //0-未进群 1-已进群
	ErrNum     int64
	TaskEventTaskIdInfo

	IsCreateGroup int64 //0-未建群 1-已建群
	Baccount      string
	LastAccount   string
}

type TaskTypeBigGroupEventReq struct {
	Uid             string
	BigGroupTaskId  string
	PullAccountList []string //拉手
	Qurl            string   //邀请链接
	Qname           string   //群名称
	Qremark         string   //群描述
	Qavatar         string   //群头像
	AdAccount       string   //营销号

	Qid         string   //群id
	InAccList   []string //进群的拉手
	InAdAccount string   // 进群的营销号

	TaskEventTaskIdInfo
}

// 炒群
type TaskTypeMarketGroupEventReq struct {
	Uid        string
	TaskId     string
	TaskInfoId string
	AdAccount1 string //营销账号1
	AdAccount2 string //营销账号2
	AdAccount3 string //营销账号3
	InviteLink string //邀请链接

	Staus1 int64 //营销账号1 0-未进群 1-已进群
	Staus2 int64 //营销账号2 0-未进群 1-已进群
	Staus3 int64 //营销账号3 0-未进群 1-已进群

	Qid       string
	Account   string //拉群账号
	MemberNum int64  //群成员数量
	Qname     string //群名称

	TaskEventTaskIdInfo
}

// 发送消息-快打
type TaskTypeFastSendMsgEventReq struct {
	Uid           string
	SendMsgTaskId string
	Account       string
	//Target        string
	Targets    []string //上传通讯录成功的数据
	TarLidMap  map[string]string
	Numbsers   []string //原始数据
	Type       int64    // 1-文字 2-图片 3-音频 4-视频 5-语音呼叫 6-名片
	Content    string
	Remark     string
	DataPackId string
	//Chaos         bool

	//================
	IsUp              bool //是否上传通讯了 false-否 true-是
	SendMsgTaskInfoId string
	MaterialListStr   string
	MaterialType      int64
	UpErrNum          int64 //上传通讯录失败次数
	SendNum           int64
	IsAddFriend       int64 //0-需要添加好友 1-不需要添加好友
	TaskEventTaskIdInfo
}

// 发送消息-频道
type TaskTypeChannelSendMsgEventReq struct {
	Uid           string
	SendMsgTaskId string
	Account       string
	Targets    []string //上传通讯录成功的数据
	Numbsers   []string //原始数据
	Type       int64    // 1-文字 2-图片 3-音频 4-视频 5-语音呼叫 6-名片
	Content    string
	Remark     string
	DataPackId string
	SendMsgTaskInfoId string
	MaterialListStr   string
	Cname   string
	Cdesc string
	Cpicture string
	SendNum           int64
	IsAddFriend       int64 //0-需要添加好友 1-不需要添加好友
	JidMap   map[string]string //jid
	LidMap   map[string]string //Lid
	ChannelJid    string
	TaskEventTaskIdInfo
}

type TaskTypeFbkeyGetEventReq struct {
	Uid     string
	Account string
	TaskEventTaskIdInfo
}
