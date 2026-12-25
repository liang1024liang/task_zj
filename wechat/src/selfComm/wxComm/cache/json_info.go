package cache

type SendMsgTaskInfo struct {
	Uid        string `json:"uid"`
	TaskId     string `json:"task_id"`
	TaskInfoId string `json:"task_info_id"`
	DeviceId   string `json:"deviceId"`
	Phone      string `json:"Phone"`
	NextTime   int64  `json:"next_time"` //下一步执行时间
}

type SendMsgTaskConfig struct {
	Uid          string     `json:"uid"`
	TaskId       string     `json:"task_id"`
	DataPackId   string     `json:"data_pack_id"`  //数据包id
	GroupId      string     `json:"group_id"`      //分组id
	SendNum      int64      `json:"send_num"`      //账号每群发条数
	SendSumNum   int64      `json:"send_sum_num"`  //发送的总条数
	IntervalTime int64      `json:"interval_time"` //间隔时间
	MaterialList []Material `json:"material_list"` //素材列表
	IsClose      int64      `json:"is_close"`      //是否关闭 0 - 否  1 - 是
	Status       int64      `json:"status"`        //任务状态 1-执行中 2-完成
}

type SendMsgPostTaskInfo struct {
	Uid        string   `json:"uid"`
	DeviceId   string   `json:"deviceId"`
	TaskId     string   `json:"task_id"`
	TaskInfoId string   `json:"task_info_id"`
	DataPackId string   `json:"data_pack_id"` //数据包id
	SendNum    int64    `json:"send_num"`     //账号每群发条数
	Targets    []string `json:"targets"`      //发送数据
}

// 素材
type Material struct {
	MaterialId string `json:"material_id"` //素材id
	Content    string `json:"content"`     //内容
	Type       int64  `json:"type"`        //类型 1-文字 2-图片 3-语音 4-视频 5-语音呼叫 6-名片
	Remark     string `json:"remark"`
}

type SendMsgRecord struct {
	Uid          string     `json:"uid"`
	DataPackId   string     `json:"data_pack_id"`
	TaskId       string     `json:"task_id"`
	TaskInfoId   string     `json:"task_info_id"`
	ClientReqId  string     `json:"ClientReqId"`
	DeviceId     string     `json:"deviceId"`
	Phone        string     `json:"phone"`
	Target       string     `json:"target"`
	Content      string     `json:"content"`       //消息内容
	SendTime     int64      `json:"send_time"`     //推送时间
	IsRead       int64      `json:"is_read"`       //是否已读 1-未读 2-已读
	IsArrived    int64      `json:"is_arrived"`    //是否送达 0-未送达 2-已送达
	ReadTime     int64      `json:"read_time"`     //已读时间
	IsReply      int64      `json:"is_reply"`      //是否回复 1-未回复 2-已回复
	ReplyTime    int64      `json:"reply_time"`    //回复时间
	Status       int64      `json:"status"`        //1-发送中 2-发送失败 3-发送成功 4-发送结果未知
	MsgStatus    int64      `json:"msg_status"`    //发送状态 1-发送成功 2-发送失败
	MaterialList []Material `json:"material_list"` //素材列表
	MaterialType int64      `json:"material_type"` //类型 1-文字 2-图片 3-语音 4-视频 5-语音呼叫 6-名片
	ErrNum       int64      `json:"err_num"`       //错误次数
	SendNum      int64      `json:"send_num"`      //需要发送的数量
}

type GlobalSetting struct {
	IsAutoTranslate int64  `json:"is_auto_translate"` //1-否 2-是
	ReceiveTarget   string `json:"receive_target"`    //接收消息翻译语言
	ChatTranslate   int64  `json:"chat_translate"`    //聊天框翻译类型 1-手动翻译 2-自动翻译
	SendTarget      string `json:"send_target"`       //聊天发送语言
}

// 账号信息
type SysConfig struct {
	AutoPullGroup   int64 `json:"auto_pull_group"`   //拉群(通道1) 0-否 1-是
	AutoBigGroup    int64 `json:"auto_big_group"`    //拉群(通道2) 0-否 1-是
	AutoMarketGroup int64 `json:"auto_market_group"` //炒群(通道2) 0-否 1-是
}

// 任务配置
type TaskConfigInfo struct {
	MarketGroupId string     `json:"market_group_id"` //营销分组id
	DataPackId    string     `json:"data_pack_id"`    //数据包id
	MaterialList  []Material `json:"material_list"`   //素材列表
}

// 任务配置
type BigGroupConfigInfo struct {
	MaterialList []Material `json:"material_list"` //素材列表
}

type MarketGroupTaskInfo struct {
	Qid       string `json:"qid"`
	AdAccount string `json:"ad_account"`
	Content   string `json:"content"`
}

type MemberInfo struct {
	Account     string `json:"device"`       //执行账号
	TargetPhone string `json:"target_phone"` //目标账号
	Itime       int64  `json:"itime"`        //创建时间
}

// 关联用户自动建群任务配置
type RelationAutoCreateGroup5TaskConfigInfo struct {
	QName          string     `json:"q_name"`          //群名称
	QRemark        string     `json:"q_remark"`        //群描述
	PullGroupId    string     `json:"pull_group_id"`   //拉群分组
	AdGroupId      string     `json:"ad_group_id"`     //营销分组
	YmGroupId      string     `json:"ym_group_id"`     //预埋分组
	DataPackId     string     `json:"data_pack_id"`    //数据包id
	MonitorAccount string     `json:"monitor_account"` //监控号
	MaterialList   []Material `json:"material_list"`   //素材列表
	PullNum        int64      `json:"pull_num"`        //单群人数
	GroupNum       int64      `json:"group_num"`       //群数量
}

// 大群配置
type BigPullGroupConfig struct {
	PullFanId  string `json:"pull_fan_id"`  // 拉粉分组
	DataPackId string `json:"data_pack_id"` // 数据包
	PullMaxNum int64  `json:"pull_max_num"` // 单群用户数量
	PullNum    int64  `json:"pull_num"`     // 单次拉粉数量
	Interval   int64  `json:"interval"`     // 间隔时间
}

type BigGroupTaskInfo struct {
	TaskId     string `json:"task_id"`
	Id         string `json:"id"`
	Qid        string `json:"qid"`         // 群id
	InviteLink string `json:"invite_link"` // 链接
	Account    string `json:"device"`      // 拉群账号
	PfAccount  string `json:"pf_account"`  // 拉粉账号
}

type PostReceiveMessagesInfo struct {
	Target string `json:"target"`
	Error  int64  `json:"error"`
}

type TaskAccountChannelInfo struct {
	ChannelName string `json:"channel_name"` //频道名称
	ChannelJid  string `json:"channel_jid"`  //频道id
}
