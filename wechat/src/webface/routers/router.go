// @APIVersion 1.0.0
// @Title 云控后台API
// @Description urlPrefix /v1/
package routers

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
	"webface/controllers"
	"webface/controllers/account"
	"webface/controllers/admin"
	"webface/controllers/autoCreateGroup"
	"webface/controllers/bigGroup"
	"webface/controllers/customer"
	"webface/controllers/dataPack"
	"webface/controllers/ip"
	"webface/controllers/keep"
	"webface/controllers/marketGroup"
	"webface/controllers/material"
	"webface/controllers/mySpeech"
	"webface/controllers/pullGroup"
	"webface/controllers/sendmsg"
	"webface/controllers/speech"
	"webface/controllers/work"
)

func init() {
	//跨域设置
	var FilterGateWay = func(ctx *context.Context) {
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Origin", "*")
		//允许访问源
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, OPTIONS")
		//允许post访问
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Headers", "Access-Control-Allow-Origin,ContentType,Authorization,accept,accept-encoding, authorization, content-type") //header的类型
		ctx.ResponseWriter.Header().Set("Access-Control-Max-Age", "1728000")
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	beego.InsertFilter("*", beego.BeforeRouter, FilterGateWay)
	beego.Router("*", &controllers.BaseController{}, "OPTIONS:Options")
	//beego.Router("/Shunt/?:uid/?:workId", &work.WorkShuntController{})
	InitRouter()
}
func InitRouter() {
	beego.AutoRouter(&admin.AdminMemberController{})
	beego.AutoRouter(&material.MaterialController{})
	beego.AutoRouter(&ip.IpController{})
	beego.AutoRouter(&dataPack.DataPackController{})
	beego.AutoRouter(&account.AccountController{})
	beego.AutoRouter(&customer.CustomerController{})
	beego.AutoRouter(&sendmsg.SendMsgController{})
	beego.AutoRouter(&work.WorkController{})
	beego.AutoRouter(&work.WorkShuntController{})
	beego.AutoRouter(&speech.SpeechController{})
	beego.AutoRouter(&mySpeech.MySpeechController{})
	beego.AutoRouter(&pullGroup.PullGroupController{})
	beego.AutoRouter(&autoCreateGroup.AutoCreateGroupController{})
	beego.AutoRouter(&keep.KeepController{})
	beego.AutoRouter(&bigGroup.BigGroupController{})
	beego.AutoRouter(&marketGroup.MarketGroupController{})
	beego.InsertFilter("/ae/*", beego.BeforeStatic, func(ctx *context.Context) {
		ctx.Output.Header("Cache-control", "max-age=5")
		ctx.Output.Header("Content-Type", "application/download")
	})
	beego.SetStaticPath("/ae", "out")

	beego.InsertFilter("/upload/*", beego.BeforeStatic, func(ctx *context.Context) {
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Origin", "*")
		//允许访问源
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, OPTIONS")
		ctx.Output.Header("Cache-control", "max-age=5")
		ctx.Output.Header("Content-Type", "application/download")
	})
	beego.SetStaticPath("/upload", "material")
}
