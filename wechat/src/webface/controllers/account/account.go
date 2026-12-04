package account

import (
	"comm/goError"
	"github.com/astaxie/beego"
	jsoniter "github.com/json-iterator/go"
	"gopkg.in/mgo.v2/bson"
	"io"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	accountDB "selfComm/db/device"
	"selfComm/wxComm"
	"strings"
	"webface/controllers"
	"webface/models/device"
	info "webface/webstru"
)

type AccountController struct {
	controllers.AdminController
}

//账号分组-列表
func (this *AccountController) GetAccountGroupList() {
	req := &info.GetAccountGroupListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetAccountGroupListRsp{}
	erro := member.GetAccountGroupList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//账号分组-操作
func (this *AccountController) DoAccountGroup() {
	req := &info.DoAccountGroupReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoAccountGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//入库文件-列表
func (this *AccountController) GetAccountFileList() {
	req := &info.GetAccountFileListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetAccountFileListRsp{}
	erro := member.GetAccountFileList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//入库文件-批量删除
func (this *AccountController) DoBathDelAccountFile() {
	req := &info.DoBathDelAccountFileReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBathDelAccountFile(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//检查文件
func (this *AccountController) CheckAccountFile() {
	f, h, err := this.GetFile("file") //获取上传的文件
	req := &info.CheckAccountFileReq{}
	if err != nil {
		this.JsonResult(goError.NewGoError(400, "未提交文件"), nil)
		return
	}
	if err := this.ParseForm(req); err != nil {
		this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
		return
	}
	defer f.Close()

	ext := path.Ext(h.Filename)
	//验证后缀名是否符合要求
	var AllowExtMap map[string]bool = map[string]bool{
		".txt": true,
		".zip": true,
	}
	if _, ok := AllowExtMap[ext]; !ok {
		this.JsonResult(goError.NewGoError(400, "后缀名不符合上传要求"), nil)
		return
	}
	fileId := bson.NewObjectId().Hex()
	req.FileId = fileId
	req.Name = h.Filename
	rsp := &info.NullRsp{}
	if req.ImportType == 1 {
		fileContent, err1 := ioutil.ReadAll(f)
		if err1 != nil {
			req.Remark = "文件读取异常"
			this.JsonResult(goError.NewGoError(400, "文件读取异常"), nil)
			return
		}
		tmp1 := &accountDB.AccountFile{}
		tmp1.Id = bson.ObjectIdHex(req.FileId)
		tmp1.Name = req.Name
		tmp1.AccountType = req.AccountType
		tmp1.ImportType = req.ImportType
		tmp1.Remark = req.Remark
		tmp1.Status = 1
		accountDB.AddAccountFile(tmp1, this.Sess.Uid)
		go func() {
			member := &device.AccountServer{
				Sess: this.Sess,
			}
			member.CheckAccountFile(string(fileContent), []wxComm.AccountJson{}, req)
		}()
	}

	if req.ImportType == 2 {
		// 👉 防止路径攻击
		filename := filepath.Base(h.Filename)
		fileId := bson.NewObjectId().Hex()
		tmpPath := beego.AppConfig.String("tmpPath") + fileId + "/"
		// 👉 保存目录（建议独立目录，避免冲突）
		saveDir := filepath.Join(tmpPath, strings.TrimSuffix(filename, ext))
		err = os.MkdirAll(saveDir, os.ModePerm)
		if err != nil {
			this.JsonResult(goError.NewGoError(500, "创建目录失败"), nil)
			return
		}
		//defer os.RemoveAll(tmpPath)

		// 👉 保存 zip 文件
		savePath := filepath.Join(saveDir, filename)

		out, err := os.Create(savePath)
		if err != nil {
			this.JsonResult(goError.NewGoError(500, "文件创建失败"), nil)
			return
		}
		defer out.Close()

		_, err = io.Copy(out, f)
		if err != nil {
			this.JsonResult(goError.NewGoError(500, "文件保存失败"), nil)
			return
		}
		tmp1 := &accountDB.AccountFile{}
		tmp1.Id = bson.ObjectIdHex(req.FileId)
		tmp1.Name = req.Name
		tmp1.AccountType = req.AccountType
		tmp1.ImportType = req.ImportType
		tmp1.Remark = req.Remark
		tmp1.Status = 1
		accountDB.AddAccountFile(tmp1, this.Sess.Uid)
		go func(req *info.CheckAccountFileReq, saveDir, deleteDir string) {
			// ✅ 👉 直接调用你的公共方法
			accountJsons, err1 := wxComm.DoJsonUtils(saveDir)
			defer os.RemoveAll(deleteDir)
			if err1 != nil {
				req.Remark = "处理zip文件异常"
			}

			if len(accountJsons) <= 0 && req.Remark != "" {
				req.Remark = "zip文件异常或者zip为空"
			}

			member := &device.AccountServer{
				Sess: this.Sess,
			}
			member.CheckAccountFile("", accountJsons, req)
		}(req, saveDir, tmpPath)
	}

	this.JsonResult(goError.SuccRsp, rsp)
}

//检查上传状态
func (this *AccountController) GetAccountSchedule() {
	req := &info.GetAccountScheduleReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetAccountScheduleRsp{}
	erro := member.GetAccountSchedule(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//入库日志-列表
func (this *AccountController) GetAccountLogList() {
	req := &info.GetAccountLogListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetAccountLogListRsp{}
	erro := member.GetAccountLogList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//批量导出
func (this *AccountController) DoOutPutAccountLog() {
	req := &info.DoOutPutAccountLogReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.DoOutPutAccountLogRsp{}
	erro := member.DoOutPutAccountLog(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//账号列表
func (this *AccountController) GetAccountInfoList() {
	req := &info.GetAccountInfoListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetAccountInfoListRsp{}
	erro := member.GetAccountInfoList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//获取端口数量
func (this *AccountController) GetWaPort() {
	req := &info.NullReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetWaPortRsp{}
	erro := member.GetWaPort(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//编辑备注
func (this *AccountController) DoUpRemark() {
	req := &info.DoUpRemarkReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoUpRemark(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//移动至其他分组
func (this *AccountController) DoUpGroup() {
	req := &info.DoUpGroupReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoUpGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//释放ip
func (this *AccountController) DoFreedIp() {
	req := &info.DoFreedIpReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoFreedIp(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//设置可用状态
func (this *AccountController) DoUseStatus() {
	req := &info.DoUseStatusReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoUseStatus(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//批量导出
func (this *AccountController) DoOutPutAccount() {
	req := &info.DoOutPutAccountReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.DoOutPutAccountRsp{}
	erro := member.DoOutPutAccount(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//批量删除
func (this *AccountController) DoBatchDelAccount() {
	req := &info.DoBatchDelAccountReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBatchDelAccount(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//批量上线
func (this *AccountController) DoBatchLogin() {
	req := &info.DoBatchLoginReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBatchLogin(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//快速上线
func (this *AccountController) DoBatchFastLogin() {
	req := &info.DoBatchFastLoginReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBatchFastLogin(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//批量下线
func (this *AccountController) DoBatchLogout() {
	req := &info.DoBatchLogoutReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoBatchLogout(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//分配/移除席位
func (this *AccountController) DistributeCustomer() {
	req := &info.DistributeCustomerReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DistributeCustomer(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//修改资料
func (this *AccountController) DoAccountInfo() {
	req := &info.DoAccountInfoReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoAccountInfo(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//修改资料日志-列表
func (this *AccountController) GetAccountUpInfoLogList() {
	req := &info.GetAccountUpInfoLogListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetAccountUpInfoLogListRsp{}
	erro := member.GetAccountUpInfoLogList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//获取被封账号分组和继承账号分组
func (this *AccountController) GetInheritGroupList() {
	req := &info.GetInheritGroupListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetInheritGroupListRsp{}
	erro := member.GetInheritGroupList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//获取被封账号列表和继承账号列表
func (this *AccountController) GetInheritAccountList() {
	req := &info.GetInheritAccountListReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.GetInheritAccountListRsp{}
	erro := member.GetInheritAccountList(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//继承
func (this *AccountController) DoInherit() {
	req := &info.DoInheritReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.DoInherit(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}

//分组排序
func (this *AccountController) SortGroup() {
	req := &info.SortGroupReq{}
	if len(this.Ctx.Input.RequestBody) != 0 {
		err := jsoniter.Unmarshal(this.Ctx.Input.RequestBody, &req)
		if err != nil {
			this.JsonResult(goError.GLOBAL_INVALIDPARAM, nil)
			return
		}
	}
	member := &device.AccountServer{
		Sess: this.Sess,
	}
	rsp := &info.NullRsp{}
	erro := member.SortGroup(req, rsp)
	if erro != nil {
		this.JsonResult(erro, nil)
		return
	}
	this.JsonResult(goError.SuccRsp, rsp)
}
