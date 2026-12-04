package cache

// 账号信息
type AccountInfo struct {
	Account           string `json:"device"`       //账号
	AccountType       int64  `json:"account_type"` //账号类型 1-个人号 2-商业号
	Token             string `json:"token"`        //token
	Head              string `json:"head"`         //头像
	NickName          string `json:"nick_name"`    //昵称
	LogId             string `json:"log_id"`       //修改昵称日志id
	Verify            int64  `json:"verify"`       //二次认证 0-未认证 1-已认证
	DeviceToken       string `json:"device_token"` //设备token
	Regid             int64  `json:"regid"`
	FbKey             string `json:"fb_key"`              //fb_key
	Protocol          int64  `json:"protocol"`            //0-默认协议 1-营销协议 2-炒群协议 3-客服协议
	SessionId         string `json:"session_id"`          //新增参数
	Node              string `json:"node"`                //新增参数
	AccountImportType int64  `json:"account_import_type"` //账号导入类型 1-6段号 2-5段号
	AccountGroup      string `json:"account_group"`       //账号分组
	UserCount         int64  `json:"user_count"`          //账号使用次数
}

type ProxyIpInfo struct {
	Type       string `json:"type"`
	Host       string `json:"host"`
	Port       string `json:"port"`
	User       string `json:"user"`
	Pwd        string `json:"pwd"`
	Country    string `json:"country"`     //国家
	IpCategory int64  `json:"ip_category"` //ip类别 1-静态ip 2-动态ip
	IpType     int64  `json:"ip_type"`     //ip类型 1-ipV4 2-ipv6
	IpId       string `json:"ip_id"`
}

type SendMsgTaskInfo struct {
	Uid          string     `json:"uid"`
	TaskId       string     `json:"task_id"`
	DataPackId   string     `json:"data_pack_id"`  //数据包id
	SendNum      int64      `json:"send_num"`      //账号每群发条数
	MinTime      int64      `json:"min_time"`      //间隔最小时间
	MaxTime      int64      `json:"max_time"`      //间隔最大时间
	MaterialList []Material `json:"material_list"` //素材列表
	Step         int64      `json:"step"`          //当前步骤
	Status       int64      `json:"status"`        //状态
	NextTime     int64      `json:"next_time"`     //下一步执行时间
	IsAddFriend  int64      `json:"is_add_friend"` //是否添加好友 0-是 1-否
	SendType     int64      `json:"send_type"`     //1-系统默认模式 2-快打模式 3-动态发送模式 4-频道快发模式5-频道慢打
	IsClose      int64      `json:"is_close"`      //是否关闭 0 - 否  1 - 是
	Cname        string     `json:"cname"`         //频道名称
	Cdesc        string     `json:"cdesc"`         //频道描述
	Cpicture     string     `json:"cpicture"`      //频道头像
}

type SendMsgPostTaskInfo struct {
	Uid        string   `json:"uid"`
	Account    string   `json:"device"`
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
	RecordId     string     `json:"record_id"`
	Account      string     `json:"device"`
	Target       string     `json:"target"`
	Lid          string     `json:"lid"`
	Jid          string     `json:"jid"`
	Content      string     `json:"content"`       //消息内容
	SendTime     int64      `json:"send_time"`     //推送时间
	IsRead       int64      `json:"is_read"`       //是否已读 1-未读 2-已读
	IsArrived    int64      `json:"is_arrived"`    //是否送达 0-未送达 2-已送达
	ReadTime     int64      `json:"read_time"`     //已读时间
	IsReply      int64      `json:"is_reply"`      //是否回复 1-未回复 2-已回复
	ReplyTime    int64      `json:"reply_time"`    //回复时间
	Status       int64      `json:"status"`        //1-发送中 2-发送失败 3-发送成功
	MsgStatus    int64      `json:"msg_status"`    //发送状态 1-发送成功 2-发送失败
	MaterialList []Material `json:"material_list"` //素材列表
	MaterialType int64      `json:"material_type"` //类型 1-文字 2-图片 3-语音 4-视频 5-语音呼叫 6-名片
	Step         int64      `json:"step"`
	ErrNum       int64      `json:"err_num"`   //错误次数
	SendNum      int64      `json:"send_num"`  //需要发送的数量
	SendType     int64      `json:"send_type"` //1-系统默认模式 2-快打模式 3-动态发送模式 4-动态快发模式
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
