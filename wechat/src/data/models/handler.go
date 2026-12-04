package models

import (
	"comm/event"
	"data/models/task"
	"natsRpc"
)

// task事件
func InitTaskHandler() error {

	//消息发送
	err := natsRpc.HandlerNrpc(event.TaskTypeSendMsgEventBack, task.TaskTypeSendMsgEventBackHandler)
	if err != nil {
		return err
	}

	//处理消息发送结果
	err = natsRpc.HandlerNrpc(event.AccountMessageResultEvent, task.AccountMessageResultEventHandler)
	if err != nil {
		return err
	}

	//处理已读和已回复消息回调
	err = natsRpc.HandlerNrpc(event.AccountMessageCallBackEvent, task.AccountMessageCallBackEventHandler)
	if err != nil {
		return err
	}

	return err
}
