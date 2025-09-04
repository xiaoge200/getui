package getui

import (
	"context"
	"strings"

	"github.com/mitchellh/mapstructure"
)

const (
	ONLINE_STATUS  = "online"
	OFFLINE_STATUS = "offline"
)

type CidAlias struct {
	Cid   string `json:"cid,omitempty" mapstructure:"cid"`
	Alias string `json:"alias,omitempty" mapstructure:"alias"`
}

func (g *Getui) BindCidAlias(ctx context.Context, dataList []CidAlias) (err error) {
	// 绑定别名
	if len(dataList) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(dataList).
		SetResult(&result).
		SetError(&result).
		Post("/user/alias")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	return
}

func (g *Getui) GetAliasByCid(ctx context.Context, cid string) (data *CidAlias, err error) {
	// 根据cid查询别名
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/user/alias/cid/" + cid)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	data = &CidAlias{}
	err = mapstructure.Decode(result.Data, &data)
	return
}

type Cids struct {
	Cid []string `json:"cid" mapstructure:"cid"`
}

func (g *Getui) GetCidByAlias(ctx context.Context, alias string) (data *Cids, err error) {
	// 根据别名查询cid
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/user/cid/alias/" + alias)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	data = &Cids{}
	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) BatchUnBindCidAlias(ctx context.Context, dataList []CidAlias) (err error) {
	// 批量解除别名与cid的关系
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Delete("/user/alias")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	return
}

func (g *Getui) UnBindCidByAlias(ctx context.Context, alias string) (err error) {
	// 解绑所有与该别名绑定的cid
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Delete("/user/alias/" + alias)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	return
}

type CustomTags struct {
	CustomTag []string `json:"custom_tag" mapstructure:"custom_tag"`
}

func (g *Getui) BindCidTag(ctx context.Context, cid string, body CustomTags) (err error) {
	// 一个用户绑定一批标签，此操作为覆盖操作，会删除历史绑定的标签；
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/user/custom_tag/cid/" + cid)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	return
}

func (g *Getui) BatchBindCidTag(ctx context.Context, customTag string, body Cids) (data map[string]string, err error) {
	// 一批用户绑定一个标签，此接口为增量
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/user/custom_tag/batch/" + customTag)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) BatchUnBindCidTag(ctx context.Context, customTag string, body Cids) (data map[string]string, err error) {
	// 解绑用户的某个标签属性，不影响其它标签
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Delete("/user/custom_tag/batch/" + customTag)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) GetTagByCid(ctx context.Context, cid string) (data map[string][]string, err error) {
	// 根据cid查询用户标签列表
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/user/custom_tag/cid/" + cid)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) AddBlck(ctx context.Context, cid ...string) (err error) {
	// 将单个或多个用户加入黑名单，对于黑名单用户在推送过程中会被过滤掉。
	if len(cid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Post("/user/black/cid/" + strings.Join(cid, ","))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	return
}

func (g *Getui) RemoveBlck(ctx context.Context, cid ...string) (err error) {
	// 将单个cid或多个cid用户移出黑名单，对于黑名单用户在推送过程中会被过滤掉的，不会给黑名单用户推送消息
	if len(cid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Delete("/user/black/cid/" + strings.Join(cid, ","))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	return
}

type UserStatus struct {
	LastLoginTime string `json:"last_login_time" mapstructure:"last_login_time"`
	Status        string `json:"status" mapstructure:"status"`
}

func (g *Getui) GetUserStatus(ctx context.Context, cid ...string) (data map[string]UserStatus, err error) {
	// 查询用户的状态
	if len(cid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/user/status/" + strings.Join(cid, ","))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

type DeviceStatusItem struct {
	CidStatus    string `json:"cid_status" mapstructure:"cid_status"`
	DeviceStatus string `json:"device_status" mapstructure:"device_status"`
}

type DeviceStatusData struct {
	GeTuiResponse
	Data DeviceStatusItem `json:"data,omitempty"`
}

func (g *Getui) GetDeviceStatus(ctx context.Context, cid ...string) (data map[string]DeviceStatusData, err error) {
	// 查询设备的状态
	if len(cid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/user/deviceStatus/" + strings.Join(cid, ","))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	mapstructure.Decode(result.Data, &data)
	return
}

type validCid struct {
	ClientAppID        string `mapstructure:"client_app_id" json:"client_app_id"`
	PackageName        string `mapstructure:"package_name" json:"package_name"`
	DeviceToken        string `mapstructure:"device_token" json:"device_token"`
	PhoneType          int    `mapstructure:"phone_type" json:"phone_type"` // 1-安卓 2-iOS
	PhoneModel         string `mapstructure:"phone_model" json:"phone_model"`
	NotificationSwitch bool   `mapstructure:"notification_switch" json:"notification_switch"` // true-打开，false-关闭
	CreateTime         string `mapstructure:"create_time" json:"create_time"`                 // 首次登录时间
	LoginFreq          int    `mapstructure:"login_freq" json:"login_freq"`                   // 100天内的登陆次数
	Brand              string `mapstructure:"brand" json:"brand"`                             // 厂商前缀，如 hw/xm/iphone
}

type UserDetailData struct {
	ValidCids   map[string]validCid `json:"validCids" mapstructure:"validCids"`
	InvalidCids []string            `json:"invalidCids" mapstructure:"invalidCids"`
}

func (g *Getui) GetUserDetail(ctx context.Context, cid ...string) (data *UserDetailData, err error) {
	// 查询用户的信息
	if len(cid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/user/detail/" + strings.Join(cid, ","))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &UserDetailData{}
	err = mapstructure.Decode(result.Data, &data)
	return
}

type Badge struct {
	Badge string `json:"badge" mapstructure:"badge"`
}

func (g *Getui) SetBadgeByCid(ctx context.Context, body Badge, cid ...string) (err error) {
	// 通过cid通知个推服务器当前iOS设备的角标情况。
	if len(cid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/user/badge/cid/" + strings.Join(cid, ","))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	return
}

type GetUserCountItem struct {
	Key     string   `json:"key" mapstructure:"key"`
	Values  []string `json:"values" mapstructure:"values"`
	OptType string   `json:"opt_type" mapstructure:"opt_type"`
}
type GetUserCountReq struct {
	Tag []GetUserCountItem `json:"tag" mapstructure:"tag"`
}

type UserCount struct {
	UserCount int `json:"user_count" mapstructure:"user_count"`
}

func (g *Getui) GetUserCount(ctx context.Context, body GetUserCountReq) (data *UserCount, err error) {
	// 通过指定查询条件来查询满足条件的用户数量
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/user/count")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	data = &UserCount{}
	err = mapstructure.Decode(result.Data, &data)
	return
}

type DtItem struct {
	Cid         string `json:"cid" mapstructure:"cid"`
	DeviceToken string `json:"device_token" mapstructure:"device_token"`
}
type BatchBindCidAndDTReq struct {
	DTList []DtItem `json:"dt_list" mapstructure:"dt_list"`
}

type errorDtItem struct {
	Cid         string `json:"cid" mapstructure:"cid"`
	DeviceToken string `json:"device_token" mapstructure:"device_token"`
	ErrorCode   int    `json:"error_code" mapstructure:"error_code"`
}

type BatchBindCidAndDTData struct {
	ErrorList []errorDtItem `json:"errorList" mapstructure:"errorList"`
}

func (g *Getui) BatchBindCidAndDT(ctx context.Context, _type string, body BatchBindCidAndDTReq) (data *BatchBindCidAndDTData, err error) {
	// 批量绑定或解绑cid和deviceToken的关系；
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/user/bind_dt/" + _type)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}
	data = &BatchBindCidAndDTData{}
	err = mapstructure.Decode(result.Data, &data)
	return
}
