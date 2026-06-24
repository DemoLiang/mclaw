package auth

import "context"

type OAuthUserInfo struct {
	SourceUserID string
	Username     string
	Nickname     string
	Avatar       string
	Email        string
	Phone        string
	Departments  []DeptInfo
}

type DeptInfo struct {
	ID       string
	Name     string
	ParentID string
}

type Provider interface {
	Name() string
	BuildAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*OAuthUserInfo, error)
}
