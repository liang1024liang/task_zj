package sendmsg

import (
	"comm/comm"
	"comm/mgoDeal"
	"comm/tableName"
	"gopkg.in/mgo.v2/bson"
	"time"
)

// 群发详情
type SendMsgInfo struct {
	Id            bson.ObjectId `json:"-" bson:"_id"`                           //主键ID
	TaskId        string        `json:"task_id" bson:"task_id"`                 //任务id
	Account       string        `json:"device" bson:"device"`                   //账号
	AccountStatus int64         `json:"account_status" bson:"account_status"`   //账号状态 1-离线 2-在线
	SendNum       int64         `json:"send_num" bson:"send_num"`               //账号的群发条数
	SucessNum     int64         `json:"sucess_num" bson:"sucess_num"`           //已完成数量
	ReadRate      string        `json:"read_rate" bson:"read_rate"`             //已读率
	ReplyRate     string        `json:"reply_rate" bson:"reply_rate"`           //回复率
	Status        int64         `json:"status" bson:"status"`                   //任务状态 1-创建成功 2-执行中 3-关闭任务 4-停止群发 5-已完成
	ReceiveMsgNum int64         `json:"receive_msg_num" bson:"receive_msg_num"` //接受消息数
	ArrivedNum    int64         `json:"arrived_num" bson:"arrived_num"`         //已送达
	Reason        string        `json:"reason" bson:"reason"`                   //原因
	Creator       string        `json:"creator" bson:"creator"`                 //创建者
	Itime         int64         `json:"itime" bson:"itime"`                     //创建时间
	Ptime         int64         `json:"ptime" bson:"ptime"`                     //更新时间
	SendType      int64         `json:"send_type" bson:"send_type"`             //1-系统默认模式 2-快打模式
	IsRecycleData int64         `json:"is_recycle_data" bson:"is_recycle_data"` //0-回收数据 1-未回收数据
}

// 新增
func AddSendMsgInfo(tmp *SendMsgInfo, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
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
func UpSendMsgInfo(where bson.M, up bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	up["ptime"] = time.Now().Unix()
	err := mgoDeal.Update(db, tb, up, where)
	if err != nil {
		return err
	}
	return nil
}

// 删除
func DelSendMsgInfo(where bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	err := mgoDeal.MgoDelete(db, tb, where)
	if err != nil {
		return err
	}
	return nil
}

// 获取列表
func GetListSendMsgInfo(where bson.M, num int64, uid string) []*SendMsgInfo {
	list := []*SendMsgInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, "-itime", -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

// 获取数量
func GetCountSendMsgInfo(where bson.M, uid string) int64 {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	count, _ := mgoDeal.QueryMongoCount(db, tb, where)
	return count
}

// 获取一个
func GetOneSendMsgInfo(where bson.M, uid string) *SendMsgInfo {
	tmp := &SendMsgInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	mgoDeal.QueryMongoOneData(db, tb, where, "", &tmp)
	return tmp
}

// 根据id获取
func GetByIdSendMsgInfo(id string, uid string) *SendMsgInfo {
	tmp := &SendMsgInfo{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	mgoDeal.QueryMongoOneData(db, tb, bson.M{"_id": bson.ObjectIdHex(id)}, "", &tmp)
	return tmp
}

// 更新
func UpNumSendMsgInfo(where bson.M, up bson.M, uid string) int {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableSendMsgInfoListInfo()
	up["ptime"] = time.Now().Unix()
	return mgoDeal.UpdateNum(db, tb, up, where)
}
