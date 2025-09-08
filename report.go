package getui

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mitchellh/mapstructure"
)

func (g *Getui) GetPushReportByTaskIds(ctx context.Context, taskids []string, needGetuiByBrand *bool, actionId ...string) (data map[string]any, err error) {
	// 查询推送数据，可查询近 90 天内的数据
	if len(taskids) <= 0 {
		return
	}
	base := "/report/push/task/" + strings.Join(taskids, ",")
	u, err := url.Parse(base)
	if err != nil {
		return
	}
	q := u.Query()
	if needGetuiByBrand != nil {
		q.Set("needGetuiByBrand", strconv.FormatBool(*needGetuiByBrand))
	}
	if len(actionId) > 0 {
		q.Set("actionIdList", strings.Join(actionId, ","))
	}
	u.RawQuery = q.Encode()
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get(u.String())

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) GetPushReportByGroupName(ctx context.Context, groupName string, needGetuiByBrand *bool, startDate, endDate *time.Time) (data map[string]any, err error) {
	// 根据任务组名查询推送结果，可查询近 70 天内的数据
	base := "/report/push/task_group/" + groupName
	u, err := url.Parse(base)
	if err != nil {
		return
	}
	q := u.Query()
	if needGetuiByBrand != nil {
		q.Set("needGetuiByBrand", strconv.FormatBool(*needGetuiByBrand))
	}
	if startDate != nil {
		q.Set("startDate", startDate.Format(time.DateOnly))
	}
	if endDate != nil {
		q.Set("endDate", endDate.Format(time.DateOnly))
	}
	u.RawQuery = q.Encode()
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get(u.String())

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) GetPushReportDetailByTaskId(ctx context.Context, taskid ...string) (data map[string]any, err error) {
	// 获取推送实时结果
	if len(taskid) <= 0 {
		return
	}
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/report/push/task/" + strings.Join(taskid, ",") + "/detail")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) GetPushReportByDate(ctx context.Context, date time.Time, needGetuiByBrand *bool) (data map[string]any, err error) {
	// 获取单日推送数据
	base := "/report/push/date/" + date.Format(time.DateOnly)
	u, err := url.Parse(base)
	if err != nil {
		return
	}
	q := u.Query()
	if needGetuiByBrand != nil {
		q.Set("needGetuiByBrand", strconv.FormatBool(*needGetuiByBrand))
	}
	u.RawQuery = q.Encode()
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get(u.String())

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) GetPushReportCount(ctx context.Context, date time.Time, needGetuiByBrand *bool) (data map[string]map[string]any, err error) {
	// 查询应用当日可推送量和推送余量
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/report/push/count")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

type userReportItem struct {
	AccumulativeNum int `json:"accumulative_num" mapstructure:"accumulative_num"` // 累计注册用户数
	RegisterNum     int `json:"register_num" mapstructure:"register_num"`         // 注册用户数
	ActiveNum       int `json:"active_num" mapstructure:"active_num"`             // 活跃用户数
	OnlineNum       int `json:"online_num" mapstructure:"online_num"`             // 在线用户数
}

func (g *Getui) GetUserReportByDate(ctx context.Context, date time.Time) (data map[string]userReportItem, err error) {
	// 查询应用当日可推送量和推送余量
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/report/user/date/" + date.Format(time.DateOnly))

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

type onlineUserReport struct {
	OnlineStatics map[string]int64 `json:"online_statics" mapstructure:"online_statics"` // 在线用户统计数据
}

func (g *Getui) GetOnlineUserReport(ctx context.Context) (data *onlineUserReport, err error) {
	// 获取24个小时在线用户数
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/report/online_user")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &onlineUserReport{}
	err = mapstructure.Decode(result.Data, &data)
	return
}
