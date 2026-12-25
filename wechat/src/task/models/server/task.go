package server

import (
	"comm/event"
	"comm/redisDeal"
	"comm/redisKeys"
	"github.com/astaxie/beego/logs"
	"task/models/CallTask"
	"time"

	"github.com/json-iterator/go"
)

// 任务
func RunTask() { //发送任务的 池
	go func() {
		time.Sleep(2 * time.Second)
		ticker := time.NewTicker(1 * time.Second) //2秒取一次任务
		defer ticker.Stop()
		for {
			select {
			case t := <-ticker.C:
				go doMessageTaskResult(t) //处理消息发送结果
				go doSendmsg(t)           //处理私发
			}
		}
	}()
}

func doMessageTaskResult(t time.Time) {
	key := redisKeys.GetAllTaskMessageResultList()
	lkey := redisDeal.RedisDoLLen(key)
	if lkey == 0 { //没有任务
		return
	}
	num := 500
	for i := 0; i < num; i++ {
		time.Sleep(4 * time.Millisecond)
		str := redisDeal.RedisDoRpop(key)
		if str == "" {
			continue
		}
		data := &event.TaskInfo{}
		err := jsoniter.UnmarshalFromString(str, &data)
		if err != nil {
			continue
		}
		go CallTask.CallDataTask(data.Phone, data.TaskType, data.Data)
	}
}

// 处理私发任务
func doSendmsg(t time.Time) {
	key := redisKeys.GetAllTaskSendmsgList()
	lkey := redisDeal.RedisDoLLen(key)

	if lkey == 0 { //没有任务
		return
	}
	logs.Info("私发任务数量：", lkey)
	num := 10
	for i := 0; i < num; i++ {
		time.Sleep(4 * time.Millisecond)
		str := redisDeal.RedisDoRpop(key)
		if str == "" {
			continue
		}
		data := &event.TaskInfo{}
		err := jsoniter.UnmarshalFromString(str, &data)
		if err != nil {
			continue
		}
		go CallTask.CallUserOneTask(data.Phone, data.TaskType, data.Data)
	}
}
