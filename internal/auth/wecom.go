package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/DemoLiang/mclaw/internal/config"
)

type wecomProvider struct {
	cfg config.OAuthProviderConfig
}

func NewWeComProvider(cfg config.OAuthProviderConfig) Provider {
	return &wecomProvider{cfg: cfg}
}

func (p *wecomProvider) Name() string {
	return p.cfg.Name
}

func (p *wecomProvider) BuildAuthURL(state string) string {
	u, _ := url.Parse(p.cfg.AuthURL)
	q := u.Query()
	q.Set("appid", p.cfg.CorpID)
	q.Set("redirect_uri", p.cfg.RedirectURL)
	q.Set("response_type", "code")
	q.Set("scope", "snsapi_privateinfo")
	q.Set("state", state)
	q.Set("agentid", p.cfg.AgentID)
	u.RawQuery = q.Encode()
	return u.String() + "#wechat_redirect"
}

func (p *wecomProvider) ExchangeCode(ctx context.Context, code string) (*OAuthUserInfo, error) {
	tokenURL := fmt.Sprintf("%s?corpid=%s&corpsecret=%s", p.cfg.TokenURL, p.cfg.CorpID, p.cfg.Secret)
	tokenResp, err := http.Get(tokenURL)
	if err != nil {
		return nil, err
	}
	defer tokenResp.Body.Close()
	body, _ := io.ReadAll(tokenResp.Body)
	var token struct {
		AccessToken string `json:"access_token"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, err
	}
	if token.ErrCode != 0 {
		return nil, fmt.Errorf("wecom token error: %s", token.ErrMsg)
	}

	userInfoURL := fmt.Sprintf("%s?access_token=%s&code=%s", p.cfg.UserInfoURL, token.AccessToken, code)
	resp, err := http.Get(userInfoURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ = io.ReadAll(resp.Body)
	var user struct {
		UserID  string `json:"UserId"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	if user.ErrCode != 0 {
		return nil, fmt.Errorf("wecom userinfo error: %s", user.ErrMsg)
	}

	return &OAuthUserInfo{
		SourceUserID: user.UserID,
		Username:     user.UserID,
		Nickname:     user.UserID,
		Departments:  []DeptInfo{},
	}, nil
}
