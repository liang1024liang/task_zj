package sendmsg

import (
	"comm/event"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/sendmsg"
	"selfComm/wxComm/cache"
	"time"
)

func TaskRun() {
	go func() {
		//群发任务-慢打
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(5 * time.Second)
		for {
			select {
			case t := <-ticker.C:
				val := GetStaticData("doSendMsg")
				if val != "" {
					//正在执行
					continue
				}
				go doSendMsg(t, "doSendMsg")
			}
		}
	}()

	//检查任务是否完成
	go func() {
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(2 * time.Minute)
		for {
			select {
			case t := <-ticker.C:
				go checkTask(t)
			}
		}
	}()
}

// 群发任务-默认模式
func doSendMsg(t time.Time, lock string) {
	defer DelStaticData(lock)
	SetStaticData(lock, lock)
	allTask := cache.GetSendMsgTaskList()
	for _, taskInfo := range allTask {
		config := cache.GetSendMsgTaskConfig(taskInfo.Uid, taskInfo.TaskId)
		if config.IsClose == 1 {
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}
		if taskInfo.NextTime > time.Now().Unix() {
			continue
		}
		//连续取两次数据都为空，直接更新任务失败
		target := cache.SpopDataPackList(taskInfo.Uid, config.DataPackId)
		if target == "" {
			target = cache.SpopDataPackList(taskInfo.Uid, config.DataPackId)
			if target == "" {
				if taskInfo.TaskInfoId != "" {
					sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(4), "reason": "粉丝数据不足"}, taskInfo.Uid)
					cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
					continue
				}
			}
		}

		materialListStr, _ := jsoniter.MarshalToString(config.MaterialList)
		e := &event.TaskTypeSendMsgEventReq{
			DeviceId:          taskInfo.DeviceId,
			Uid:               taskInfo.Uid,
			SendMsgTaskId:     taskInfo.TaskId,
			Target:            target,
			SendMsgTaskInfoId: taskInfo.TaskInfoId,
			MaterialListStr:   materialListStr,
			SendNum:           config.SendNum,
			DataPackId:        config.DataPackId,
			IsFirstSend:       true,
		}
		event.AddSendmsgTask(event.TaskTypeUserSendMsg, taskInfo.DeviceId, e)
		cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
	}
}

// 检查任务是否完成
func checkTask(t time.Time) {
	allTask := cache.GetSendMsgTaskList()
	for _, taskInfo := range allTask {
		count := sendmsg.GetCountSendMsgInfo(bson.M{"task_id": taskInfo.TaskId, "status": int64(2)}, taskInfo.Uid)
		if count == 0 {
			if taskInfo.TaskId != "" {
				sendmsg.UpSendMsgTask(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskId)}, bson.M{"status": int64(5)}, taskInfo.Uid)
				cache.DelSendMsgTaskList(taskInfo.TaskId)
			}
		}
	}
}
