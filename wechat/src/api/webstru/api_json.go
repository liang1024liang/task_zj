package info

type NullRsp struct {
}

type ApiReq struct {
	AppID       string       `json:"appId"`
	Count       int          `json:"count"`
	DeliveryID  string       `json:"deliveryId"`
	Event       string       `json:"event"`
	Items       []ActionItem `json:"items"`
	TimestampMs int64        `json:"timestampMs"`
}

type ActionItem struct {
	RequestID     string     `json:"requestId"`
	ClientReqID   string     `json:"clientReqId"`
	DeviceID      string     `json:"deviceId"`
	ModuleID      string     `json:"moduleId"`
	Action        string     `json:"action"`
	State         string     `json:"state"`
	OK            bool       `json:"ok"`
	Code          string     `json:"code"`
	Status        int        `json:"status"`
	DeliveryState string     `json:"deliveryState"`
	Message       string     `json:"message"`
	Data          ActionData `json:"data"`
	CreatedAtMs   int64      `json:"createdAtMs"`
	FinishedAtMs  int64      `json:"finishedAtMs"`
}

type ActionData struct {
	Action           string `json:"action"`
	RequestID        string `json:"request_id"`
	Code             string `json:"code"`
	Message          string `json:"message"`
	ModuleID         string `json:"module_id"`
	ModulePackage    string `json:"module_package"`
	ModuleVersion    string `json:"module_version"`
	TargetAppPackage string `json:"target_app_package"`
	BootID           string `json:"boot_id"`
	RunID            string `json:"run_id"`
	Status           int    `json:"status"`
}
