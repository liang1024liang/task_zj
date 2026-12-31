package mgoDeal

import (
	"github.com/astaxie/beego/logs"
	"gopkg.in/mgo.v2"
)

//后台账号信息
func AdminUserInfo(dbName string, collName string) {
	session := GetRealSession()
	if session == nil {
		logs.Error("GetRealSession %s:%s, no session", dbName, collName)
		return
	}
	defer session.Close()
	session.SetSafe(nil)
	indexs := []mgo.Index{}

	//user_key
	typeindex := mgo.Index{}
	typeindex.Key = append(typeindex.Key, "account")
	typeindex.Background = true
	typeindex.Unique = true
	indexs = append(indexs, typeindex)

	coll := session.DB(dbName).C(collName)

	for _, index := range indexs {
		coll.EnsureIndex(index)
	}

}

func AdminRoleInfo(dbName string, collName string) {
	session := GetRealSession()
	if session == nil {
		logs.Error("GetRealSession %s:%s, no session", dbName, collName)
		return
	}
	defer session.Close()
	session.SetSafe(nil)
	indexs := []mgo.Index{}

	//user_key
	typeindex := mgo.Index{}
	typeindex.Key = append(typeindex.Key, "role_id")
	typeindex.Background = true
	typeindex.Unique = true
	indexs = append(indexs, typeindex)

	coll := session.DB(dbName).C(collName)

	for _, index := range indexs {
		coll.EnsureIndex(index)
	}

}

func AdminMenuInfo(dbName string, collName string) {
	session := GetRealSession()
	if session == nil {
		logs.Error("GetRealSession %s:%s, no session", dbName, collName)
		return
	}
	defer session.Close()
	session.SetSafe(nil)
	indexs := []mgo.Index{}

	//user_key
	typeindex := mgo.Index{}
	typeindex.Key = append(typeindex.Key, "menu_id")
	typeindex.Background = true
	typeindex.Unique = true
	indexs = append(indexs, typeindex)

	coll := session.DB(dbName).C(collName)

	for _, index := range indexs {
		coll.EnsureIndex(index)
	}
}

func SendMsgInfo(dbName string, collName string) {
	session := GetRealSession()
	if session == nil {
		logs.Error("GetRealSession %s:%s, no session", dbName, collName)
		return
	}
	defer session.Close()
	session.SetSafe(nil)
	indexs := []mgo.Index{}

	sendMsgInfoindex := mgo.Index{}
	sendMsgInfoindex.Key = append(sendMsgInfoindex.Key, "task_id")
	sendMsgInfoindex.Key = append(sendMsgInfoindex.Key, "deviceId")
	sendMsgInfoindex.Key = append(sendMsgInfoindex.Key, "phone")
	sendMsgInfoindex.Background = true
	sendMsgInfoindex.Unique = true
	indexs = append(indexs, sendMsgInfoindex)

	task_id_index := mgo.Index{}
	task_id_index.Key = append(task_id_index.Key, "task_id")
	task_id_index.Background = true
	indexs = append(indexs, task_id_index)

	status_index := mgo.Index{}
	status_index.Key = append(status_index.Key, "status")
	status_index.Background = true
	indexs = append(indexs, status_index)

	coll := session.DB(dbName).C(collName)

	for _, index := range indexs {
		coll.EnsureIndex(index)
	}
}


