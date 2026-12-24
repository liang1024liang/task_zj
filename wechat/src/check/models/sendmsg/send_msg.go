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

	go func() {
		//群发任务-慢打
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(10 * time.Minute)
		for {
			select {
			case t := <-ticker.C:
				val := GetStaticData("doNewSendMsg")
				if val != "" {
					//正在执行
					continue
				}
				go doNewSendMsg(t, "doNewSendMsg")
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
		if config.Status == 2 {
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
		if info.State == "background" && info.Phone != "" && (info.SupportBanAppealState == "" || info.SupportBanAppealState == "UNBANNED") {
			isSendMsg = true
		} else {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(4), "reason": info.State + "|" + info.SupportBanAppealState + "|" + info.Phone}, taskInfo.Uid)
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		//连续取两次数据都为空，直接更新任务失败
		target := cache.SpopDataPackList(taskInfo.Uid, config.DataPackId)
		if target == "" {
			target = cache.SpopDataPackList(taskInfo.Uid, config.DataPackId)
			if target == "" {
				if taskInfo.TaskId != "" {
					config.Status = 2
					cache.SetSendMsgTaskConfig(taskInfo.Uid, taskInfo.TaskId, config)
					sendmsg.UpSendMsgInfo(bson.M{"task_id": bson.ObjectIdHex(taskInfo.TaskId), "status": int64(2)}, bson.M{"status": int64(4), "reason": "粉丝数据不足"}, taskInfo.Uid)
					sendmsg.UpSendMsgTask(bson.M{"task_id": bson.ObjectIdHex(taskInfo.TaskId)}, bson.M{"status": int64(4), "reason": "粉丝数据不足"}, taskInfo.Uid)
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

// 群发任务-新增账号处理
func doNewSendMsg(t time.Time, lock string) {
	defer DelStaticData(lock)
	SetStaticData(lock, lock)
	userList := admin.GetListAdminUser(bson.M{}, -1)
	for _, user := range userList {
		uid := user.Id.Hex()
		configList := cache.GetAllSendMsgTaskConfig(uid)
		for _, config := range configList {
			if config.Uid == "" {
				continue
			}
			if config.IsClose == 1 {
				continue
			}
			if config.Status == 2 {
				continue
			}
			w := bson.M{}
			w["creator"] = uid
			w["state"] = "background"
			w["phone"] = bson.M{"$ne": ""}
			w["supportBanAppealState"] = bson.M{"$in": []string{"UNBANNED", ""}}
			if config.GroupId != "" && config.GroupId != "all" {
				w["group_id"] = config.GroupId
			}
			accList := device.GetListDeviceInfo(w, -1)
			for _, deviceInfo := range accList {

				taskConfig := cache.GetSendMsgTaskConfig(uid, config.TaskId)
				if taskConfig.IsClose == 1 {
					break
				}

				if taskConfig.Status == 2 {
					break
				}

				num := cache.GetDeviceSendMsgNum(deviceInfo.DeviceId)
				if num >= config.SendNum {
					continue
				}

				msgInfo := sendmsg.GetOneSendMsgInfo(bson.M{"task_id": config.TaskId, "deviceId": deviceInfo.DeviceId}, uid)
				if msgInfo.DeviceId != "" {
					//旧的设备
					if msgInfo.Status == 2 || msgInfo.Status == 3 || msgInfo.Status == 5 {
						continue
					}
					err := sendmsg.UpSendMsgInfo(bson.M{"task_id": config.TaskId, "deviceId": deviceInfo.DeviceId}, bson.M{"status": int64(2)}, uid)
					if err != nil {
						//添加执行任务缓存
						tmp := &cache.SendMsgTaskInfo{}
						tmp.Uid = uid
						tmp.TaskId = config.TaskId
						tmp.DeviceId = deviceInfo.DeviceId
						tmp.TaskInfoId = msgInfo.Id.Hex()
						tmp.NextTime = time.Now().Unix()
						cache.SetSendMsgTaskList(tmp)
					}

				} else {
					//新增设备
					tmp2 := &sendmsg.SendMsgInfo{}
					tmp2.Id = bson.NewObjectId()
					tmp2.TaskId = config.TaskId
					tmp2.DeviceId = deviceInfo.DeviceId
					tmp2.Status = 2
					tmp2.SendNum = config.SendNum
					sendmsg.AddSendMsgInfo(tmp2, uid)
					//添加执行任务缓存
					tmp := &cache.SendMsgTaskInfo{}
					tmp.Uid = uid
					tmp.TaskId = config.TaskId
					tmp.DeviceId = deviceInfo.DeviceId
					tmp.TaskInfoId = tmp2.Id.Hex()
					tmp.NextTime = time.Now().Unix()
					cache.SetSendMsgTaskList(tmp)
				}
			}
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
			config := cache.GetSendMsgTaskConfig(uid, sendTask.Id.Hex())
			if time.Now().Unix() >= sendTask.Itime+config.SendNum*config.IntervalTime*60+30*60 {
				config.Status = 2
				cache.SetSendMsgTaskConfig(uid, sendTask.Id.Hex(), config)
				sendmsg.UpSendMsgTask(bson.M{"_id": sendTask.Id}, bson.M{"status": int64(5)}, uid)
				sendmsg.UpSendMsgInfo(bson.M{"task_id": sendTask.Id.Hex(), "status": int64(2)}, bson.M{"status": int64(5)}, uid)
			}
		}
	}
	if isSetSendMsg {
		cache.SetSendMsgNum(0)
	}

}
