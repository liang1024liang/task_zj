package ent

import (
	"comm/comm"
	"comm/event"
	"fmt"
	"natsRpc"
	"proxy/ent/api"
	"proxy/ent/task"
)

// 任务请求需要对应回复
func InitTaskEvent(os string, ver int) error {
	err := error(nil)

	//发送消息
	err = DllHanderNrpc(os, ver, event.TaskTypeSendMsgEvent, task.TaskTypeSendMsgEventHandler)
	if err != nil {
		return err
	}

	return err
}

// api接口
func InitApiHandler(os string, ver int) error {
	err := error(nil)
	//消息发送
	err = DllHanderNrpc(os, ver, "MessageSend", api.MessageSendHandler)
	if err != nil {
		return err
	}

	return err
}

func DllHanderNrpc(os string, ver int, cmd string, handler func(*natsRpc.NatsMsg) int32) error {
	if err := natsRpc.HandlerNrpcByName(comm.ServerWechatDll, cmd, handler); err != nil {
		return err
	}
	bRe := false
	if os != "" {
		cmd = "os_" + cmd
		bRe = true
	}
	if ver > 0 {
		cmd = fmt.Sprintf("%s_%d", cmd, ver)
		bRe = true
	}

	if bRe {
		return natsRpc.HandlerNrpcByName(comm.ServerWechatDll, cmd, handler)
	}
	return nil
}
