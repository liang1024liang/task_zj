package info

type ResponseResult struct {
	Code    int64
	Success bool
	Message string
	Data    interface{}

	Account string
	Req     interface{}
	TaskId  string
}

type ResponseResultNew struct {
	Ret  int64       `json:"errno"`
	Msg  string      `json:"errmsg"`
	Data interface{} `json:"data"`
}

type Advertise struct {
	Title   string `json:"title"`    //标题
	Img     string `json:"img"`      //图片
	Url     string `json:"url"`      //链接
	Remark  string `json:"remark"`   //描述
	Content string `json:"content"`  //内容
	UrlType int64  `json:"url_type"` //url类型 0-视频链接 1-广告链接 3-按钮链接
}
