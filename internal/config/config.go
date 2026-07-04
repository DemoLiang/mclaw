package config

import (
	"github.com/zeromicro/go-zero/rest"
)

type contextKey string

const UserIDKey contextKey = "userId"

type Config struct {
	rest.RestConf
	Auth struct {
		JWTSecret        string
		AccessExpireSec  int64
		RefreshExpireSec int64
		Providers        []OAuthProviderConfig
	}
	DB struct {
		DataSource string
	}
	LLM LLMConfig
}

type LLMConfig struct {
	BaseURL        string
	APIKey         string
	ChatModel      string
	EmbeddingModel string
	TimeoutSec     int
}
type OAuthProviderConfig struct {
	Name          string
	Type          string // wecom
	CorpID        string
	AgentID       string
	Secret        string
	RedirectURL   string
	AuthURL       string
	TokenURL      string
	UserInfoURL   string
	UserDetailURL string
	DepartmentURL string
}

type ServiceContext struct {
	Config Config
}

func NewServiceContext(c Config) *ServiceContext {
	return &ServiceContext{Config: c}
}
