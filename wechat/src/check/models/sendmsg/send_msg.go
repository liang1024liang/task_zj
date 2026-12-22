package sendmsg

import (
	"comm/event"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/admin"
	"selfComm/db/device"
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
	logs.Info("doSendMsg：", len(allTask))
	for _, taskInfo := range allTask {
		config := cache.GetSendMsgTaskConfig(taskInfo.Uid, taskInfo.TaskId)
		if config.IsClose == 1 {
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}
		if taskInfo.NextTime > time.Now().Unix() {
			continue
		}

		num := cache.GetSendMsgNum()
		if num >= 60 {
			continue
		}

		info := device.GetOneDeviceInfo(bson.M{"deviceId": taskInfo.DeviceId})
		isSendMsg := false
		if info.ModuleVersion >= "1.0.41" && info.Phone != "" && (info.SupportBanAppealState == "" || info.SupportBanAppealState == "UNBANNED") {
			isSendMsg = true
		} else {
			if info.ModuleVersion < "1.0.41" && info.ScreenState == "screen_on" {
				if taskInfo.TaskInfoId != "" {
					sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(4), "reason": "设备亮屏，不允许发送"}, taskInfo.Uid)
					cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
					continue
				}
			} else if info.ModuleVersion < "1.0.41" && info.ScreenState == "screen_off" {
				isSendMsg = true
			} else {
				sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(4), "reason": "该设备，暂不支持发送"}, taskInfo.Uid)
				cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
				continue
			}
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

		if isSendMsg {
			materialListStr, _ := jsoniter.MarshalToString(config.MaterialList)
			e := &event.TaskTypeSendMsgEventReq{
				DeviceId:          taskInfo.DeviceId,
				ModuleId:          info.ModuleId,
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
			cache.IncSendMsgNum(1)
		}
	}
}

// 检查任务是否完成
func checkTask(t time.Time) {
	userList := admin.GetListAdminUser(bson.M{}, -1)
	isSetSendMsg := true
	for _, user := range userList {
		uid := user.Id.Hex()
		sendTaskList := sendmsg.GetListSendMsgTask(bson.M{"status": int64(2)}, -1, uid)
		if len(sendTaskList) > 0 {
			isSetSendMsg = false
		}
		for _, sendTask := range sendTaskList {
			count := sendmsg.GetCountSendMsgInfo(bson.M{"task_id": sendTask.Id.Hex(), "status": int64(2)}, uid)
			if count == 0 {
				sendmsg.UpSendMsgTask(bson.M{"_id": sendTask.Id}, bson.M{"status": int64(5)}, uid)
			}
		}
	}
	if isSetSendMsg {
		cache.SetSendMsgNum(0)
	}

}
