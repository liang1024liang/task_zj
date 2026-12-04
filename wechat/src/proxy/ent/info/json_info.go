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
