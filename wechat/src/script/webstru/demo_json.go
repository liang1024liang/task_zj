package info

type DemoReq struct {
	Account   string `json:"device"`
	Msg       string `json:"msg"`
	Phone     string `json:"phone"`
	Number    int64  `json:"number"`
	GroupId   string `json:"group_id"`
	GroupCode string `json:"group_code"`
}

type DemoRsp struct {
	Message string `json:"message"`
}

type OpenReq struct {
	Url string `json:"url"`
}

type OpenRsp struct {
	Message string `json:"message"`
}

type CloseReq struct {
}

type CloseRsp struct {
	Message string `json:"message"`
}

type StatusReq struct {
}

type StatusRsp struct {
	Message string `json:"message"`
}
