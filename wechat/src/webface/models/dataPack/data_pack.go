package dataPack

import (
	"comm/comm"
	"comm/cos"
	"comm/goError"
	"comm/mgoDeal"
	"comm/tableName"
	"io/ioutil"
	"os"
	"selfComm/db/admin"
	"selfComm/db/dataPack"
	"selfComm/wxComm/cache"
	"strings"
	"sync"
	"utils"
	info "webface/webstru"

	"github.com/astaxie/beego"
	"gopkg.in/mgo.v2/bson"
)

// 数据包
type DataPackServer struct {
	Sess *comm.SessInfo // 当前的用户
}

// 获取uid
func (this *DataPackServer) getUid() string {
	return this.Sess.Uid
}

// 数据包-列表
func (this *DataPackServer) GetDataPackList(req *info.GetDataPackListReq, rsp *info.GetDataPackListRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	user := admin.GetByIdAdminUser(uid)
	if user.AccountType == 3 {
		uid = user.Creator
	}
	db := comm.GetUserMgoDBName(uid)
	tb := tableName.GetTableDataPackListInfo()
	where := bson.M{}
	if req.Name != "" {
		where["name"] = req.Name
	}
	rsp.List = []*info.GetDataPackListInfo{}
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
		tmp := &info.GetDataPackListInfo{}
		if p, ok := data["_id"]; ok {
			tmp.Id = utils.GetString(p)
			tmp.ResidueNum = cache.ScardDataPackListCount(uid, tmp.Id)
			tmp.ErrNum = cache.ScardDataPackListErrCount(uid, tmp.Id)
		}
		if p, ok := data["name"]; ok {
			tmp.Name = utils.GetString(p)
		}
		if p, ok := data["up_num"]; ok {
			tmp.UpNum = utils.GetInt64(p)
		}
		if p, ok := data["repeat_num"]; ok {
			tmp.RepeatNum = utils.GetInt64(p)
		}
		if p, ok := data["invalid_num"]; ok {
			tmp.InvalidNum = utils.GetInt64(p)
		}
		if p, ok := data["into_num"]; ok {
			tmp.IntoNum = utils.GetInt64(p)
		}
		if p, ok := data["up_status"]; ok {
			tmp.UpStatus = utils.GetInt64(p)
		}
		if p, ok := data["itime"]; ok {
			tmp.Itime = utils.GetInt64(p)
		}
		tmp.SourceRepeatNum = tmp.UpNum - tmp.InvalidNum - tmp.IntoNum - tmp.RepeatNum
		rsp.List = append(rsp.List, tmp)
	}
	return nil
}

// 上传数据包
func (this *DataPackServer) UpLoadFile(fileContent string, req *info.UpLoadFileReq, rsp *info.UpLoadFileRsp) *goError.ErrRsp {
	uid := this.getUid()
	fileContent = strings.ReplaceAll(fileContent, "\r\n", "\n")
	fileContent = strings.ReplaceAll(fileContent, "\n\n", "\n")
	phoneArr := strings.Split(fileContent, "\n")
	if req.Ptype == 1 {
		//新增
		tmp := &dataPack.DataPack{}
		tmp.Id = bson.NewObjectId()
		tmp.Name = req.Name
		tmp.UpNum = int64(len(phoneArr))
		tmp.UpStatus = 1
		dataPack.AddDataPack(tmp, uid)
		go func(phoneList []string, tmpId, uid string, intoType int64) {
			invalidNum := int64(0)
			repeatNum := int64(0)
			var args []interface{}
			allPhone := cache.GetAllDataPackList(uid)
			phoneMap := BuildPhoneMapConcurrent10(allPhone)
			for _, phoneStr := range phoneList {
				if phoneStr == "" {
					continue
				}
				if req.IntoType == 1 {
					if _, ok := phoneMap[phoneStr]; ok {
						repeatNum++
						continue
					}
				}

				args = append(args, phoneStr)
			}
			BatchAddCache(uid, tmpId, args)
			wh := bson.M{"_id": bson.ObjectIdHex(tmpId)}
			up := bson.M{}
			intoNum := cache.ScardDataPackListCount2(uid, tmpId)
			up["into_num"] = intoNum
			up["up_status"] = int64(2)
			up["invalid_num"] = invalidNum
			up["repeat_num"] = repeatNum
			dataPack.UpDataPack(wh, up, uid)
			cache.SetSchedule(uid, tmpId, utils.IntToStr(intoNum)+"_"+utils.IntToStr(int64(len(phoneList))-intoNum))
		}(phoneArr, tmp.Id.Hex(), uid, req.IntoType)
		rsp.Id = tmp.Id.Hex()
	}
	if req.Ptype == 2 {
		//补充
		tmp := dataPack.GetByIdDataPack(req.Id, uid)
		wh := bson.M{"_id": bson.ObjectIdHex(req.Id)}
		up := bson.M{"up_status": int64(1)}
		up["up_num"] = tmp.UpNum + int64(len(phoneArr))
		dataPack.UpDataPack(wh, up, uid)
		go func(phoneList []string, tmpId, uid string) {
			invalidNum := int64(0)
			repeatNum := int64(0)
			var args []interface{}
			allPhone := cache.GetAllDataPackList(uid)
			phoneMap := BuildPhoneMapConcurrent10(allPhone)
			for _, phoneStr := range phoneList {
				if phoneStr == "" {
					continue
				}
				if req.IntoType == 1 {
					if req.IntoType == 1 {
						if _, ok := phoneMap[phoneStr]; ok {
							repeatNum++
							continue
						}
					}
				}
				args = append(args, phoneStr)
			}
			BatchAddCache(uid, tmpId, args)
			wh := bson.M{"_id": bson.ObjectIdHex(tmpId)}
			up := bson.M{}
			intoNum := cache.ScardDataPackListCount2(uid, tmpId)

			up["into_num"] = intoNum
			up["up_status"] = int64(2)
			up["invalid_num"] = invalidNum + tmp.InvalidNum
			up["repeat_num"] = repeatNum + tmp.RepeatNum
			dataPack.UpDataPack(wh, up, uid)
			inNum := intoNum - tmp.IntoNum
			cache.SetSchedule(uid, tmpId, utils.IntToStr(inNum)+"_"+utils.IntToStr(int64(len(phoneList))-inNum))
		}(phoneArr, tmp.Id.Hex(), uid)
		rsp.Id = req.Id
	}
	return nil
}

func BuildPhoneMapConcurrent10(allPhone []string) map[string]struct{} {

	if len(allPhone) == 0 {
		return make(map[string]struct{})
	}

	const workerNum = 20

	// 每个线程自己的map
	resultMaps := make([]map[string]struct{}, workerNum)

	var wg sync.WaitGroup

	// 每个线程处理的数据量
	chunkSize := (len(allPhone) + workerNum - 1) / workerNum

	for i := 0; i < workerNum; i++ {

		start := i * chunkSize

		end := start + chunkSize

		if end > len(allPhone) {
			end = len(allPhone)
		}

		if start >= len(allPhone) {
			break
		}

		index := i

		resultMaps[index] = make(
			map[string]struct{},
			end-start,
		)

		wg.Add(1)

		go func(
			list []string,
			tmpMap map[string]struct{},
		) {

			defer wg.Done()

			for _, phone := range list {

				if phone == "" {
					continue
				}

				tmpMap[phone] = struct{}{}
			}

		}(
			allPhone[start:end],
			resultMaps[index],
		)
	}

	// 等待10个线程完成
	wg.Wait()

	// 合并结果
	finalMap := make(
		map[string]struct{},
		len(allPhone),
	)

	for _, tmpMap := range resultMaps {

		for phone := range tmpMap {

			finalMap[phone] = struct{}{}

		}
	}

	return finalMap
}

func BatchAddCache(uid, tmpId string, args []interface{}) error {

	const batchSize = 50000

	var wg sync.WaitGroup

	// 控制并发数量，防止 Redis 压力过大
	limit := make(chan struct{}, 10)

	for start := 0; start < len(args); start += batchSize {

		end := start + batchSize
		if end > len(args) {
			end = len(args)
		}

		// 拷贝切片，避免 sub slice 数据被修改
		batchArgs := make([]interface{}, end-start)
		copy(batchArgs, args[start:end])

		wg.Add(1)

		go func(data []interface{}) {

			defer wg.Done()

			// 控制最大并发
			limit <- struct{}{}
			defer func() {
				<-limit
			}()

			// 批量写缓存
			cache.SaddListDataPackList(uid, tmpId, data)

			cache.SaddListAllDataPackList(uid, data)

			cache.SaddListDataPackList2(uid, tmpId, data)

		}(batchArgs)
	}

	// 等待所有任务完成
	wg.Wait()

	return nil
}

// 获取上传结果
func (this *DataPackServer) GetSchedule(req *info.GetScheduleReq, rsp *info.GetScheduleRsp) *goError.ErrRsp {
	uid := this.getUid()
	if req.Id == "" {
		return goError.GLOBAL_SYSTEMERROR
	}
	packInfo := dataPack.GetByIdDataPack(req.Id, uid)
	if packInfo.UpStatus == 2 {
		srt := cache.GetSchedule(uid, req.Id)
		split := strings.Split(srt, "_")
		rsp.UpStatus = 2
		if len(split) > 0 {
			rsp.Success = utils.StrToInt64(split[0])
			rsp.Fail = utils.StrToInt64(split[1])
		}
	}
	return nil
}

// 获取剩余数量
func (this *DataPackServer) GetResidueNum(req *info.GetResidueNumReq, rsp *info.GetResidueNumRsp) *goError.ErrRsp {
	uid := this.getUid()
	start := (req.Page - 1) * req.Limit
	smembers := cache.SmembersDataPackList(uid, req.Id)
	if len(smembers) != 0 {
		selectedKeys := []string{}
		if start+req.Limit > int64(len(smembers)) {
			selectedKeys = smembers[start:]
		} else {
			selectedKeys = smembers[start : start+req.Limit]
		}
		for _, selectedKey := range selectedKeys {
			rsp.List = append(rsp.List, selectedKey)
		}
	}
	rsp.Total = int64(len(smembers))
	return nil
}

// 批量删除
func (this *DataPackServer) BathDel(req *info.BathDelReq, rsp *info.NullRsp) *goError.ErrRsp {
	uid := this.getUid()
	for _, id := range req.Ids {
		err := dataPack.DelDataPack(bson.M{"_id": bson.ObjectIdHex(id)}, uid)
		if err == nil {
			go func(uid, id string) {
				smembers := cache.SmembersDataPackList2(uid, id)
				var args []interface{}
				for _, smember := range smembers {
					args = append(args, smember)
				}
				BatchDeleteCache(uid, args)
				cache.DelDataPackList(uid, id)
				cache.DelDataPackList2(uid, id)
				cache.DelDataPackListErr(uid, id)
			}(uid, id)
		}
	}
	return nil
}

func BatchDeleteCache(uid string, args []interface{}) error {

	const batchSize = 50000

	var wg sync.WaitGroup

	// 控制并发数量，防止 Redis 压力过大
	limit := make(chan struct{}, 20)

	for start := 0; start < len(args); start += batchSize {

		end := start + batchSize
		if end > len(args) {
			end = len(args)
		}

		// 拷贝切片，避免 sub slice 数据被修改
		batchArgs := make([]interface{}, end-start)
		copy(batchArgs, args[start:end])

		wg.Add(1)

		go func(data []interface{}) {

			defer wg.Done()

			// 控制最大并发
			limit <- struct{}{}
			defer func() {
				<-limit
			}()

			cache.SremListAllDataPackList(uid, data)

		}(batchArgs)
	}

	// 等待所有任务完成
	wg.Wait()

	return nil
}

// 批量导出
func (this *DataPackServer) DoOutPutData(req *info.DoOutPutDataReq, rsp *info.DoOutPutDataRsp) *goError.ErrRsp {
	uid := this.Sess.Uid
	exportStr := ""
	phoneList := []string{}
	if req.Type == 1 {
		//导出全部数据
		phoneList = cache.SmembersDataPackList2(uid, req.Id)
	} else if req.Type == 2 {
		//导出剩余数据
		phoneList = cache.SmembersDataPackList(uid, req.Id)
	} else if req.Type == 3 {
		//导出异常数据
		phoneList = cache.SmembersDataPackListErr(uid, req.Id)
		go func(phoneList []string) {
			var args []interface{}
			for _, smember := range phoneList {
				args = append(args, smember)
			}
			BatchDeleteCache(uid, args)
		}(phoneList)
	}
	array := splitArray(phoneList, 10000)
	wg := sync.WaitGroup{}
	cStrList := []string{}
	for _, arr := range array {
		wg.Add(1)
		go func(arr []string) {
			defer wg.Done()
			cStr := ""
			for _, phone := range arr {
				cStr = cStr + phone + "\n"
			}
			cStrList = append(cStrList, cStr)
		}(arr)
	}
	wg.Wait()
	for _, ctr := range cStrList {
		exportStr = exportStr + ctr
	}
	fileName := comm.Md5(exportStr) + ".txt"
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

func splitArray(arr []string, size int) [][]string {
	var res [][]string
	for i, j := 0, size; i < len(arr); i, j = i+size, j+size {
		if j > len(arr) {
			j = len(arr)
		}
		res = append(res, arr[i:j])
	}
	return res
}
