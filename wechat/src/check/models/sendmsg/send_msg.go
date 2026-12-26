package sendmsg

import (
	"comm/event"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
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

		if taskInfo.NextTime > time.Now().Unix() {
			continue
		}

		num := cache.GetDeviceSendMsgNum(taskInfo.DeviceId, taskInfo.Phone)
		if num >= config.SendNum {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(5), "reason": "此账号的今日发送条数已满"}, taskInfo.Uid)
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		msgInfo := sendmsg.GetByIdSendMsgInfo(taskInfo.TaskInfoId, taskInfo.Uid)
		/*if msgInfo.ExecutionNum >= config.SendNum {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(5), "reason": ""}, taskInfo.Uid)
			continue
		}*/

		if msgInfo.Status == 5 {
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		if msgInfo.TaskErrNum >= config.SendNum {
			sendmsg.UpSendMsgInfo(bson.M{"_id": bson.ObjectIdHex(taskInfo.TaskInfoId)}, bson.M{"status": int64(5), "reason": "此账号的发送错误次数以达到发送条数"}, taskInfo.Uid)
			cache.DelSendMsgTaskList(taskInfo.TaskInfoId)
			continue
		}

		info := device.GetOneDeviceInfo(bson.M{"deviceId": taskInfo.DeviceId, "phone": taskInfo.Phone})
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
					sendmsg.UpSendMsgInfo(bson.M{"task_id": bson.ObjectIdHex(taskInfo.TaskId), "status": int64(2)}, bson.M{"status": int64(5), "reason": "粉丝数据不足"}, taskInfo.Uid)
					sendmsg.UpSendMsgTask(bson.M{"task_id": bson.ObjectIdHex(taskInfo.TaskId)}, bson.M{"status": int64(5), "reason": "粉丝数据不足"}, taskInfo.Uid)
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
