package clear

import (
	"comm/redisDeal"
	"comm/redisKeys"
	"github.com/astaxie/beego/logs"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/admin"
	"selfComm/db/sendmsg"
	"selfComm/wxComm/cache"
	"strings"
	"time"
	"utils"
)

func TaskRun() {
	go func() {
		//clearData
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(10 * time.Second)
		//j := 0
		for {
			select {
			case t := <-ticker.C:
				//if j > 0 {
				//	continue
				//}
				//j++
				clearData(t)
				clearCacheData(t)
			}
		}
	}()
}

// clearData
func clearData(t time.Time) {
	sff := t.Unix() - utils.GetDayZero(t.Unix())
	if sff < 7*60*60 || sff > 7*60*60+60 {
		return
	}

	where := bson.M{}
	userList := admin.GetListAdminUser(where, -1)
	for _, userInfo := range userList {
		uid := userInfo.Id.Hex()
		//群发
		w8 := bson.M{}
		w8["itime"] = bson.M{"$lt": time.Now().Unix() - 60*60*24*2}
		task := sendmsg.GetListSendMsgTask(w8, -1, uid)
		for _, item := range task {
			cache.DelSendMsgRecordInfo(item.Id.Hex())
			cache.DelSendMsgTaskConfig(uid, item.Id.Hex())
			cache.DelTaskSendMsgNum(item.Id.Hex())
			cache.DelTaskDeviceErrSendMsgNum(item.Id.Hex())
		}
		sendmsg.DelSendMsgTask(w8, uid)
		sendmsg.DelSendMsgInfo(w8, uid)
	}
}

func clearCacheData(t time.Time) {
	sff := t.Unix() - utils.GetDayZero(t.Unix())
	if sff < 9*60*60 || sff > 9*60*60+60 {
		return
	}
	CacheDel15_1()
	CacheDel16()
	CacheDel17()
	CacheDel18()
	CacheDel19()
}

// 群发任务
func CacheDel15_1() {
	logs.Info("================开始处理缓存[群发任务]================")
	adminList := admin.GetListAdminUser(bson.M{}, -1)
	if len(adminList) <= 0 {
		return
	}
	taskMap := map[string]string{}
	for _, user := range adminList {
		taskList := sendmsg.GetListSendMsgTask(bson.M{}, -1, user.Id.Hex())
		for _, task := range taskList {
			taskMap[task.Id.Hex()] = task.Id.Hex()
		}
	}
	//if len(taskMap) <= 0 {
	//	return
	//}
	sendMsgTaskList := cache.GetSendMsgTaskList()
	for _, taskInfo := range sendMsgTaskList {
		if _, ok := taskMap[taskInfo.TaskId]; !ok {
			cache.DelSendMsgTaskList(taskInfo.TaskId)
		}
	}

	logs.Info("================完成处理缓存[群发任务]================")
}

// 群发任务明细
func CacheDel16() {
	logs.Info("================开始处理缓存[群发任务明细]================")
	adminList := admin.GetListAdminUser(bson.M{}, -1)
	if len(adminList) <= 0 {
		return
	}
	taskMap := map[string]string{}
	for _, user := range adminList {
		taskList := sendmsg.GetListSendMsgTask(bson.M{}, -1, user.Id.Hex())
		for _, task := range taskList {
			taskMap[task.Id.Hex()] = task.Id.Hex()
		}
	}

	list1 := redisDeal.RedisSendPattern(redisKeys.GetSendMsgTaskInfoKey("*"))
	for _, keyStr := range list1 {
		split := strings.Split(keyStr, "_")
		taskId := split[1]
		if _, ok := taskMap[taskId]; !ok {
			redisDeal.RedisSendDel(keyStr)
		}
	}
	logs.Info("================完成处理缓存[群发任务明细]================")
}

// acc_target 对应的TaskId
func CacheDel17() {
	logs.Info("================开始处理缓存[acc_target 对应的TaskId]================")
	adminList := admin.GetListAdminUser(bson.M{}, -1)
	if len(adminList) <= 0 {
		return
	}
	taskMap := map[string]string{}
	for _, user := range adminList {
		taskList := sendmsg.GetListSendMsgTask(bson.M{}, -1, user.Id.Hex())
		for _, task := range taskList {
			taskMap[task.Id.Hex()] = task.Id.Hex()
		}
	}
	all := redisDeal.RedisDoHGetAll(redisKeys.GetAccTargetTaskIdKey())
	for keyStr, taskIdStr := range all {
		split := strings.Split(taskIdStr, "_")
		for _, taskId := range split {
			if _, ok := taskMap[taskId]; !ok {
				redisDeal.RedisSendHDel(redisKeys.GetAccTargetTaskIdKey(), keyStr)
				logs.Info("开始删除=========>", keyStr)
			}
		}
	}
	logs.Info("================完成处理缓存[acc_target 对应的TaskId]================")
}

// 群发任务统计
func CacheDel18() {
	logs.Info("================开始处理缓存[群发任务统计]================")
	adminList := admin.GetListAdminUser(bson.M{}, -1)
	if len(adminList) <= 0 {
		return
	}
	taskMap := map[string]string{}
	for _, user := range adminList {
		taskList := sendmsg.GetListSendMsgTask(bson.M{}, -1, user.Id.Hex())
		for _, task := range taskList {
			taskMap[task.Id.Hex()] = task.Id.Hex()
		}
	}
	all := redisDeal.RedisDoHGetAll(redisKeys.GetSendMsgTaskCountKey())
	for keyStr, _ := range all {
		split := strings.Split(keyStr, "_")
		taskId := split[1]
		if _, ok := taskMap[taskId]; !ok {
			redisDeal.RedisSendHDel(redisKeys.GetSendMsgTaskCountKey(), keyStr)
			logs.Info("开始删除=========>", keyStr)
		}
	}
	logs.Info("================完成处理缓存[群发任务统计]================")
}

// 群发任务明细统计
func CacheDel19() {
	logs.Info("================开始处理缓存[群发任务明细统计]================")
	adminList := admin.GetListAdminUser(bson.M{}, -1)
	if len(adminList) <= 0 {
		return
	}
	taskMap := map[string]string{}
	for _, user := range adminList {
		taskList := sendmsg.GetListSendMsgTask(bson.M{}, -1, user.Id.Hex())
		for _, task := range taskList {
			taskMap[task.Id.Hex()] = task.Id.Hex()
		}
	}
	all := redisDeal.RedisDoHGetAll(redisKeys.GetSendMsgTaskInfoCountKey())
	for keyStr, _ := range all {
		split := strings.Split(keyStr, "_")
		taskId := split[1]
		if _, ok := taskMap[taskId]; !ok {
			redisDeal.RedisSendHDel(redisKeys.GetSendMsgTaskInfoCountKey(), keyStr)
			logs.Info("开始删除=========>", keyStr)
		}
	}
	logs.Info("================完成处理缓存[群发任务明细统计]================")
}
