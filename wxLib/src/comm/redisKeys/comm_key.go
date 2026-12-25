package redisKeys

import (
	"comm/comm"
	"fmt"
)

//ttl
const (
	TTL_DAY   = 24 * 3600
	TTL_WEEK  = 7 * 24 * 3600
	TTL_MONTH = 31 * 24 * 3600
)

//token 信息 永久存
func GetUserTokenInfo() string {
	return fmt.Sprintf("%s_h_comm_user_token_info", comm.GetMgoDBName())
}

//inc
func GetAdminIncInfo() string {
	return fmt.Sprintf("%s_h_comm_user_inc_info", comm.GetMgoDBName())
}

//菜单
func GetAdminMenuInfo() string {
	return fmt.Sprintf("%s_o_webface_all_admin_menu_key", comm.GetMgoDBName())
}

//角色
func GetAdminRoleInfo() string {
	return fmt.Sprintf("%s_h_webface_all_admin_role_key", comm.GetMgoDBName())
}

//缓存用户信息
func GetAdminUserInfo() string {
	return fmt.Sprintf("%s_h_webface_all_admin_user_key", comm.GetMgoDBName())
}

//任务列表
func GetAllTaskList() string {
	return fmt.Sprintf("%s_l_task_all_task_list_key", comm.GetMgoDBName())
}

//私发
func GetAllTaskSendmsgList() string {
	return fmt.Sprintf("%s_l_task_all_task_sendmsg_list_key", comm.GetMgoDBName())
}

//正在工作的列表
func GetDoTaskList() string {
	return fmt.Sprintf("%s_h_task_do_task_list_key", comm.GetMgoDBName())
}

//群发任务列表
func GetAllSendMsgTaskList() string {
	return fmt.Sprintf("%s_all_send_msg_task", comm.GetMgoDBName())
}

//群发任务配置
func GetSendMsgTaskConfig(uid string) string {
	return fmt.Sprintf("%s_send_msg_task_config", comm.GetUserMgoDBName(uid))
}

//缓存数据包内容
func GetDataPackListKey(uid, keyStr string) string {
	return fmt.Sprintf("%s_u_data_pack_list_key_1_%s", comm.GetUserMgoDBName(uid), keyStr)
}

//缓存数据包异常内容
func GetDataPackListErrKey(uid, keyStr string) string {
	return fmt.Sprintf("%s_u_data_pack_list_key_err_%s", comm.GetUserMgoDBName(uid), keyStr)
}


//缓存数据包内容-所有
func GetDataPackListKey2(uid, keyStr string) string {
	return fmt.Sprintf("%s_u_data_pack_list_key_2_%s", comm.GetUserMgoDBName(uid), keyStr)
}

//一个账号下数据内容去重
func GetAllDataPackListKey(uid string) string {
	return fmt.Sprintf("%s_u_data_pack_list_key_3", comm.GetUserMgoDBName(uid))
}

//获取任务状态
func GetScheduleKey(uid string) string {
	return fmt.Sprintf("%s_u_get_schedule_key", comm.GetUserMgoDBName(uid))
}


//发消消息明细
func GetSendMsgTaskInfoKey(taskId string) string {
	return fmt.Sprintf("%s_send_msg_task_info_key", comm.GetUserMgoDBName(taskId))
}
//acc_target对应的taskid
func GetAccTargetTaskIdKey() string {
	return fmt.Sprintf("%s_acc_target_task_id_key", comm.GetMgoDBName())
}

//计数
func GetSendMsgTaskCountKey() string {
	return fmt.Sprintf("%s_send_msg_task_count_key", comm.GetMgoDBName())
}

//计数
func GetSendMsgTaskInfoCountKey() string {
	return fmt.Sprintf("%s_send_msg_task_info_count_key", comm.GetMgoDBName())
}

//消息回调列表
func GetAllTaskMessageResultList() string {
	return fmt.Sprintf("%s_l_task_all_task_message_result_list_key", comm.GetMgoDBName())
}

func GetSendMsgNumKey() string {
	return fmt.Sprintf("%s_send_msg_num_key", comm.GetMgoDBName())
}

func GetDeviceSendMsgNumKey(deviceId string) string {
	return fmt.Sprintf("%s_device_send_msg_num_key", comm.GetUserMgoDBName(deviceId))
}

func GetTaskSendMsgNumKey() string {
	return fmt.Sprintf("%s_task_send_msg_num_key", comm.GetMgoDBName())
}

func GetTaskDeviceErrSendMsgNumKey(taskId string) string {
	return fmt.Sprintf("%s_task_device_err_send_msg_num_key", comm.GetUserMgoDBName(taskId))
}



