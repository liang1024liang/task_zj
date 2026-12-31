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
	"utils"
)

func TaskRun() {

	go func() {
		//生成群发任务
		time.Sleep(2 * time.Second)
		var ticker = time.NewTicker(5 * time.Minute)
		for {
			select {
			case t := <-ticker.C:
				val := GetStaticData("createSendMsgTask")
				if val != "" {
					//正在执行
					continue
				}
				go createSendMsgTask(t, "createSendMsgTask")
			}
		}
	}()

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

// 生成群发任务
func createSendMsgTask(t time.Time, lock string) {
	defer DelStaticData(lock)
	SetStaticData(lock, lock)

	where := bson.M{}
	userList := admin.GetListAdminUser(where, -1)
	for _, userInfo := range userList {
		uid := userInfo.Id.Hex()
		taskConfigs := cache.GetAllSendMsgTaskConfig(uid)
		for _, taskConfig := range taskConfigs {
			if taskConfig.IsClose == 1 {
				continue
			}
			if taskConfig.Status == 2 {
				continue
			}
			w := bson.M{}
			w["task_id"] = taskConfig.TaskId
			w["sucess_num"] = bson.M{"$lt": taskConfig.SendNum}
			w["send_status"] = int64(2)
			w["status"] = int64(2)
			w["execution_time"] = bson.M{"$lte": time.Now().Unix() - taskConfig.IntervalTime*60}
			w["task_err_num"] = bson.M{"$lte": taskConfig.SendNum}
			infos := sendmsg.GetListSendMsgInfo(w, -1, uid)
			if len(infos) <= 0 {
				continue
			}
			logs.Info("createSendMsgTask：", len(infos))
			for _, info := range infos {
				config := cache.GetSendMsgTaskConfig(uid, taskConfig.TaskId)
				if config.IsClose == 1 {
					break
				}
				if config.Status == 2 {
					break
				}
				num := cache.GetDeviceSendMsgNum(info.DeviceId, info.Phone)
				if num >= config.SendNum {
					sendmsg.UpSendMsgInfo(bson.M{"_id": info.Id}, bson.M{"status": int64(5), "send_status": int64(2), "reason": "此账号的今日发送条数已满" + utils.IntToStr(num)}, uid)
					continue
				}

				deviceInfo := device.GetOneDeviceInfo(bson.M{"deviceId": info.DeviceId, "phone": info.Phone})
				if deviceInfo.State == "background" && info.Phone != "" && (deviceInfo.SupportBanAppealState == "" || deviceInfo.SupportBanAppealState == "UNBANNED") {
					//添加执行任务缓存
					tmp := &cache.SendMsgTaskInfo{}
					tmp.Uid = uid
					tmp.TaskId = config.TaskId
					tmp.DeviceId = info.DeviceId
					tmp.Phone = info.Phone
					tmp.TaskInfoId = info.Id.Hex()
					tmp.NextTime = time.Now().Unix()
					cache.SetSendMsgTaskList(tmp)
				} else {
					sendmsg.UpSendMsgInfo(bson.M{"_id": info.Id}, bson.M{"status": int64(4), "send_status": int64(2), "reason": "账号不可用"}, uid)
					continue
				}

			}
		}
	}
}

// 群发任务-默认模式
func doSendMsg(t time.Time, lock string) {
	defer DelStaticData(lock)
	SetStaticData(lock, lock)
	allTask := cache.GetSendMsgTaskList()
	if len(allTask) <= 0 {
		return
	}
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

		num := cache.GetDeviceSendMsgNum(taskInfo.DeviceId, taskInfo.Phone)
		if num >= config.SendNum {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(5), "send_status": int64(2), "reason": "此账号的今日发送条数已满"}, taskInfo.Uid)
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		msgInfo := sendmsg.GetByIdSendMsgInfo(taskInfo.TaskInfoId, taskInfo.Uid)
		if msgInfo.Status == 5 {
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}
		if msgInfo.TaskErrNum >= config.SendNum {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(5), "send_status": int64(2), "reason": "此账号的发送错误次数以达到发送条数"}, taskInfo.Uid)
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		info := device.GetOneDeviceInfo(bson.M{"deviceId": taskInfo.DeviceId, "phone": taskInfo.Phone})
		isSendMsg := false
		if info.State == "background" && info.Phone != "" && (info.SupportBanAppealState == "" || info.SupportBanAppealState == "UNBANNED") {
			isSendMsg = true
		} else {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(4), "send_status": int64(2), "reason": "设备不可用"}, taskInfo.Uid)
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		//连续取两次数据都为空，直接更新任务失败
		target := cache.SpopDataPackList(taskInfo.Uid, config.DataPackId)
		if target == "" {
			target = cache.SpopDataPackList(taskInfo.Uid, config.DataPackId)
			if target == "" {
				if taskInfo.TaskId != "" {
					sendmsg.UpSendMsgInfo(bson.M{"task_id": taskInfo.TaskId, "status": int64(2)}, bson.M{"status": int64(5), "send_status": int64(2), "reason": "粉丝数据不足"}, taskInfo.Uid)
					cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
					cache.DelTaskDeviceErrSendMsgNum(taskInfo.TaskId)
					continue
				}
			}
		}

		if isSendMsg {
			materialListStr, _ := jsoniter.MarshalToString(config.MaterialList)
			e := &event.TaskTypeSendMsgEventReq{
				DeviceId:          taskInfo.DeviceId,
				PhoneId:           taskInfo.Phone,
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
		}
	}
}

// 检查任务是否完成
func checkTask(t time.Time) {
	userList := admin.GetListAdminUser(bson.M{}, -1)
	for _, user := range userList {
		uid := user.Id.Hex()
		sendTaskList := sendmsg.GetListSendMsgTask(bson.M{"status": int64(2)}, -1, uid)
		for _, sendTask := range sendTaskList {
			config := cache.GetSendMsgTaskConfig(uid, sendTask.Id.Hex())
			if time.Now().Unix() >= sendTask.Itime+(config.SendNum+1)*config.IntervalTime*60 {
				config.Status = 2
				cache.SetSendMsgTaskConfig(uid, sendTask.Id.Hex(), config)
				sendmsg.UpSendMsgInfo(bson.M{"task_id": sendTask.Id.Hex(), "status": int64(2)}, bson.M{"status": int64(5)}, uid)
				sendmsg.UpSendMsgTask(bson.M{"_id": sendTask.Id}, bson.M{"status": int64(5)}, uid)
			}

			count := sendmsg.GetCountSendMsgInfo(bson.M{"task_id": sendTask.Id.Hex(), "status": int64(2)}, uid)
			if count == 0 {
				config := cache.GetSendMsgTaskConfig(uid, sendTask.Id.Hex())
				config.Status = 2
				cache.SetSendMsgTaskConfig(uid, sendTask.Id.Hex(), config)
				sendmsg.UpSendMsgTask(bson.M{"_id": sendTask.Id}, bson.M{"status": int64(5)}, uid)
			}
		}
	}
}
