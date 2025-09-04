package getui

import (
	"context"
	"errors"

	"github.com/mitchellh/mapstructure"
)

type Message struct {
	GroupName   *string      `json:"group_name,omitempty"`   // 任务组名。多个消息任务可以用同一个任务组名，后续可根据任务组名查询推送情况（长度限制100字符，且不能含有特殊符号）只允许填写数字、字母、横杠、下划线
	Settings    *Settings    `json:"settings,omitempty"`     // 推送条件设置
	PushMessage PushMessage  `json:"push_message"`           // 个推推送消息参数
	PushChannel *PushChannel `json:"push_channel,omitempty"` // 厂商推送消息参数，包含ios消息参数，android厂商消息参数，详细内容见push_channel
}

type Push struct {
	Message
	RequestId string   `json:"request_id"` // 请求唯一标识号，10-32位之间；如果request_id重复，会导致消息丢失
	Audience  Audience `json:"audience"`   // 推送目标用户，详细解释见下方audience说明
}

const (
	Push_Successed_Offline = "successed_offline" // 离线下发(包含厂商通道下发)
	Push_Successed_Online  = "successed_online"  // 在线下发
	Push_Successed_Ignore  = "successed_ignore"  // 最近90天内不活跃用户不下发
)

func (g *Getui) SinglePushByCid(ctx context.Context, body Push) (data map[string]map[string]string, err error) {
	// 向单个用户推送消息，可根据cid指定用户
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/single/cid")

	if err != nil {
		return
	}

	if result.Code != 0 {
		err = NewError(result.Code, result.Msg)
		return
	}
	if resp.IsError() {
		err = errors.New(resp.Status())
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) SinglePushByAlias(ctx context.Context, body Push) (data map[string]map[string]string, err error) {
	// 通过别名推送消息
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/single/alias")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

type BatchPush struct {
	IsAsync *bool  `json:"is_async,omitempty"`
	MsgList []Push `json:"msg_list"`
}

func (g *Getui) BatchSinglePushByCid(ctx context.Context, body BatchPush) (data map[string]map[string]string, err error) {
	// 通过别名推送消息
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/single/batch/cid")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

func (g *Getui) BatchSinglePushByAlias(ctx context.Context, body BatchPush) (data map[string]map[string]string, err error) {
	// 通过别名推送消息
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/single/batch/alias")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, &data)
	return
}

type taskRespData struct {
	TaskId string `json:"taskid" mapstructure:"taskid"`
}

func (g *Getui) CreateMessage(ctx context.Context, body Message) (data *taskRespData, err error) {
	// 创建消息
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/list/message")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &taskRespData{}
	err = mapstructure.Decode(result.Data, data)
	return
}

type PushBatch struct {
	Audience        Audience `json:"audience"`                    // 推送目标用户，详细解释见下方audience说明
	TaskId          string   `json:"taskid"`                      // 使用创建消息接口返回的taskId，可以多次使用
	IsAsync         *bool    `json:"is_async,omitempty"`          // 是否异步推送，true是异步，false同步。异步推送不会返回data详情
	NeedAliasDetail *bool    `json:"need_alias_detail,omitempty"` // 是否返回别名详情,返回别名详情的前提：is_async=false
}

func (g *Getui) TaskPushByCids(ctx context.Context, body PushBatch) (data map[string]map[string]string, err error) {
	// 对列表中所有cid进行消息推送。调用此接口前需调用创建消息接口设置消息内容。
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/list/cid")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, data)
	return
}

func (g *Getui) TaskPushByalias(ctx context.Context, body PushBatch) (data map[string]map[string]string, err error) {
	//对列表中所有别名进行消息推送。调用此接口前需调用创建消息接口设置消息内容。
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/list/alias")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, data)
	return
}

type PushAll struct {
	Message
	RequestId string `json:"request_id"` // 请求唯一标识号，10-32位之间；如果request_id重复，会导致消息丢失
	Audience  string `json:"audience"`   //推送目标用户该接口audience 对应值为all，表示推送所有用户
}

func (g *Getui) PushAll(ctx context.Context, body PushAll) (data *taskRespData, err error) {
	// 对指定应用的所有用户群发推送消息。支持定时、定速功能
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/all")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &taskRespData{}
	err = mapstructure.Decode(result.Data, data)
	return
}

func (g *Getui) PushByTag(ctx context.Context, body Push) (data *taskRespData, err error) {
	// 对指定应用的符合筛选条件的用户群发推送消息。支持定时、定速功能。
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/tag")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &taskRespData{}
	err = mapstructure.Decode(result.Data, data)
	return
}

func (g *Getui) FastPushByCustomTag(ctx context.Context, body Push) (data *taskRespData, err error) {
	// 根据标签过滤用户并推送。支持定时、定速功能。
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/push/fast_custom_tag")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &taskRespData{}
	err = mapstructure.Decode(result.Data, data)
	return
}

func (g *Getui) StopTask(ctx context.Context, taskId string) (err error) {
	// 对正处于推送状态，或者未接收的消息停止下发（只支持批量推和群推任务）
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Delete("/task/" + taskId)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	return
}

type ScheduleTaskInfo struct {
	CreateTime          string `json:"create_time" mapstructure:"create_time"`
	SendResult          string `json:"send_result" mapstructure:"send_result"`
	TransmissionContent string `json:"transmission_content" mapstructure:"transmission_content"`
	PushTime            string `json:"push_time" mapstructure:"push_time"`
}

func (g *Getui) GetScheduleTask(ctx context.Context, taskId string) (data map[string]ScheduleTaskInfo, err error) {
	// 支持在推送完定时任务之后，查看定时任务状态，定时任务是否发送成功。
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/task/schedule/" + taskId)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	err = mapstructure.Decode(result.Data, data)
	return
}

func (g *Getui) DelScheduleTask(ctx context.Context, taskId string) (err error) {
	// 用来删除还未下发的任务，删除后定时任务不再触发(距离下发还有一分钟的任务，将无法删除，后续可以调用停止任务接口。)
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Delete("/task/schedule/" + taskId)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	return
}

type TaskDetail struct {
	Time  string `json:"time" mapstructure:"time"`
	Event string `json:"event" mapstructure:"event"`
}
type TaskDetailData struct {
	Detail []TaskDetail `json:"detail" mapstructure:"detail"`
}

func (g *Getui) GetTaskDetailByCid(ctx context.Context, taskId, cid string) (data *TaskDetailData, err error) {
	// 调用此接口可以查询某任务下某cid的具体实时推送路径情况
	var result GeTuiResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetError(&result).
		Get("/task/detail/" + cid + "/" + taskId)

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data = &TaskDetailData{}
	err = mapstructure.Decode(result.Data, data)
	return
}
