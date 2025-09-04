package getui

import (
	"errors"
	"fmt"

	"github.com/go-resty/resty/v2"
)

var codes = map[int]string{
	-1: "未知错误",
	0:  "成功",
	1:  "失败",
	2:  "服务正在启动",

	301: "	域名错误",

	404: "url错误",
	405: "方法不支持",

	10001: "token错误/失效",
	10002: "appId或ip在黑名单中",
	10003: "每分钟鉴权频率超限",
	10004: "没有查询消息明细的权限",
	10005: "每分钟调用频率超限",

	20001: "参数不合法",
	22001: "定时任务已经执行，无法删除",
	22002: "任务无效或定时任务时间不合法",
	23001: "操作tag失败",

	30000: "没有推送fast_custom_tag的权限",
	30001: "没有修改和删除custom_tag的权限",
	30002: "没有推送定时任务的权限",
	30003: "app/tag 接口无权限，或tag无效",
	30004: "tag每日推送总数超限(VIP用户可根据应用特殊配置)",
	30005: "tag长度超限(tag长度<32字)",
	30006: "fast_custom_tag次数超过每日推送总数限制(VIP用户可根据应用特殊配置)",
	30007: "app/all推送，推送次数超过每日推送总数限制，每日最多推送100次",
	30008: "list推送次数超过每日推送总数限制，每日最多推送2000000次",
	30009: "推送次数超过每日推送总数限制",
	30010: "app/tag 推送次数超过每日推送总数限制，每日最多推送100次，和接口app/all共享限制",
	30011: "设置tag次数超过每日次数限制",
	30012: "修改和删除tag 超过每分钟频率限制，每分钟最多操作5次",
	30013: "推送fast_custom_tag频率超过每分钟频率限制(VIP用户可根据应用特殊配置)",
	30014: "app 推送 频率超过每分钟频率限制，每分钟最多操作5次",
	30015: "list推送 频率超过每分钟频率限制",
	30016: "push/tag tag个数超过限制",
	30017: "没有查询单推实时报表的权限",
	30018: "查询单推实时报表 频率超过每分钟频率限制",
	30019: "系统繁忙，请稍后重试",

	5000: "内部服务器错误",
}

type codeError struct {
	code int
	msg  string
	des  string
}

func NewError(code int, msg string) error {
	des := ""
	if v, ok := codes[code]; ok {
		des = v
	}
	return &codeError{code: code, msg: msg, des: des}
}

func (e *codeError) Error() string {
	return fmt.Sprintf("[%d] %s", e.code, e.msg)
}

func (e *codeError) Code() int {
	return e.code
}

func (e *codeError) Message() string {
	return e.msg
}

func (e *codeError) Description() string {
	return e.des
}

func getRestyError(resp *resty.Response, result *GeTuiResponse) error {
	if result != nil && result.Code != 0 {
		return NewError(result.Code, result.Msg)
	}
	if resp.IsError() {
		return errors.New(resp.Status())
	}
	return nil
}
