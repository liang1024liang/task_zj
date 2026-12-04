package autoCreatGroup

import (
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"proxy/ent/duHttpQury"
	"selfComm/db/autoCreateGroup"
	"selfComm/wxComm"
	"selfComm/wxComm/cache"
	"strings"
	"sync"
	"utils"
)

type RelationAutoCreateGroup5Req struct {
	PullGroupTaskId string `json:"pull_group_task_id"`
	PullGroupInfoId string `json:"pull_group_info_id"`
	Account         string `json:"device"`
	SessionId       string `json:"sessionId"`
	Node            string `json:"node"`
	AdAccount       string `json:"ad_account"`
	YmAccount       string `json:"ym_account"`
}

var lm = sync.Mutex{}

// 5段号 关联用户自动建群
func RelationAutoCreateGroup5(req *RelationAutoCreateGroup5Req) {
	uid := cache.GetAccountUid(req.Account)
	taskConfig := cache.GetRelationAutoCreateGroup5TaskConfig(uid)
	targets := []string{}
	if taskConfig.GroupNum <= 0 {
		taskConfig.GroupNum = 1
	}
	for i := 0; i < int(taskConfig.PullNum*taskConfig.GroupNum); i++ {
		target := cache.SpopDataPackList(uid, taskConfig.DataPackId)
		if i == 0 && target == "" {
			autoCreateGroup.UpAutoCreateGroupInfo(bson.M{"_id": bson.ObjectIdHex(req.PullGroupInfoId)}, bson.M{"status": int64(4), "reason": "粉丝数据不足"}, uid)
			return
		}
		if target != "" {
			targets = append(targets, target)
		}
	}

	array := wxComm.SplitArray(targets, int(taskConfig.PullNum))
	retList := []*duHttpQury.GroupCreateRsp{}
	wg := sync.WaitGroup{}
	for _, phones := range array {
		wg.Add(1)
		go func(phones []string, req *RelationAutoCreateGroup5Req) {
			defer wg.Done()

			newPhones := append([]string{}, phones...)

			newPhones = append(newPhones, req.AdAccount+"@s.whatsapp.net")
			if req.YmAccount != "" {
				newPhones = append(newPhones, req.YmAccount+"@s.whatsapp.net")
			}

			if taskConfig.MonitorAccount != "" {
				newPhones = append(newPhones, taskConfig.MonitorAccount+"@s.whatsapp.net")
			}

			//建群
			groupCreateRet, _ := duHttpQury.GroupCreate(req.SessionId, req.Node, taskConfig.QName+utils.RandStr(2), newPhones)
			if groupCreateRet.Ok == false {
				//归还正常数据
				SaddDataPackList(uid, taskConfig.DataPackId, phones)
			}
			if groupCreateRet.Ok {

				// 成功用户集合
				successMap := make(map[string]struct{})

				for _, participant := range groupCreateRet.Participants {
					successMap[participant] = struct{}{}
				}

				// 找异常数据
				errtars := make([]string, 0)

				for _, phone := range phones {
					if _, ok := successMap[phone]; !ok {
						errtars = append(errtars, phone)
					}
				}

				SaddDataPackListErr(uid, taskConfig.DataPackId, errtars)
			}
			lm.Lock()
			defer lm.Unlock()
			retList = append(retList, groupCreateRet)
		}(phones, req)
	}
	wg.Wait()
	isCreateGroup := false
	message := ""
	for _, result := range retList {
		if result == nil {
			continue
		}
		if result.Ok {
			isCreateGroup = true
			break
		} else {
			message = result.Error
		}
	}

	if !isCreateGroup {
		fmt.Println("创建群失败")
		autoCreateGroup.UpAutoCreateGroupInfo(bson.M{"_id": bson.ObjectIdHex(req.PullGroupInfoId)}, bson.M{"status": int64(4), "reason": message}, uid)
	}

	if isCreateGroup {
		members := []string{}
		qid := ""
		inviteLink := ""
		for _, result := range retList {
			if result == nil {
				continue
			}
			if result.Ok {
				members = append(members, result.Participants...)
				qid = qid + result.Group.ID + ","
				cache.SetQidTaskId(req.PullGroupTaskId, result.Group.ID)
				//发消息

				mlist := taskConfig.MaterialList
				material := mlist[0]
				if material.Type == 1 {
					duHttpQury.SendMsgTextUtils(req.SessionId, result.Group.ID, material, req.Node)
				}
				if material.Type == 7 {
					advertise := Advertise{}
					jsoniter.UnmarshalFromString(material.Content, &advertise)
					if advertise.UrlType == 0 {
						duHttpQury.SendMsgVideoUtils(req.SessionId, result.Group.ID, material, req.Node)
					}
					if advertise.UrlType == 2 {
						duHttpQury.SendMsgbButtonUtils(req.SessionId, result.Group.ID, material, req.Node)
					}
				}

				//禁言
				jids := []string{req.AdAccount + "@s.whatsapp.net"}
				if req.YmAccount != "" {
					jids = []string{req.AdAccount + "@s.whatsapp.net", req.YmAccount + "@s.whatsapp.net"}
				}
				promote, _ := duHttpQury.GroupPromote(req.SessionId, req.Node, result.Group.ID, jids)
				if len(promote.ParticipantJIDs) == len(jids) {
					//禁言
					duHttpQury.GroupAnnouncement(req.SessionId, req.Node, result.Group.ID)
				}

				//获取群链接
				makeUrlRet, _ := duHttpQury.GroupMakeUrl(req.SessionId, req.Node, result.Group.ID)
				if makeUrlRet.OK {
					inviteLink = inviteLink + makeUrlRet.InviteLink + ","
				}

				//设置群描述
				if taskConfig.QRemark != "" {
					duHttpQury.GroupDescribe(req.SessionId, req.Node, result.Group.ID, taskConfig.QRemark)
				}

				//退出群组
				duHttpQury.GroupLeave(req.SessionId, req.Node, result.Group.ID)
			}
		}

		memberSet := make(map[string]struct{})

		// 1. DataPackList 统一归一化
		for _, tag := range targets {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				continue
			}
			memberSet[normalizeWaID(tag)] = struct{}{}
		}

		memberNum := int64(0)
		memberList := make([]string, 0)

		// 2. Members 统一归一化后匹配
		for _, tar := range members {
			tar = strings.TrimSpace(tar)
			if tar == "" {
				continue
			}

			id := normalizeWaID(tar)

			if _, ok := memberSet[id]; ok {
				memberNum++
				memberList = append(memberList, id)
			}
		}

		// 3. 统计 qnum
		qnum := int64(0)
		for _, s := range strings.Split(qid, ",") {
			if strings.TrimSpace(s) != "" {
				qnum++
			}
		}
		fmt.Println("创建群成功")
		autoCreateGroup.UpAutoCreateGroupInfo(
			bson.M{"_id": bson.ObjectIdHex(req.PullGroupInfoId)},
			bson.M{
				"qid":          qid,
				"status":       int64(5),
				"member_num":   memberNum,
				"send_account": req.AdAccount,
				"invite_link":  inviteLink,
				"qnum":         qnum,
				"members":      strings.Join(memberList, ","),
			},
			uid,
		)
	}
}

func SaddDataPackListErr(uid, dataPackId string, targets []string) {
	var args []interface{}
	for _, target := range targets {
		if target == "" {
			continue
		}
		args = append(args, target)
	}
	if len(args) > 0 {
		cache.SaddListDataPackListErr(uid, dataPackId, args)
	}

}

func SaddDataPackList(uid, dataPackId string, targets []string) {
	var args []interface{}
	for _, target := range targets {
		if target == "" {
			continue
		}
		args = append(args, target)
	}
	if len(args) > 0 {
		cache.SaddListDataPackList(uid, dataPackId, args)
	}
}

type Advertise struct {
	Title   string `json:"title"`    //标题
	Img     string `json:"img"`      //图片
	Url     string `json:"url"`      //链接
	Remark  string `json:"remark"`   //描述
	Content string `json:"content"`  //内容
	UrlType int64  `json:"url_type"` //url类型 0-视频链接 1-广告链接 3-按钮链接
}

func normalizeWaID(s string) string {
	return strings.TrimSuffix(s, "@s.whatsapp.net")
}
