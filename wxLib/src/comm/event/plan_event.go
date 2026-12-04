package event

import (
	"comm/comm"
	"errors"
	"fmt"
	"natsRpc"
)

// webface 事件
const (
	CheckAddPlanWxidTaskEvent    = "CheckAddPlanWxidTaskEvent"    //添加一个微信方案执行
	WebFaceUpPlanStepStatusEvent = "WebFaceUpPlanStepStatusEvent" //修改方案步骤状态

)

// 获取方案的puid
func GetPlanPuid(plan_task_id, wxid, phone string) string {
	return fmt.Sprintf("%s|%s|%s", plan_task_id, wxid, phone)
}

// 获取方案的uuid
func GetPlanUuid(plan_task_id, phone string) string {
	return fmt.Sprintf("%s|%s", plan_task_id, phone)
}

// 启动一个微信
type CheckAddPlanWxidTaskEventReq struct {
	PlanTaskId   string //方案任务id
	Phone        string
	PlanTaskInfo PlanTaskInfo
	TaskInfo
}

// 发送
func (e *CheckAddPlanWxidTaskEventReq) Call() error {
	ret, err := natsRpc.NrpcCall(comm.ServerTask, -1, CheckAddPlanWxidTaskEvent, e)
	if err != nil {
		return err
	}
	if ret == nil || ret.ErrNo != 0 {
		return errors.New("请求无正确返回")
	}
	return nil

}

// ================================================================
// 方案
type PlanWxidChanStruct struct {
	Uuid   string
	TaskId string
	Status int64 //状态
}

func (e *PlanWxidChanStruct) Call() error {
	if e.Uuid == "" {
		return errors.New("执行错误")
	}
	ret, err := natsRpc.NrpcCall(comm.ServerTask, -1, e.Uuid, e)
	if err != nil {
		return err
	}
	if ret == nil || ret.ErrNo != 0 {
		return errors.New("请求无正确返回")
	}
	return nil

}
