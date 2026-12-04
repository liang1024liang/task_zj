package sendmsg

import (
	"comm/comm"
	"comm/mgoDeal"
	"comm/tableName"
	"gopkg.in/mgo.v2/bson"
	"time"
)

// 群发任务
type SendMsgTask struct {
	Id              bson.ObjectId `json:"-" bson:"_id"`                               //主键ID
	DataPackId      string        `json:"data_pack_id" bson:"data_pack_id"`           //数据包id
	Name            string        `json:"name" bson:"name"`                           //活动名称
	GroupId         string        `json:"group_id" bson:"group_id"`                   //分组id
	Status          int64         `json:"status" bson:"status"`                       //任务状态 1-创建成功 2-执行中 3-关闭任务 4-停止群发 5-已完成
	SendNum         int64         `json:"send_num" bson:"send_num"`                   //账号的群发条数
	Reason          string        `json:"reason" bson:"reason"`                       //原因
	AccountNum      int64         `json:"account_num" bson:"account_num"`             //账号总数
	OnlineNum       int64         `json:"online_num" bson:"online_num"`               //在线数量
	Creator         string        `json:"creator" bson:"creator"`                     //创建者
	ConfigStr       string        `json:"config_str" bson:"config_str"`               //配置信息
	MaterialListStr string        `json:"material_list_str" bson:"material_list_str"` //素材的配置信息
	Cname           string        `json:"cname" bson:"cname"`                         //频道名称
	Itime           int64         `json:"itime" bson:"itime"`                         //创建时间
	Ptime           int64         `json:"ptime" bson:"ptime"`                         //更新时间
}

// 新增
func AddSendMsgTask(tmp *SendMsgTask, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	now := time.Now().Unix()
	tmp.Creator = uid
	tmp.Itime = now
	tmp.Ptime = now
	err := mgoDeal.InsertMgoData(db, tb, tmp)
	if err != nil {
		return err
	}
	return nil
}

// 更新
func UpSendMsgTask(where bson.M, up bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	up["ptime"] = time.Now().Unix()
	err := mgoDeal.Update(db, tb, up, where)
	if err != nil {
		return err
	}
	return nil
}

// 删除
func DelSendMsgTask(where bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	err := mgoDeal.MgoDelete(db, tb, where)
	if err != nil {
		return err
	}
	return nil
}

// 获取列表
func GetListSendMsgTask(where bson.M, num int64, uid string) []*SendMsgTask {
	list := []*SendMsgTask{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, "-itime", -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

// 获取数量
func GetCountSendMsgTask(where bson.M, uid string) int64 {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	count, _ := mgoDeal.QueryMongoCount(db, tb, where)
	return count
}

// 获取一个
func GetOneSendMsgTask(where bson.M, uid string) *SendMsgTask {
	tmp := &SendMsgTask{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	mgoDeal.QueryMongoOneData(db, tb, where, "", &tmp)
	return tmp
}

// 根据id获取
func GetByIdSendMsgTask(id string, uid string) *SendMsgTask {
	tmp := &SendMsgTask{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	mgoDeal.QueryMongoOneData(db, tb, bson.M{"_id": bson.ObjectIdHex(id)}, "", &tmp)
	return tmp
}

// 更新
func UpNumSendMsgTask(where bson.M, up bson.M, uid string) int {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgTaskListInfo()
	up["ptime"] = time.Now().Unix()
	return mgoDeal.UpdateNum(db, tb, up, where)
}
