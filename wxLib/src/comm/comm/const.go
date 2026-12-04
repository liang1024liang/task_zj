package comm

//serverName
const (
	ServerWechatDll = "tj_wechatdll"
	ServerData      = "tj_data"
	ServerTask      = "tj_task"
	ServerOnline    = "tj_online"
	ServerWebFace   = "tj_webface"
	ServerCheck     = "tj_check"
)

//cfg 配置
const (
	RunMode = "runmode" //运行模式
)

//inc 值类型
const (
	MenuId      = "menuId"
	RoleId      = "roleId"
	ChatMessage = "chatMessage"
)

// PlanTaskStatus
const (
	PlanTaskStatusStart = 1 //启动
	PlanTaskStatusStop  = 2 //主动关闭
	PlanTaskSleep       = 7 //方案在休眠中
)

// ykName
const (
	FengGe    = "FengGe"
	XiangZong = "XiangZong"
)
