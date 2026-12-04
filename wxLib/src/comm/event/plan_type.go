package event

import (
	"comm/redisDeal"
	"comm/redisKeys"
	"time"
)

// 方案数据
type PlanTaskInfo struct {
	Uid          string
	PlanTaskId   string //方案任务id
	InviteLink   string //邀请链接
	TargetNum    int64  //目标进群人数
	PullNum      int64  //单次拉人数
	IntervalTime int64  //间隔时间
	//UpperLimit   int64    //拉人上限
	DatapackId string //数据包id
	//IsOutGroup   int64    //是否退群 1-是 2-否
	//UserIds      []string //操作的微信id
	Phones []string //操作的微信手机号
	Qid    string
}

// 添加任务 datas 必须是 task_event 文件里面的 结构体
func AddPlanTask(datas ...interface{}) {
	for _, data := range datas {
		key := redisKeys.GetAllPlanTaskList()
		redisDeal.RedisSendLpush(key, data)
		time.Sleep(2 * time.Millisecond)
	}
}
