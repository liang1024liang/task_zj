package device

import (
	"comm/comm"
	"comm/mgoDeal"
	"comm/tableName"
	"gopkg.in/mgo.v2/bson"
	"time"
)

//账号分组
type DeviceGroup struct {
	Id      bson.ObjectId `json:"-" bson:"_id"`           //主键ID
	Name    string        `json:"name" bson:"name"`       //分组名称
	Sort    int64         `json:"sort" bson:"sort"`       //排序字段
	Creator string        `json:"creator" bson:"creator"` //创建者
	Itime   int64         `json:"itime" bson:"itime"`     //创建时间
	Ptime   int64         `json:"ptime" bson:"ptime"`     //更新时间
}

//新增
func AddDeviceGroup(tmp *DeviceGroup, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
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
func UpDeviceGroup(where bson.M, up bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	up["ptime"] = time.Now().Unix()
	err := mgoDeal.Update(db, tb, up, where)
	if err != nil {
		return err
	}
	return nil
}

//删除
func DelDeviceGroup(where bson.M, uid string) error {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	err := mgoDeal.MgoDelete(db, tb, where)
	if err != nil {
		return err
	}
	return nil
}

//获取列表
func GetListDeviceGroup(where bson.M, num int64, uid string) []*DeviceGroup {
	list := []*DeviceGroup{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	err := mgoDeal.QueryMongoAllData(db, tb, where, "-itime", -1, num, &list)
	if err != nil {
		return list
	}
	return list
}

//获取数量
func GetCountDeviceGroup(where bson.M, uid string) int64 {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	count, _ := mgoDeal.QueryMongoCount(db, tb, where)
	return count
}

//获取一个
func GetOneDeviceGroup(where bson.M, uid string) *DeviceGroup {
	tmp := &DeviceGroup{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	mgoDeal.QueryMongoOneData(db, tb, where, "", &tmp)
	return tmp
}

//根据id获取
func GetByIdDeviceGroup(id string, uid string) *DeviceGroup {
	tmp := &DeviceGroup{}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	mgoDeal.QueryMongoOneData(db, tb, bson.M{"_id": bson.ObjectIdHex(id)}, "", &tmp)
	return tmp
}

//更新
func UpNumDeviceGroup(where bson.M, up bson.M, uid string) int {
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDeviceGroupListInfo()
	up["ptime"] = time.Now().Unix()
	return mgoDeal.UpdateNum(db, tb, up, where)
}
