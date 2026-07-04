package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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

	userID, err := p.getUserID(token.AccessToken, code)
	if err != nil {
		return nil, err
	}

	info, err := p.getUserDetail(token.AccessToken, userID)
	if err != nil {
		return nil, err
	}

	deptMap, err := p.listDepartments(token.AccessToken)
	if err != nil {
		deptMap = map[string]string{}
	}

	var departments []DeptInfo
	for _, d := range info.DepartmentIDs {
		name := deptMap[d]
		if name == "" {
			name = d
		}
		departments = append(departments, DeptInfo{ID: d, Name: name})
	}

	return &OAuthUserInfo{
		SourceUserID: userID,
		Username:     userID,
		Nickname:     info.Name,
		Avatar:       info.Avatar,
		Email:        info.Email,
		Phone:        info.Mobile,
		Departments:  departments,
	}, nil
}

func (p *wecomProvider) getUserID(accessToken, code string) (string, error) {
	userInfoURL := fmt.Sprintf("%s?access_token=%s&code=%s", p.cfg.UserInfoURL, accessToken, code)
	resp, err := http.Get(userInfoURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var user struct {
		UserID  string `json:"UserId"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &user); err != nil {
		return "", err
	}
	if user.ErrCode != 0 {
		return "", fmt.Errorf("wecom userinfo error: %s", user.ErrMsg)
	}
	return user.UserID, nil
}

func (p *wecomProvider) getUserDetail(accessToken, userID string) (*wecomUserDetail, error) {
	detailURL := fmt.Sprintf("%s?access_token=%s&userid=%s", p.cfg.UserDetailURL, accessToken, userID)
	resp, err := http.Get(detailURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var detail wecomUserDetail
	if err := json.Unmarshal(body, &detail); err != nil {
		return nil, err
	}
	if detail.ErrCode != 0 {
		return nil, fmt.Errorf("wecom user detail error: %s", detail.ErrMsg)
	}
	return &detail, nil
}

func (p *wecomProvider) listDepartments(accessToken string) (map[string]string, error) {
	url := fmt.Sprintf("%s?access_token=%s", p.cfg.DepartmentURL, accessToken)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		ErrCode    int `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
		Department []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"department"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if result.ErrCode != 0 {
		return nil, fmt.Errorf("wecom department error: %s", result.ErrMsg)
	}
	m := make(map[string]string)
	for _, d := range result.Department {
		m[strconv.Itoa(d.ID)] = d.Name
	}
	return m, nil
}

type wecomUserDetail struct {
	ErrCode       int      `json:"errcode"`
	ErrMsg        string   `json:"errmsg"`
	UserID        string   `json:"userid"`
	Name          string   `json:"name"`
	Avatar        string   `json:"avatar"`
	Email         string   `json:"email"`
	Mobile        string   `json:"mobile"`
	DepartmentIDs []string `json:"department"`
}

func (d *wecomUserDetail) UnmarshalJSON(data []byte) error {
	type alias wecomUserDetail
	aux := &struct {
		Department []json.RawMessage `json:"department"`
		*alias
	}{
		alias: (*alias)(d),
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	for _, raw := range aux.Department {
		s := strings.Trim(string(raw), `"`)
		if s != "" {
			d.DepartmentIDs = append(d.DepartmentIDs, s)
		}
	}
	return nil
}
