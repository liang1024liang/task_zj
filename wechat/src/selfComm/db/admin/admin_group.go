package admin

import (
	"comm/comm"
	"comm/mgoDeal"
	"comm/tableName"
	"gopkg.in/mgo.v2/bson"
	"time"
)

//user分组
type AdminGroup struct {
	Id      bson.ObjectId `json:"-" bson:"_id"`           //主键ID
	Name    string        `json:"name" bson:"name"`       //名称
	Type    int64         `json:"type" bson:"type"`       //类型 1-文字 2-图片 3-语音 4-视频
	Creator string        `json:"creator" bson:"creator"` //创建者
	Itime   int64         `json:"itime" bson:"itime"`     //创建时间
	Ptime   int64         `json:"ptime" bson:"ptime"`     //更新时间
}

//新增
func AddAdminGroup(tmp *AdminGroup, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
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

//更新
func UpAdminGroup(where bson.M, up bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	up["ptime"] = time.Now().Unix()
	err := mgoDeal.Update(db, tb, up, where)
	if err != nil {
		return err
	}
	return nil
}

//删除
func DelAdminGroup(where bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	err := mgoDeal.MgoDelete(db, tb, where)
	if err != nil {
		return err
	}
	return nil
}

//获取列表
func GetListAdminGroup(where bson.M, num int64, uid string) []*AdminGroup {
	list := []*AdminGroup{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, "-itime", -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

//获取数量
func GetCountAdminGroup(where bson.M, uid string) int64 {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	count, _ := mgoDeal.QueryMongoCount(db, tb, where)
	return count
}

//获取一个
func GetOneAdminGroup(where bson.M, uid string) *AdminGroup {
	tmp := &AdminGroup{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	mgoDeal.QueryMongoOneData(db, tb, where, "", &tmp)
	return tmp
}

//根据id获取
func GetByIdAdminGroup(id string, uid string) *AdminGroup {
	tmp := &AdminGroup{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	mgoDeal.QueryMongoOneData(db, tb, bson.M{"_id": bson.ObjectIdHex(id)}, "", &tmp)
	return tmp
}

//更新
func UpNumAdminGroup(where bson.M, up bson.M, uid string) int {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableAdminGroupListInfo()
	up["ptime"] = time.Now().Unix()
	return mgoDeal.UpdateNum(db, tb, up, where)
}
