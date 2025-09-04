package getui

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/mitchellh/mapstructure"
)

type type_is_auth_key string
type type_is_auth_value bool

const __IS_AUTH_KEY type_is_auth_key = "__is_auth"
const __IS_AUTH_VALUE type_is_auth_value = true

type AuthToken struct {
	ExpireTime time.Time `json:"expire_time" mapstructure:"expire_time"`
	Token      string    `json:"token" mapstructure:"token"`
}

type AuthRespData struct {
	ExpireTime string `json:"expire_time" mapstructure:"expire_time"`
	Token      string `json:"token" mapstructure:"token"`
}

func withAuthContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, __IS_AUTH_KEY, __IS_AUTH_VALUE)
}

func isAuthRequest(ctx context.Context) bool {
	val := ctx.Value(__IS_AUTH_KEY)
	is_auth, ok := val.(type_is_auth_value)
	return ok && is_auth == __IS_AUTH_VALUE
}

func (g *Getui) Auth(ctx context.Context) (token *AuthToken, err error) {
	// 获取鉴权token
	var unixMilli = strconv.FormatInt(time.Now().UnixMilli(), 10)
	var body = map[string]any{
		"sign":      fmt.Sprintf("%x", sha256.Sum256([]byte(g.config.AppKey+unixMilli+g.config.MasterSecret))),
		"timestamp": unixMilli,
		"appkey":    g.config.AppKey,
	}

	var result GeTuiResponse

	resp, err := g.client.R().
		SetContext(withAuthContext(ctx)). // 标记为auth请求
		SetBody(body).
		SetResult(&result).
		SetError(&result).
		Post("/auth")

	if err != nil {
		return
	}

	if err = getRestyError(resp, &result); err != nil {
		return
	}

	data := &AuthRespData{}
	err = mapstructure.Decode(result.Data, data)
	if err != nil {
		return
	}

	t, err := strconv.ParseInt(data.ExpireTime, 10, 64)
	if err != nil {
		return
	}
	token = &AuthToken{
		Token:      data.Token,
		ExpireTime: time.UnixMilli(t),
	}
	return
}

func (g *Getui) UnAuth(ctx context.Context, token *AuthToken) (err error) {
	// 删除鉴权token
	var result GeTuiResponse

	resp, err := g.client.R().
		SetContext(withAuthContext(ctx)). // 标记为auth请求
		SetResult(&result).
		SetError(&result).
		Delete("/auth/" + token.Token)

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
	return
}
