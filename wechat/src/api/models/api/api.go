package api

import (
	"api/models/autoCreatGroup"
	info "api/webstru"
	"comm/comm"
	"comm/goError"
	"fmt"
	"github.com/astaxie/beego/logs"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"selfComm/db/autoCreateGroup"
	accountDB "selfComm/db/device"
	"selfComm/wxComm/cache"
	"time"
	"utils"
)

type ApiServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *ApiServer) getUid() string {
	return this.Sess.Uid
}

func (this *ApiServer) Api(req *info.ApiReq, rsp *info.NullRsp) *goError.ErrRsp {
	if req.Ptype == 1 {
		//处理账号
		go doAccount(req)
	}
	return nil
}

//处理账号
func doAccount(req *info.ApiReq) {
	/*reqStr, _ := jsoniter.MarshalToString(req)
	logs.Info("doAccount", reqStr)*/
	accountData := &info.AccountData{}
	dataStr, _ := jsoniter.MarshalToString(req.Data)
	jsoniter.UnmarshalFromString(dataStr, accountData)

	//账号登陆成功
	if accountData.Action == "login" {
		//if accountData.GroupId == "" {
		uid := cache.GetAccountUid(req.Account)
		cache.SetAccountStatus(uid, req.Account, 2)
		//更新为登录中
		err := accountDB.UpAccountInfo(bson.M{"device": req.Account}, bson.M{"status": int64(2), "reason": "", "first_login_time": time.Now().Unix(), "session_id": accountData.SessionId, "node": accountData.Node}, uid)
		if err == nil {
			accountInfo := cache.GetAccountInfo(uid, req.Account)
			accountInfo.SessionId = accountData.SessionId
			accountInfo.Node = accountData.Node
			cache.SetAccountInfo(uid, req.Account, accountInfo)
		}

		/*accountInfo := cache.GetAccountInfo(uid, req.Account)
		if accountInfo.AccountGroup != "" {
			go autoCreateGroup5(req.Account, accountData.SessionId, accountData.Node)
		}*/
		//}

		/*if accountData.GroupId != "" {
			uid := "693ad334b5d48b1462803238"
			cache.SetAccountUid(req.Account, uid)
			accountParam, _ := duHttpQury.AccountParam(accountData.SessionId, accountData.Node)
			if accountParam.Ok {
				tmp := &accountDB.AccountInfo{}
				tmp.Id = bson.NewObjectId()
				tmp.Account = req.Account
				tmp.Status = 1
				tmp.UseStatus = 1
				tmp.AccountType = 1
				tmp.AccountImportType = 2
				token, _ := jsoniter.MarshalToString(accountParam.Creds)
				tmp.Token = token
				tmp.Remark = "新挂机用户"
				tmp.GroupId = accountData.GroupId
				tmp.Itime = time.Now().Unix()
				tmp.Ptime = time.Now().Unix()
				tmp.FirstLoginTime = time.Now().Unix()
				err := accountDB.AddAccountInfo(tmp, uid)
				if err == nil {
					accountInfo := cache.GetAccountInfo(uid, req.Account)
					accountInfo.AccountGroup = accountData.GroupId
					cache.SetAccountInfo(uid, req.Account, accountInfo)
				}
				if err != nil && strings.Contains(err.Error(), "E11000 duplicate key") {
					//更新为登录中
					err1 := accountDB.UpAccountInfo(bson.M{"device": req.Account}, bson.M{"status": int64(1), "use_status": 1, "reason": "", "first_login_time": time.Now().Unix(), "group_id": accountData.GroupId, "account_import_type": 2, "remark": "新挂机用户", "token": token}, uid)
					if err1 == nil {
						accountInfo := cache.GetAccountInfo(uid, req.Account)
						accountInfo.AccountGroup = accountData.GroupId
						cache.SetAccountInfo(uid, req.Account, accountInfo)
					}
				}
				disconnect, _ := duHttpQury.AccountDisconnect(accountData.SessionId, accountData.Node)
				if disconnect.Ok {
					importJson, err1 := duHttpQury.ImportJson(
						req.Account,
						accountParam.Creds,
					)

					if err1 != nil || !importJson.Ok {
						accountDB.UpAccountInfo(bson.M{"device": req.Account}, bson.M{"status": int64(4)}, uid)
					}
				}
			}
			if req.Callback != "" {
				go wxComm.CallbackGameUtils(req)
			}
		}*/
	}
	if accountData.Action == "logout" {
		uid := cache.GetAccountUid(req.Account)
		cache.SetAccountStatus(uid, req.Account, 1)
		accountDB.UpAccountInfo(bson.M{"device": req.Account}, bson.M{"reason": accountData.Reason, "status": int64(1), "offline_time": time.Now().Unix()}, uid)
	}
}

func autoCreateGroup5(account, sessionId, node string) {
	//新增拉群任务
	uid := cache.GetAccountUid(account)
	taskConfig := cache.GetRelationAutoCreateGroup5TaskConfig(uid)
	if taskConfig.PullNum <= 0 {
		logs.Info("单群人数为空")
		return
	}
	if taskConfig.AdGroupId == "" {
		logs.Info("营销分组为空")
		return
	}
	if len(taskConfig.MaterialList) <= 0 {
		logs.Info("话术为空")
		return
	}
	if taskConfig.DataPackId == "" {
		logs.Info("粉丝数据包为空")
		return
	}
	if cache.ScardDataPackListCount(uid, taskConfig.DataPackId) <= 0 {
		logs.Info("粉丝数据为空")
		return
	}

	adAccountList := accountDB.GetOnePullAccountLock(uid, taskConfig.AdGroupId, 1)
	if len(adAccountList) <= 0 {
		logs.Info("营销分组没有在线账号")
		return
	}
	ymAccount := ""
	if taskConfig.YmGroupId != "" {
		ymAccountList := accountDB.GetOnePullAccountLock(uid, taskConfig.YmGroupId, 1)
		if len(ymAccountList) <= 0 {
			logs.Info("预埋分组没有在线账号")
			return
		}
		ymAccount = ymAccountList[0].Account
	}

	adAccount := adAccountList[0].Account

	tmp1 := &autoCreateGroup.AutoCreateGroupTask{}
	tmp1.Id = bson.NewObjectId()
	tmp1.Name = "挂机自动拉群" + account
	tmp1.PullGroupId = taskConfig.PullGroupId
	tmp1.AdGroupId = taskConfig.AdGroupId
	tmp1.DataPackId = taskConfig.DataPackId
	tmp1.Status = 2
	tmp1.Qname = taskConfig.QName
	tmp1.PullNum = 10
	if taskConfig.PullNum > 0 {
		tmp1.PullNum = taskConfig.PullNum
	}
	tmp1.Qnum = 0
	tmp1.ZqNum = 0
	tmp1.IsAnnouncement = 1
	tmp1.MonitorAccount = taskConfig.MonitorAccount
	err := autoCreateGroup.AddAutoCreateGroupTask(tmp1, uid)
	if err == nil {
		tmp2 := &autoCreateGroup.AutoCreateGroupInfo{}
		tmp2.Id = bson.NewObjectId()
		tmp2.TaskId = tmp1.Id.Hex()
		tmp2.Account = account
		tmp2.AdAccount = adAccount
		tmp2.YmAccount = ymAccount
		tmp2.Status = 2
		tmp2.Qname = tmp1.Qname + utils.RandStr(3)
		tmp2.Qid = ""
		tmp2.MemberNum = 0
		err1 := autoCreateGroup.AddAutoCreateGroupInfo(tmp2, uid)
		if err1 == nil {
			fmt.Println("开始拉群")
			param := &autoCreatGroup.RelationAutoCreateGroup5Req{}
			param.Account = account
			param.SessionId = sessionId
			param.Node = node
			param.AdAccount = adAccount
			param.YmAccount = ymAccount
			param.PullGroupTaskId = tmp1.Id.Hex()
			param.PullGroupInfoId = tmp2.Id.Hex()
			autoCreatGroup.RelationAutoCreateGroup5(param)
		}
	}
}
