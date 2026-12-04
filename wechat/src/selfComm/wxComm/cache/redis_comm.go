package cache

import (
	"comm/redisDeal"
	"comm/redisKeys"
	jsoniter "github.com/json-iterator/go"
	"strings"
)

// ======================================================================================================================

// 缓存数据包内容
func ScardDataPackListCount(uid, dataPackId string) int64 {
	return redisDeal.RedisDoScard(redisKeys.GetDataPackListKey(uid, dataPackId))
}

func SpopDataPackList(uid, dataPackId string) string {
	return redisDeal.RedisDoSpop(redisKeys.GetDataPackListKey(uid, dataPackId))
}

func SaddDataPackList(uid, dataPackId, target string) {
	redisDeal.RedisSendSadd(redisKeys.GetDataPackListKey(uid, dataPackId), target)
}

func DelDataPackList(uid, dataPackId string) {
	redisDeal.RedisSendDel(redisKeys.GetDataPackListKey(uid, dataPackId))
}

func SmembersDataPackList(uid, dataPackId string) []string {
	return redisDeal.RedisSmembers(redisKeys.GetDataPackListKey(uid, dataPackId))
}

func SaddListDataPackList(uid, dataPackId string, args []interface{}) {
	redisDeal.RedisSendSaddList(redisKeys.GetDataPackListKey(uid, dataPackId), args...)
}

// ======================================================================================================================
// 缓存数据包异常内容
func ScardDataPackListErrCount(uid, dataPackId string) int64 {
	return redisDeal.RedisDoScard(redisKeys.GetDataPackListErrKey(uid, dataPackId))
}

func SpopDataPackListErr(uid, dataPackId string) string {
	return redisDeal.RedisDoSpop(redisKeys.GetDataPackListErrKey(uid, dataPackId))
}

func SaddDataPackListErr(uid, dataPackId, target string) {
	redisDeal.RedisSendSadd(redisKeys.GetDataPackListErrKey(uid, dataPackId), target)
}
func SaddListDataPackListErr(uid, dataPackId string, args []interface{}) {
	redisDeal.RedisSendSaddList(redisKeys.GetDataPackListErrKey(uid, dataPackId), args...)
}

func DelDataPackListErr(uid, dataPackId string) {
	redisDeal.RedisSendDel(redisKeys.GetDataPackListErrKey(uid, dataPackId))
}

func SmembersDataPackListErr(uid, dataPackId string) []string {
	return redisDeal.RedisSmembers(redisKeys.GetDataPackListErrKey(uid, dataPackId))
}

// ======================================================================================================================
// 缓存数据包内容-所有
func SmembersDataPackList2(uid, dataPackId string) []string {
	return redisDeal.RedisSmembers(redisKeys.GetDataPackListKey2(uid, dataPackId))
}
func DelDataPackList2(uid, dataPackId string) {
	redisDeal.RedisSendDel(redisKeys.GetDataPackListKey2(uid, dataPackId))
}

func SaddListDataPackList2(uid, dataPackId string, args []interface{}) {
	redisDeal.RedisSendSaddList(redisKeys.GetDataPackListKey2(uid, dataPackId), args...)
}
func ScardDataPackListCount2(uid, dataPackId string) int64 {
	return redisDeal.RedisDoScard(redisKeys.GetDataPackListKey2(uid, dataPackId))
}

// ======================================================================================================================
// 一个账号下数据内容去重
func SremListAllDataPackList(uid string, args []interface{}) {
	redisDeal.RedisSremList(redisKeys.GetAllDataPackListKey(uid), args...)
}

func MemberListAllDataPackList(uid, phone string) int64 {
	return redisDeal.RedisDoSisMember(redisKeys.GetAllDataPackListKey(uid), phone)
}

func SaddListAllDataPackList(uid string, args []interface{}) {
	redisDeal.RedisSendSaddList(redisKeys.GetAllDataPackListKey(uid), args...)
}

func GetAllDataPackList(uid string) []string {
	return redisDeal.RedisSmembers(redisKeys.GetAllDataPackListKey(uid))
}

// 群发任务
func SetSendMsgTaskList(tmp *SendMsgTaskInfo) {
	redisDeal.RedisDoHSet(redisKeys.GetAllSendMsgTaskList(), tmp.TaskId, tmp)
}

// 群发任务
func GetSendMsgTaskList() []*SendMsgTaskInfo {
	tmpList := []*SendMsgTaskInfo{}
	allTask := redisDeal.RedisDoHGetAll(redisKeys.GetAllSendMsgTaskList())
	for _, v := range allTask {
		tmp := &SendMsgTaskInfo{}
		jsoniter.UnmarshalFromString(v, &tmp)
		tmpList = append(tmpList, tmp)
	}
	return tmpList
}

func GetSendMsgTaskInfo(taskId string) *SendMsgTaskInfo {
	tmp := &SendMsgTaskInfo{}
	v := redisDeal.RedisDoHGetSrt(redisKeys.GetAllSendMsgTaskList(), taskId)
	jsoniter.UnmarshalFromString(v, &tmp)
	return tmp
}

// 群发任务详情
func DelSendMsgTaskList(taskId string) {
	redisDeal.RedisSendHDel(redisKeys.GetAllSendMsgTaskList(), taskId)
}

// =================================================
// 群发任务明细
func SetSendMsgRecord(tmp *SendMsgRecord) {
	key := redisKeys.GetSendMsgTaskInfoKey(tmp.TaskId)
	redisDeal.RedisDoHSet(key, tmp.RecordId, tmp)
	redisDeal.RedisSendTtl(key, 2*60*60)
}

func GetSendMsgRecord(taskId string) []*SendMsgRecord {
	tmpList := []*SendMsgRecord{}
	allTask := redisDeal.RedisDoHGetAll(redisKeys.GetSendMsgTaskInfoKey(taskId))
	for _, v := range allTask {
		tmp := &SendMsgRecord{}
		jsoniter.UnmarshalFromString(v, &tmp)
		tmpList = append(tmpList, tmp)
	}
	return tmpList
}

func GetSendMsgRecordInfo(taskId, recordId string) *SendMsgRecord {
	tmp := &SendMsgRecord{}
	v := redisDeal.RedisDoHGetSrt(redisKeys.GetSendMsgTaskInfoKey(taskId), recordId)
	jsoniter.UnmarshalFromString(v, &tmp)
	return tmp
}

func DelSendMsgRecordInfo(taskId string) {
	redisDeal.RedisSendDel(redisKeys.GetSendMsgTaskInfoKey(taskId))
}

// =================================================
// acc_target 对应的TaskId
func SetAccTargetTaskId(recordId, taskId string) {
	nTaskId := ""
	v := redisDeal.RedisDoHGetSrt(redisKeys.GetAccTargetTaskIdKey(), recordId)
	if v == "" {
		nTaskId = taskId
		redisDeal.RedisSendHSet(redisKeys.GetAccTargetTaskIdKey(), recordId, nTaskId, 60*60)
	} else {
		if !strings.Contains(v, taskId) {
			nTaskId = v + "_" + taskId
			redisDeal.RedisSendHSet(redisKeys.GetAccTargetTaskIdKey(), recordId, nTaskId, 60*60)
		}
	}
}

func GetSetAccTargetTaskIdInfo(recordId string) []string {
	ret := []string{}
	v := redisDeal.RedisDoHGetSrt(redisKeys.GetAccTargetTaskIdKey(), recordId)
	m := map[string]string{}
	if v != "" {
		split := strings.Split(v, "_")
		for _, s := range split {
			if _, ok := m[s]; ok {
				//存在
				continue
			} else {
				//不存在
				m[s] = s
				ret = append(ret, s)
			}
		}
	}
	return ret
}

// ================================================================
// 群发任务统计
const (
	SuccessNum    = "SuccessNum"    //已完成
	ReadNum       = "ReadNum"       //已读数量
	ReplyNum      = "ReplyNum"      //已回复数量
	ReceiveMsgNum = "ReceiveMsgNum" //接收消息总数
	ArrivedNum    = "ArrivedNum"    //已送达
)

func IncSendMsgTaskCount(countType, taskId string, num int64) {
	redisDeal.RedisDoHincrby(redisKeys.GetSendMsgTaskCountKey(), countType+"_"+taskId, num)
}

func GetSendMsgTaskCount(countType, taskId string) int64 {
	getInt := redisDeal.RedisDoHGetInt(redisKeys.GetSendMsgTaskCountKey(), countType+"_"+taskId)
	return getInt
}

// ================================================================
// 群发任务明细统计
func IncSendMsgTaskInfoCount(countType, taskId, account string, num int64) int64 {
	hincrby, _ := redisDeal.RedisDoHincrby(redisKeys.GetSendMsgTaskInfoCountKey(), countType+"_"+taskId+"_"+account, num)
	return hincrby
}

func GetSendMsgTaskInfoCount(countType, taskId, account string) int64 {
	getInt := redisDeal.RedisDoHGetInt(redisKeys.GetSendMsgTaskInfoCountKey(), countType+"_"+taskId+"_"+account)
	return getInt
}

// ======================================================================================================================
// 正在工作中的任务列表
func SetDoTask(key2 string, data interface{}) {
	//redisDeal.RedisSendHSet(redisKeys.GetDoTaskList(), key2, data, 60*60*24*3)
}

func DelDoTask(key2 string) {
	//redisDeal.RedisSendHDel(redisKeys.GetDoTaskList(), key2)
}

// ======================================================================================================================
// 获取任务状态
func SetSchedule(uid, key2 string, data string) {
	redisDeal.RedisSendHSet(redisKeys.GetScheduleKey(uid), key2, data, 60*5)
}

func GetSchedule(uid, key2 string) string {
	return redisDeal.RedisDoHGetSrt(redisKeys.GetScheduleKey(uid), key2)
}
