package sendmsg

import (
	"comm/comm"
	"comm/cos"
	"comm/goError"
	"comm/mgoDeal"
	"comm/tableName"
	"fmt"
	"github.com/astaxie/beego"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"io/ioutil"
	"os"
	"selfComm/db/dataPack"
	"selfComm/db/device"
	"selfComm/db/sendmsg"
	"selfComm/wxComm"
	"selfComm/wxComm/cache"
	"strconv"
	"time"
	"utils"
	info "webface/webstru"
)

// 群发
type SendMsgServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *SendMsgServer) getUid() string {
	return this.Sess.Uid
}

// 群发任务-添加
func (this *SendMsgServer) AddSendMsgTask(req *info.AddSendMsgTaskReq, rsp *info.NullRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	if req.Name == "" {
		return nil
	}
	w := bson.M{}
	w["creator"] = uid
	w["state"] = "background"
	w["phone"] = bson.M{"$ne": ""}
	w["supportBanAppealState"] = bson.M{"$in": []string{"UNBANNED", ""}}
	if req.GroupId != "" && req.GroupId != "all" {
		w["group_id"] = req.GroupId
	}
	accList := device.GetListDeviceInfo(w, -1)
	if len(accList) <= 0 {
		return goError.NoAccountErr
	}
	//新增群发任务
	tmp1 := &sendmsg.SendMsgTask{}
	tmp1.Id = bson.NewObjectId()
	tmp1.Name = req.Name
	tmp1.AccountNum = int64(len(accList))
	tmp1.OnlineNum = int64(len(accList))
	tmp1.Status = 2
	tmp1.DataPackId = req.DataPackId
	tmp1.SendNum = req.SendNum * tmp1.AccountNum
	tmp1.ConfigStr = req.ConfigStr
	tmp1.GroupId = req.GroupId
	toString, _ := jsoniter.MarshalToString(req.MaterialList)
	tmp1.MaterialListStr = toString
	sendmsg.AddSendMsgTask(tmp1, uid)
	taskId := tmp1.Id.Hex()
	//添加群发详情
	for _, deviceInfo := range accList {
		tmp2 := &sendmsg.SendMsgInfo{}
		tmp2.Id = bson.NewObjectId()
		tmp2.TaskId = taskId
		tmp2.DeviceId = deviceInfo.DeviceId
		tmp2.Phone = deviceInfo.Phone
		tmp2.Status = 2
		tmp2.SendNum = req.SendNum
		tmp2.SendStatus = 1
		tmp2.AccountType = 1
		err := sendmsg.AddSendMsgInfo(tmp2, uid)
		if err == nil {
			//添加执行任务缓存
			tmp := &cache.SendMsgTaskInfo{}
			tmp.Uid = uid
			tmp.TaskId = taskId
			tmp.DeviceId = deviceInfo.DeviceId
			tmp.Phone = deviceInfo.Phone
			tmp.TaskInfoId = tmp2.Id.Hex()
			tmp.NextTime = time.Now().Unix()
			cache.SetSendMsgTaskList(tmp)
		}
	}

	cacheTmp := &cache.SendMsgTaskConfig{}
	cacheTmp.TaskId = taskId
	cacheTmp.DataPackId = req.DataPackId
	cacheTmp.GroupId = req.GroupId
	cacheTmp.SendNum = req.SendNum
	cacheTmp.SendSumNum = req.SendNum * tmp1.AccountNum
	cacheTmp.IntervalTime = req.IntervalTime
	cacheTmp.Uid = uid
	cacheTmp.Status = 1
	for _, material := range req.MaterialList {
		ma := cache.Material{
			MaterialId: material.MaterialId,
			Content:    material.Content,
			Type:       material.Type,
			Remark:     material.Remark,
		}
		cacheTmp.MaterialList = append(cacheTmp.MaterialList, ma)
	}
	cache.SetSendMsgTaskConfig(uid, tmp1.Id.Hex(), cacheTmp)

	return nil
}

// 群发任务-列表
func (this *SendMsgServer) GetSendMsgTaskList(req *info.GetSendMsgTaskListReq, rsp *info.GetSendMsgTaskListRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	where := bson.M{}
	if req.Name != "" {
		where["name"] = req.Name
	}
	if req.Status > 0 {
		where["status"] = req.Status
	}
	rsp.List = []*info.GetSendMsgTaskListInfo{}
	rsp.Total, _ = mgoDeal.QueryMongoCount(db, tb, where)
	if rsp.Total == 0 {
		return nil
	}
	start := (req.Page - 1) * req.Limit
	all, err := mgoDeal.RealQueryMongoAll(db, tb, where, "-itime", start, req.Limit)
	if err != nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	for _, data := range all {
		tmp := &info.GetSendMsgTaskListInfo{}
		if p, ok := data["_id"]; ok {
			tmp.Id = utils.GetString(p)
		}
		if p, ok := data["name"]; ok {
			tmp.Name = utils.GetString(p)
		}
		if p, ok := data["account_num"]; ok {
			tmp.AccountNum = utils.GetInt64(p)
		}
		if p, ok := data["send_num"]; ok {
			tmp.SendNum = utils.GetInt64(p)
			tmp.SucessNum = cache.GetSendMsgTaskCount(cache.SuccessNum, tmp.Id)
			tmp.ArrivedNum = cache.GetSendMsgTaskCount(cache.ArrivedNum, tmp.Id)
		}
		if p, ok := data["status"]; ok {
			tmp.Status = utils.GetInt64(p)
			if tmp.Status == 2 {
				count := sendmsg.GetCountSendMsgInfo(bson.M{"task_id": tmp.Id, "status": int64(2)}, uid)
				if count <= 0 {
					tmp.Status = 5
					sendmsg.UpSendMsgTask(bson.M{"_id": bson.ObjectIdHex(tmp.Id)}, bson.M{"status": int64(5)}, uid)
				}
				tmp.InProNum = count
			}
		}
		if p, ok := data["config_str"]; ok {
			tmp.ConfigStr = utils.GetString(p)
		}
		if p, ok := data["reason"]; ok {
			tmp.Reason = utils.GetString(p)
		}
		if p, ok := data["material_list_str"]; ok {
			materialList := []info.Material{}
			jsoniter.UnmarshalFromString(utils.GetString(p), &materialList)
			tmp.MaterialList = materialList
		}

		if p, ok := data["data_pack_id"]; ok {
			if utils.GetString(p) != "" {
				pack := dataPack.GetByIdDataPack(utils.GetString(p), uid)
				tmp.DataPackName = pack.Name
			}
		}
		if p, ok := data["group_id"]; ok {
			if utils.GetString(p) != "" {
				if utils.GetString(p) == "all" {
					tmp.GroupName = "全部"
				} else {
					group := device.GetByIdDeviceGroup(utils.GetString(p))
					tmp.GroupName = group.Name
				}

			}
		}

		if p, ok := data["itime"]; ok {
			tmp.Itime = utils.GetInt64(p)
		}

		if tmp.ArrivedNum > 0 && tmp.SucessNum > 0 {
			tmp.ArrivedRate = fmt.Sprintf("%.4f", float64(tmp.ArrivedNum)/float64(tmp.SucessNum))
		}

		rsp.List = append(rsp.List, tmp)
	}
	return nil
}

// 群发任务-详情
func (this *SendMsgServer) GetSendMsgInfoList(req *info.GetSendMsgInfoListReq, rsp *info.GetSendMsgInfoListRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	where := bson.M{}
	where["task_id"] = req.TaskId
	if req.DeviceId != "" {
		where["deviceId"] = req.DeviceId
	}
	if req.Phone != "" {
		where["phone"] = req.Phone
	}
	if req.Status > 0 {
		where["status"] = req.Status
	}
	sort := "itime"
	if req.Sort != "" {
		sort = req.Sort
	}
	rsp.List = []*info.GetSendMsgInfoListInfo{}
	rsp.Total, _ = mgoDeal.QueryMongoCount(db, tb, where)
	if rsp.Total == 0 {
		return nil
	}
	start := (req.Page - 1) * req.Limit
	all, err := mgoDeal.RealQueryMongoAll(db, tb, where, sort, start, req.Limit)
	if err != nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	for _, data := range all {
		tmp := &info.GetSendMsgInfoListInfo{}
		if p, ok := data["_id"]; ok {
			tmp.Id = utils.GetString(p)
		}
		if p, ok := data["deviceId"]; ok {
			tmp.DeviceId = utils.GetString(p)
		}
		if p, ok := data["phone"]; ok {
			tmp.Phone = utils.GetString(p)
		}
		if p, ok := data["sucess_num"]; ok {
			tmp.SucessNum = utils.GetInt64(p)
		}
		if p, ok := data["send_num"]; ok {
			tmp.SendNum = utils.GetInt64(p)
		}
		if p, ok := data["read_rate"]; ok {
			tmp.ReadRate, _ = strconv.ParseFloat(utils.GetString(p), 64) // 保留2位小数
		}
		if p, ok := data["reply_rate"]; ok {
			tmp.ReplyRate, _ = strconv.ParseFloat(utils.GetString(p), 64) // 保留2位小数
		}
		if p, ok := data["status"]; ok {
			tmp.Status = utils.GetInt64(p)
		}
		if p, ok := data["receive_msg_num"]; ok {
			tmp.ReceiveMsgNum = utils.GetInt64(p)
		}
		if p, ok := data["arrived_num"]; ok {
			tmp.ArrivedNum = utils.GetInt64(p)
		}
		if p, ok := data["reason"]; ok {
			tmp.Reason = utils.GetString(p)
		}
		if p, ok := data["execution_time"]; ok {
			tmp.ExecutionTime = utils.GetInt64(p)
		}
		if p, ok := data["execution_num"]; ok {
			tmp.ExecutionNum = utils.GetInt64(p)
		}
		if p, ok := data["task_err_num"]; ok {
			tmp.TaskErrNum = utils.GetInt64(p)
		}
		tmp.DeviceSendCount = cache.GetDeviceSendMsgNum(tmp.DeviceId, tmp.Phone)
		rsp.List = append(rsp.List, tmp)
	}

	go func() {
		msgInfoList := sendmsg.GetListSendMsgInfo(bson.M{"task_id": req.TaskId}, -1, uid)
		for _, msgInfo := range msgInfoList {
			up := bson.M{}
			count := cache.GetSendMsgTaskInfoCount(cache.SuccessNum, msgInfo.TaskId, msgInfo.DeviceId+"|"+msgInfo.Phone)
			if msgInfo.SucessNum != count {
				up["sucess_num"] = count
			}
			count10 := cache.GetSendMsgTaskInfoCount(cache.ArrivedNum, msgInfo.TaskId, msgInfo.DeviceId+"|"+msgInfo.Phone)
			up["arrived_num"] = count10
			if len(up) > 0 {
				sendmsg.UpSendMsgInfo(bson.M{"_id": msgInfo.Id}, up, uid)
			}
		}
	}()
	return nil
}

// 获取群发分组
func (this *SendMsgServer) GetSendMsgGroup(req *info.NullReq, rsp *info.GetSendMsgGroupRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	groupList := device.GetListDeviceGroup(bson.M{"creator": uid}, -1)
	allTmp := &info.GetSendMsgGroupListInfo{}
	allTmp.GroupId = "all"
	allTmp.Name = "全部"
	allCount := device.GetCountDeviceInfo(bson.M{})
	allTmp.Count = allCount
	allWhere := bson.M{}
	allWhere["creator"] = uid
	allWhere["state"] = "background"
	allWhere["phone"] = bson.M{"$ne": ""}
	allWhere["supportBanAppealState"] = bson.M{"$in": []string{"UNBANNED", ""}}
	allTmp.OnlineNum = device.GetCountDeviceInfo(allWhere)
	rsp.List = append(rsp.List, allTmp)
	for _, group := range groupList {
		tmp := &info.GetSendMsgGroupListInfo{}
		count := device.GetCountDeviceInfo(bson.M{"group_id": group.Id.Hex()})
		where := bson.M{}
		where["group_id"] = group.Id.Hex()
		where["creator"] = uid
		where["state"] = "background"
		where["phone"] = bson.M{"$ne": ""}
		where["supportBanAppealState"] = bson.M{"$in": []string{"UNBANNED", ""}}
		tmp.OnlineNum = device.GetCountDeviceInfo(where)
		if tmp.OnlineNum <= 0 {
			continue
		}
		tmp.Count = count
		tmp.GroupId = group.Id.Hex()
		tmp.Name = group.Name
		rsp.List = append(rsp.List, tmp)
	}
	return nil
}

// 批量删除
func (this *SendMsgServer) DoBatchDelSendMsgTask(req *info.DoBatchDelSendMsgTaskReq, rsp *info.NullRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	for _, id := range req.Ids {
		err := sendmsg.DelSendMsgTask(bson.M{"_id": bson.ObjectIdHex(id)}, uid)
		if err == nil {
			taskInfo := cache.GetSendMsgTaskConfig(uid, id)
			taskInfo.IsClose = 1
			taskInfo.Status = 2
			cache.SetSendMsgTaskConfig(uid, id, taskInfo)
			cache.DelSendMsgRecordInfo(id)
			cache.DelTaskSendMsgNum(id)
			cache.DelTaskDeviceErrSendMsgNum(id)
			sendmsg.DelSendMsgInfo(bson.M{"task_id": id}, uid)
		}
	}
	return nil
}

// 关闭群发
func (this *SendMsgServer) DoBatchCloseSendMsgTask(req *info.DoBatchCloseSendMsgTaskReq, rsp *info.NullRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	for _, id := range req.Ids {
		taskInfo := cache.GetSendMsgTaskConfig(uid, id)
		taskInfo.IsClose = 1
		taskInfo.Status = 2
		cache.SetSendMsgTaskConfig(uid, id, taskInfo)
		cache.DelTaskSendMsgNum(id)
		cache.DelTaskDeviceErrSendMsgNum(id)
		//任务结束
		num := sendmsg.UpNumSendMsgTask(bson.M{"_id": bson.ObjectIdHex(id)}, bson.M{"status": int64(3), "reason": "任务关闭"}, uid)
		if num > 0 {
			sendmsg.UpSendMsgInfo(bson.M{"task_id": id, "status": int64(2)}, bson.M{"status": int64(3), "reason": "任务关闭"}, uid)
		}
	}
	return nil
}

// 导出
func (this *SendMsgServer) DoOutTaskExcel(req *info.DoOutTaskExcelReq, rsp *info.DoOutTaskExcelRsp) *goError.ErrRsp {
	exportStr := ""
	for i, id := range req.Ids {
		if i >= 10 {
			continue
		}
		recordList := cache.GetSendMsgRecord(id)
		for _, record := range recordList {
			if record.IsArrived == 0 {
				exportStr = exportStr + record.Target + "\n"
			}
		}
	}
	fileName := utils.IntToStr(time.Now().Unix()) + ".txt"
	tmpPath := beego.AppConfig.String("tmpPath")
	filePath := tmpPath + fileName
	err := ioutil.WriteFile(filePath, []byte(exportStr), 0777)
	if err != nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	defer os.Remove(filePath)
	fileUrl := cos.UploadAwsFile(filePath, fileName)
	rsp.Url = fileUrl
	return nil
}

// 导出日志
func (this *SendMsgServer) DoOutTaskRecordExcel(req *info.DoOutTaskRecordExcelReq, rsp *info.DoOutTaskRecordExcelRsp) *goError.ErrRsp {
	headers := []string{"设备", "粉丝账号", "消息内容", "推送时间", "是否送达", "是否已读", "已读时间", "是否回复", "回复时间"}
	recordList := cache.GetSendMsgRecord(req.Id)
	values := [][]interface{}{}
	for _, record := range recordList {
		row := make([]interface{}, 0)
		if record.Status != 3 {
			continue
		}
		readStr := "未读"
		if record.IsRead == 2 {
			readStr = "已读"
		}
		reaplyStr := "未回复"
		if record.IsReply == 2 {
			reaplyStr = "已回复"
		}
		sendTimeStr := ""
		if record.SendTime != 0 {
			sendTimeStr = utils.TimeIntToString(record.SendTime)
		}
		readTimeStr := ""
		if record.ReadTime != 0 {
			readTimeStr = utils.TimeIntToString(record.ReadTime)
		}
		replyTimeStr := ""
		if record.ReplyTime != 0 {
			replyTimeStr = utils.TimeIntToString(record.ReplyTime)
		}
		arrivedStr := "未送达"
		if record.IsArrived == 1 {
			arrivedStr = "已送达"
		}
		row = append(row, record.DeviceId, record.Target, record.Content, sendTimeStr, arrivedStr, readStr, readTimeStr, reaplyStr, replyTimeStr)
		values = append(values, row)
	}
	if len(values) <= 0 {
		return goError.RecordLogErr
	}
	f, _ := wxComm.ExportExcel("任务日志明细", headers, values)
	fileName := utils.IntToStr(time.Now().Unix()) + ".xlsx"
	tmpPath := beego.AppConfig.String("tmpPath")
	filePath := tmpPath + fileName
	err := f.SaveAs(filePath)
	if err != nil {
		return goError.GLOBAL_SYSTEMERROR
	}
	defer os.Remove(filePath)
	fileUrl := cos.UploadAwsFile(filePath, fileName)
	rsp.Url = fileUrl
	return nil
}

// 数据汇总
func (this *SendMsgServer) GetDataSum(req *info.GetDataSumReq, rsp *info.GetDataSumRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	taskInfo := sendmsg.GetByIdSendMsgTask(req.Id, uid)
	rsp.AccountNum = taskInfo.AccountNum
	anum := sendmsg.GetCountSendMsgInfo(bson.M{"task_id": req.Id, "status": int64(5)}, uid)
	rsp.AccountSucessNum = anum
	rsp.TargetNum = taskInfo.SendNum
	rsp.PushNum = cache.GetSendMsgTaskCount(cache.SuccessNum, req.Id)
	rsp.ArrivedNum = cache.GetSendMsgTaskCount(cache.ArrivedNum, req.Id)
	rsp.ReceiveMsgNum = cache.GetSendMsgTaskCount(cache.ReceiveMsgNum, req.Id)
	readNum := cache.GetSendMsgTaskCount(cache.ReadNum, req.Id)
	replyNum := cache.GetSendMsgTaskCount(cache.ReplyNum, req.Id)
	if rsp.PushNum != 0 {
		rsp.ReadRate, _ = strconv.ParseFloat(fmt.Sprintf("%.4f", float64(readNum)/float64(rsp.PushNum)), 64)   // 保留2位小数
		rsp.ReplyRate, _ = strconv.ParseFloat(fmt.Sprintf("%.4f", float64(replyNum)/float64(rsp.PushNum)), 64) // 保留2位小数
	}
	return nil
}
