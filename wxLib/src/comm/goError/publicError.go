package goError

import (
	"errors"
	"fmt"
)

var (
	Err_NoMysql     = errors.New("No Mysql DB")
	Err_NoRedis     = errors.New("No Redis")
	Err_NoApp       = errors.New("No App")
	Err_NoRedisTmpl = errors.New("NotRedisTmpl")
)

const (
	Http_check_ip_limit   = 601 //单个IP在30s内访问超过限制
	Http_check_uri_repeat = 602 //同一个uri重复范文
	Http_check_uri_sum    = 603 //uri checksum 失败
)

func NewError(format string, v ...interface{}) error {
	msg := fmt.Sprintf(format, v...)
	return errors.New(msg)
}

func NewGoError(n int32, format string) *ErrRsp {
	te := &ErrRsp{Ret: n}
	te.Msg = format
	return te
}

type ErrRsp struct {
	Ret int32  `json:"code"`
	Msg string `json:"msg"`
}

func GetErrorMsg(rsp ErrRsp) (int32, string) {
	return rsp.Ret, rsp.Msg
}

// error for conn
var (
	SuccRsp            = &ErrRsp{Ret: 0, Msg: "success"}
	WebSocketHeadError = &ErrRsp{400, "no net"}
	CheckLoginFailed   = &ErrRsp{401, "Re-login"}
	OpenidLoginFailed  = &ErrRsp{402, "Re-login"} //openid过期
	QueryError         = &ErrRsp{403, "No access allowed"}
)

var (
	GLOBAL_TOOMACH       = &ErrRsp{100000, "too mach"}
	GLOBAL_SYSTEMERROR   = &ErrRsp{100000, "sys err"}
	GLOBAL_INVALIDPARAM  = &ErrRsp{100002, "param err"}
	UserPwdErr           = &ErrRsp{100003, "用户不存在或密码错误"}
	UserDisableErr       = &ErrRsp{100004, "用户被禁用"}
	UserExitErr          = &ErrRsp{100005, "用户已存在"}
	MaterailGroupNameErr = &ErrRsp{100006, "分组名称不能为未分组"}
	DelIpGroupErr        = &ErrRsp{100007, "检测到当前分组下还存在IP，请先移动IP到其余的分组或者删除IP后再进行操作"}
	DelRoleErr           = &ErrRsp{100008, "admin或主管角色,不可删除"}
	UpRoleErr            = &ErrRsp{100009, "分组名称不能为admin或者主管"}
	DelDeviceGroupErr    = &ErrRsp{100010, "分组下存在账号，不允许删除"}
	DoUseStatusErr       = &ErrRsp{100011, "后台端口不足，请联系客服增加端口！"}
	DoLoginErr           = &ErrRsp{100012, "没有可登录的账号"}
	PullGroupNoAccountErr= &ErrRsp{100013, "拉群没有可用的账号"}
	TimeErr              = &ErrRsp{100014, "开始时间不能大于结束时间"}
	RecordLogErr         = &ErrRsp{100015, "暂无日志"}
	DoChatGroupErr       = &ErrRsp{100016, "修改失败,分组名称不能为默认值"}
	TranslateTextErr     = &ErrRsp{100017, "翻译失败"}
	ShareErr             = &ErrRsp{100018, "该工单分享链接已关闭或已到期，请联系对应的工单创建者。"}
	SharePwdErr          = &ErrRsp{100019, "密码错误"}
	DoCreateWorkTaskErr1 = &ErrRsp{100020, "工单历史中存在账号计数工单!!!"}
	DoCreateWorkTaskErr2 = &ErrRsp{100021, "工单历史中存在席位计数工单!!!"}
	DoPullGroupErr       = &ErrRsp{100022, "拉群分组和营销分组不可以是同一个分组"}
	SendMsgErr           = &ErrRsp{100023, "最小间隔时间不能小于60秒"}
	SendMsgErr2          = &ErrRsp{100024, "最小间隔时间不能小于最大间隔时间"}
	DoPullFanErr         = &ErrRsp{100025, "拉粉分组不能为空"}
	PullFanErr           = &ErrRsp{100026, "拉粉分组的数量应该比拉群分组的多"}
	PullFanNoAccountErr  = &ErrRsp{100027, "拉粉没有可用的账号"}
	AdNoAccountErr       = &ErrRsp{100028, "营销没有可用的账号"}
	NoAccountErr         = &ErrRsp{100029, "没有可用的账号"}
)

var globalErrMap = map[int32]string{
	400: "no net",
}
var (
	FILE_NOT_FOUND = &ErrRsp{50001, "文件未找到"}
)

var (
	DATABASE_READ_ERROR   = &ErrRsp{40001, "DATABASE_READ_ERROR"}
	DATABASE_INSERT_ERROR = &ErrRsp{40002, "DATABASE_INSERT_ERROR"}
	DATABASE_UPDATE_ERROR = &ErrRsp{40003, "DATABASE_UPDATE_ERROR"}
)
