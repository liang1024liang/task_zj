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
		if taskInfo.IsClose == 1 {
			cache.DelSendMsgTaskList(taskInfo.TaskId)
			continue
		}

		if taskInfo.SendType != 1 {
			continue
		}
		if taskInfo.Status != 2 {
			continue
		}
		if taskInfo.NextTime > time.Now().Unix() {
			continue
		}
		if taskInfo.Step > taskInfo.SendNum {
			continue
		}
		num := cache.ScardDataPackListCount(taskInfo.Uid, taskInfo.DataPackId)
		if num == 0 {
			//没有数据了
			err := sendmsg.UpSendMsgInfo(bson.M{"task_id": taskInfo.TaskId, "status": int64(2)}, bson.M{"status": int64(4), "reason": "粉丝数据不足"}, taskInfo.Uid)
			if err == nil {
				cache.DelSendMsgTaskList(taskInfo.TaskId)
			}
			continue
		}
		accList := sendmsg.GetListSendMsgInfo(bson.M{"task_id": taskInfo.TaskId, "status": int64(2)}, -1, taskInfo.Uid)
		for _, accInfo := range accList {
			//判断账号离线
			/*aStatus := cache.GetAccountStatus(taskInfo.Uid, accInfo.Account)
			if aStatus == 1 {
				//离线
				sendmsg.UpSendMsgInfo(bson.M{"_id": accInfo.Id}, bson.M{"status": int64(4), "reason": "终端不在线"}, taskInfo.Uid)
				continue
			}*/
			materialListStr, _ := jsoniter.MarshalToString(taskInfo.MaterialList)
			e := &event.TaskTypeSendMsgEventReq{
				Account:           accInfo.Account,
				Uid:               accInfo.Creator,
				SendMsgTaskId:     accInfo.TaskId,
				DataPackId:        taskInfo.DataPackId,
				IsUp:              true,
				SendMsgTaskInfoId: accInfo.Id.Hex(),
				MaterialListStr:   materialListStr,
				SendNum:           taskInfo.SendNum,
				IsAddFriend:       taskInfo.IsAddFriend,
			}
			event.AddSendmsgTask(event.TaskTypeUserSendMsg, accInfo.Account, e)
		}
		taskInfo.Step = taskInfo.Step + 1
		taskInfo.NextTime = taskInfo.NextTime + taskInfo.MinTime
		cache.SetSendMsgTaskList(taskInfo)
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
