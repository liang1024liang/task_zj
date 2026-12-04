package duHttpQury

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"
)

type SendMsgUtilsRsp struct {
	Ok        bool   `json:"ok"`
	Error     string `json:"error"`
	MessageId string `json:"messageId"`
	SessionId string `json:"sessionId"`
	Node      string `json:"node"`
}

type Advertise struct {
	Title   string `json:"title"`   //标题
	Img     string `json:"img"`     //图片
	Url     string `json:"url"`     //链接
	Remark  string `json:"remark"`  //描述
	Content string `json:"content"` //内容
	IsShow  bool   `json:"isShow"`  //展示广告
}

type Ant struct {
	SessionId string      `json:"sessionId"`
	Channel   string      `json:"channel"`
	Type      string      `json:"type"`
	Host      string      `json:"host"`
	Port      string      `json:"port"`
	User      string      `json:"user"`
	Pwd       string      `json:"pwd"`
	Data      interface{} `json:"data"`
}

type ImportJsonRsp struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error"`
}

type ContactUpdateRsp struct {
	Ok      bool                `json:"ok"`
	Error   string              `json:"error"`
	Total   int                 `json:"total"`
	Success int                 `json:"success"`
	Failed  int                 `json:"failed"`
	Results []ContactUpdateInfo `json:"results"`
}

type ContactUpdateInfo struct {
	Ok    bool   `json:"ok"`
	Phone string `json:"phone"`
	Jid   string `json:"jid"`
}

type GroupInfoRsp struct {
	Ok       bool     `json:"ok"`
	Error    string   `json:"error"`
	GroupJid string   `json:"groupJid"`
	Metadata Metadata `json:"metadata"`
}

type Metadata struct {
	ID                  string        `json:"id"`
	AddressingMode      string        `json:"addressingMode"`
	Subject             string        `json:"subject"`
	SubjectOwner        string        `json:"subjectOwner"`
	SubjectOwnerPn      string        `json:"subjectOwnerPn"`
	SubjectTime         int64         `json:"subjectTime"`
	Size                int           `json:"size"`
	Creation            int64         `json:"creation"`
	Owner               string        `json:"owner"`
	OwnerPn             string        `json:"ownerPn"`
	OwnerCountryCode    string        `json:"owner_country_code"`
	Desc                string        `json:"desc"`
	DescId              string        `json:"descId"`
	DescOwner           string        `json:"descOwner"`
	DescOwnerPn         string        `json:"descOwnerPn"`
	DescTime            int64         `json:"descTime"`
	Restrict            bool          `json:"restrict"`
	Announce            bool          `json:"announce"`
	IsCommunity         bool          `json:"isCommunity"`
	IsCommunityAnnounce bool          `json:"isCommunityAnnounce"`
	JoinApprovalMode    bool          `json:"joinApprovalMode"`
	MemberAddMode       bool          `json:"memberAddMode"`
	Participants        []Participant `json:"participants"`
}

type Participant struct {
	ID          string  `json:"id"`
	PhoneNumber string  `json:"phoneNumber"`
	Admin       *string `json:"admin"`
}

type GroupCreateRsp struct {
	Ok                  bool     `json:"ok"`
	Error               string   `json:"error"`
	Subject             string   `json:"subject"`
	Participants        []string `json:"participants"`
	InvalidParticipants []string `json:"invalidParticipants"`
	Group               Group    `json:"group"`
}

type Group struct {
	ID                  string        `json:"id"`
	AddressingMode      string        `json:"addressingMode"`
	Subject             string        `json:"subject"`
	SubjectOwner        string        `json:"subjectOwner"`
	SubjectOwnerPn      string        `json:"subjectOwnerPn"`
	SubjectTime         int64         `json:"subjectTime"`
	Size                int           `json:"size"`
	Creation            int64         `json:"creation"`
	Owner               string        `json:"owner"`
	OwnerPn             string        `json:"ownerPn"`
	Restrict            bool          `json:"restrict"`
	Announce            bool          `json:"announce"`
	IsCommunity         bool          `json:"isCommunity"`
	IsCommunityAnnounce bool          `json:"isCommunityAnnounce"`
	JoinApprovalMode    bool          `json:"joinApprovalMode"`
	MemberAddMode       bool          `json:"memberAddMode"`
	Participants        []GroupMember `json:"participants"`
}

type GroupMember struct {
	ID          string  `json:"id"`
	PhoneNumber string  `json:"phoneNumber"`
	Admin       *string `json:"admin"`
}

type GroupCreateContactsRsp struct {
	OK           bool     `json:"ok"`
	Error        string   `json:"error"`
	Subject      string   `json:"subject"`
	Group        Group    `json:"group"`
	Participants []string `json:"participants"`
	Sync         Sync     `json:"sync"`
}

type Sync struct {
	Total   int          `json:"total"`
	Success int          `json:"success"`
	Failed  int          `json:"failed"`
	Results []SyncResult `json:"results"`
}

type SyncResult struct {
	OK    bool   `json:"ok"`
	Phone string `json:"phone"`
	JID   string `json:"jid"`
}

type GroupNameRsp struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	GroupJid string `json:"groupJid"`
	Subject  string `json:"subject"`
}

type GroupDescribeRsp struct {
	OK          bool   `json:"ok"`
	Error       string `json:"error"`
	GroupJid    string `json:"groupJid"`
	Description string `json:"description"`
}

type GroupAnnouncementRsp struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	GroupJid string `json:"groupJid"`
	Setting  string `json:"setting"`
}

type GroupOnlyAdminsEditRsp struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	GroupJid string `json:"groupJid"`
	Setting  string `json:"setting"`
}

type GroupInviteRsp struct {
	OK                     bool         `json:"ok"`
	Error                  string       `json:"error"`
	GroupJID               string       `json:"groupJid"`
	Action                 string       `json:"action"`
	ParticipantJIDs        []string     `json:"participantJids"`
	InvalidParticipantJIDs []string     `json:"invalidParticipantJids"`
	Result                 []ResultItem `json:"result"`
}

type ResultItem struct {
	Status  string  `json:"status"`
	JID     string  `json:"jid"`
	Content Content `json:"content"`
}

type Content struct {
	Tag   string       `json:"tag"`
	Attrs ContentAttrs `json:"attrs"`
}

type ContentAttrs struct {
	JID         string `json:"jid"`
	Type        string `json:"type"`
	PhoneNumber string `json:"phone_number"`
}

type GroupPromoteRsp struct {
	OK                     bool         `json:"ok"`
	Error                  string       `json:"error"`
	GroupJID               string       `json:"groupJid"`
	Action                 string       `json:"action"`
	ParticipantJIDs        []string     `json:"participantJids"`
	InvalidParticipantJIDs []string     `json:"invalidParticipantJids"`
	Result                 []ResultItem `json:"result"`
}

type GroupMakeUrlRsp struct {
	OK         bool   `json:"ok"`
	Error      string `json:"error"`
	GroupJID   string `json:"groupJid"`
	InviteCode string `json:"inviteCode"`
	InviteLink string `json:"inviteLink"`
}

type GroupRevokeUrlRsp struct {
	OK         bool   `json:"ok"`
	Error      string `json:"error"`
	GroupJID   string `json:"groupJid"`
	InviteCode string `json:"inviteCode"`
	InviteLink string `json:"inviteLink"`
}

type GetGroupsResp struct {
	Ok     bool             `json:"ok"`
	Groups map[string]Group `json:"groups"`
}

type GroupLeaveRsp struct {
	Ok bool `json:"ok"`
}

type AccountDisconnectRsp struct {
	Ok bool `json:"ok"`
}

type AccountParamRsp struct {
	Ok             bool        `json:"ok"`
	LoadedInWorker bool        `json:"loadedInWorker"`
	Phone          string      `json:"phone"`
	SessionId      string      `json:"sessionId"`
	Creds          interface{} `json:"creds"`
}

// GenerateUniqueString 使用随机字节+纳秒时间戳生成不重复字符串
func GenerateUniqueString() string {
	// 生成 16 字节随机数
	randomBytes := make([]byte, 5)
	_, _ = rand.Read(randomBytes)
	randomPart := hex.EncodeToString(randomBytes)
	// 附加纳秒时间戳
	timestamp := fmt.Sprintf("%d", time.Now().UnixNano())
	// 组合并返回 (可进一步缩短长度)
	return randomPart + timestamp
}
