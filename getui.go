package getui

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

const __base_url = "https://restapi.getui.com/v2"

type GetuiConfig struct {
	AppId        string
	AppKey       string
	MasterSecret string
}

type Option func(*Getui)

type Getui struct {
	baseUrl string
	config  GetuiConfig
	client  *resty.Client
	authMu  sync.RWMutex
	token   *AuthToken
}

func NewClient(c GetuiConfig, options ...Option) *Getui {
	g := Getui{
		config:  c,
		baseUrl: __base_url,
	}
	client := resty.New().
		SetRetryCount(3).
		SetTimeout(5 * time.Second).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(10 * time.Second).
		OnBeforeRequest(g.injectToken).
		AddRetryCondition(g.handle401RetryCondition)
	g.client = client
	for _, option := range options {
		option(&g)
	}
	if g.baseUrl != "" {
		client.SetBaseURL(g.baseUrl + "/" + c.AppId)
	}

	return &g
}

func WithBaseUrl(baseUrl string) Option {
	return func(g *Getui) {
		g.baseUrl = baseUrl
	}
}

// 确保返回一个可用 token，过期时自动刷新
func (g *Getui) GetToken(ctx context.Context) (*AuthToken, error) {
	g.authMu.RLock()
	token := g.token
	g.authMu.RUnlock()

	if token != nil && time.Now().Before(token.ExpireTime) {
		return token, nil
	}

	// 需要更新 token
	g.authMu.Lock()
	defer g.authMu.Unlock()

	// 双重检查，避免重复刷新
	if g.token != nil && time.Now().Before(g.token.ExpireTime) {
		return g.token, nil
	}

	newToken, err := g.Auth(ctx)
	if err != nil {
		return nil, err
	}
	g.token = newToken
	return newToken, nil
}

func (g *Getui) injectToken(_ *resty.Client, req *resty.Request) error {
	// 跳过登录相关接口
	// req.Header.Add("Content-type", "application/json;charset=UTF-8")
	if isAuthRequest(req.Context()) {
		return nil
	}
	if req.Attempt <= 1 && req.Token != "" {
		return nil
	}

	token, err := g.GetToken(req.Context())
	if err != nil {
		return err
	}
	req.Header.Add("token", token.Token)
	return nil
}

func (g *Getui) handle401RetryCondition(resp *resty.Response, err error) bool {
	if isAuthRequest(resp.Request.Context()) {
		return false
	}
	if resp.StatusCode() != http.StatusUnauthorized {
		return false
	}
	var result GeTuiResponse
	if err := json.Unmarshal(resp.Body(), &result); err == nil {
		return false
	}
	// 只处理 code 为 10001 的情况
	if result.Code == 10001 {
		g.authMu.Lock()
		g.token = nil
		g.authMu.Unlock()
		resp.Request.Header.Del("token")
		return true // 触发重试
	}
	return false
}
