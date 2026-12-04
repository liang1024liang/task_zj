package info

type NullReq struct {
}

type NullRsp struct {
}

type GetAdminUserListReq struct {
	Account     string `json:"account"`
	AccountType int    `json:"account_type"`
	Status      int64  `json:"status"` //状态 1-启用 2-禁用
	Page        int64  `json:"page"`
	Limit       int64  `json:"limit"`
}

type GetAdminUserListRsp struct {
	Total int64                   `json:"total"`
	List  []*GetAdminUserListInfo `json:"list"`
}
type GetAdminUserListInfo struct {
	Uid         string `json:"uid"`
	Account     string `json:"account"`      //账号
	AccountType int64  `json:"account_type"` //账号类型 1-管理员 2-主管 3-席位
	ValidTime   int64  `json:"valid_time"`   //有效时间
	PortNum     int64  `json:"port_num"`     //端口数量
	RoleId      int64  `json:"role_id"`      //角色id
	RoleName    string `json:"role_name"`    //角色名称
	Status      int64  `json:"status"`       //状态 1-启用 2-禁用
	PwdStr      string `json:"pwd_str"`      //明文密码
	TwoPwd      string `json:"two_pwd"`      //二级密码
	Itime       int64  `json:"itime"`        //创建时间
}

type DoAdminUserReq struct {
	Ptype       int64    `json:"ptype"`        // 1-新增 2-编辑 3-删除
	Uid         string   `json:"uid"`          //uid
	Account     string   `json:"account"`      //账号
	Pwd         string   `json:"pwd"`          //密码
	PwdStr      string   `json:"pwd_str"`      //明文密码
	TwoPwd      string   `json:"two_pwd"`      //二级密码
	AccountType int64    `json:"account_type"` //账号类型 1-管理员 2-主管 3-席位
	ValidTime   int64    `json:"valid_time"`   //有效时间
	PortNum     int64    `json:"port_num"`     //端口数量
	Status      int64    `json:"status"`       //状态 1-启用 2-禁用
	RoleId      int64    `json:"role_id"`      //角色id
	DelId       []string `json:"del_id"`       //删除id
}

// 登录
type AdminLoginReq struct {
	Account     string `json:"account"`
	Pwd         string `json:"pwd"`
	AccountType int64  `json:"account_type"` //2-主管 3-席位
}

type AdminLoginRsp struct {
	Token    string   `json:"token"`
	UserInfo UserInfo `json:"user_info"`
}
type UserInfo struct {
	Uid         string `json:"uid"`
	Account     string `json:"account"`      //账号
	AccountType int64  `json:"account_type"` //账号类型 1-管理员 2-主管 3-席位
	ValidTime   int64  `json:"valid_time"`   //有效时间
}

type MemuInfo struct {
	MenuId    int64       `json:"menu_id"`
	Children  []*MemuInfo `json:"children"`
	Icon      string      `json:"icon"`
	Api       string      `json:"api"`
	Title     Mate        `json:"mate"`
	ClassName string      `json:"class_name"`
	Pid       int64       `json:"pid"`
	Status    int64       `json:"status"`
	Sort      int64       `json:"sort"`
	Type      int64       `json:"type"`
	Url       string      `json:"path"`
}

type Mate struct {
	Title string `json:"title"`
}

// 获取code
type MenuReq struct {
	Pid int64 `json:"pid"`
}

type MenuRsp struct {
	Memu []*MemuInfo `json:"memu"`
}

type MemuSort []*MemuInfo

func (a MemuSort) Len() int           { return len(a) }
func (a MemuSort) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a MemuSort) Less(i, j int) bool { return a[i].Sort < a[j].Sort }

type DoMenuReq struct {
	Ptype     int64  `json:"ptype"` //0 新增 1编辑 2删除
	MenuId    int64  `json:"menu_id"`
	Status    int64  `json:"status"` //0 启动 1禁用
	Icon      string `json:"icon"`
	Title     string `json:"title"`
	Pid       int64  `json:"pid"`
	Sort      int64  `json:"sort"`
	Url       string `json:"url"`
	Api       string `json:"api"`
	ClassName string `json:"class_name"`
}

type RoleListReq struct {
	Name  string `json:"name"`
	Page  int64  `json:"page"`
	Limit int64  `json:"limit"`
}

type RoleListRsp struct {
	Total int64           `json:"total"`
	List  []*RoleListInfo `json:"list"`
}
type RoleListInfo struct {
	RoleId int64   `json:"role_id"`
	Name   string  `json:"name"`
	Desc   string  `json:"desc"`
	Stime  int64   `json:"stime"`
	Menu   []int64 `json:"menu"`
}

type DoRoleReq struct {
	Type   int64   `json:"type"` //0 新增 1编辑 2删除
	RoleId int64   `json:"role_id"`
	Name   string  `json:"name"`
	Desc   string  `json:"desc"`
	Menu   []int64 `json:"menu"`
}

type GetUserInfoReq struct {
	Uid string `json:"uid"`
}

type GetUserInfoRsp struct {
	Account   string `json:"account"`    //用户名
	ValidTime int64  `json:"valid_time"` //到期时间
	LastTime  string `json:"last_time"`  //剩余时间
	PortNum   int64  `json:"port_num"`   //WS端口
	Status    int64  `json:"status"`     //账号风控状态 1-启用 2-禁用
}

type OnlineReq struct {
	Online int64 `json:"online"` //1-离线 2-在线
}

type GetSysConfigRsp struct {
	AutoPullGroup   int64 `json:"auto_pull_group"`   //拉群(通道1) 0-否 1-是
	AutoBigGroup    int64 `json:"auto_big_group"`    //拉群(通道2) 0-否 1-是
	AutoMarketGroup int64 `json:"auto_market_group"` //炒群(通道2) 0-否 1-是
}

type UpSysConfigReq struct {
	AutoPullGroup   int64 `json:"auto_pull_group"`   //0-否 1-是
	AutoBigGroup    int64 `json:"auto_big_group"`    //炸大群 0-否 1-是
	AutoMarketGroup int64 `json:"auto_market_group"` //炒群 0-否 1-是
}
