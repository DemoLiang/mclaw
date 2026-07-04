package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/DemoLiang/mclaw/internal/user"
	"github.com/DemoLiang/mclaw/pkg/errors"
	"github.com/DemoLiang/mclaw/pkg/jwtutil"
)

type Service interface {
	GetLoginURL(ctx context.Context, provider string) (string, string, error)
	HandleCallback(ctx context.Context, provider, code, state string) (*LoginResult, error)
	Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
	Me(ctx context.Context, userID int64) (*user.User, error)
}

type LoginResult struct {
	User         *user.User
	AccessToken  string
	RefreshToken string
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type service struct {
	cfg       config.Config
	providers map[string]Provider
	userSvc   user.Service
	stateMu   sync.Mutex
	states    map[string]time.Time
}

func NewService(cfg config.Config, userSvc user.Service) Service {
	providers := make(map[string]Provider)
	for _, p := range cfg.Auth.Providers {
		switch p.Type {
		case "wecom":
			providers[p.Name] = NewWeComProvider(p)
		}
	}
	return &service{
		cfg:       cfg,
		providers: providers,
		userSvc:   userSvc,
		states:    make(map[string]time.Time),
	}
}

func (s *service) GetLoginURL(ctx context.Context, provider string) (string, string, error) {
	p, ok := s.providers[provider]
	if !ok {
		return "", "", errors.New("err.auth.provider_not_found", "provider not found")
	}
	state := randomState()
	s.stateMu.Lock()
	s.cleanupStates()
	s.states[state] = time.Now().Add(5 * time.Minute)
	s.stateMu.Unlock()
	return p.BuildAuthURL(state), state, nil
}

func (s *service) HandleCallback(ctx context.Context, provider, code, state string) (*LoginResult, error) {
	p, ok := s.providers[provider]
	if !ok {
		return nil, errors.New("err.auth.provider_not_found", "provider not found")
	}
	if !s.verifyState(state) {
		return nil, errors.New("err.auth.invalid_state", "invalid state")
	}
	oauthInfo, err := p.ExchangeCode(ctx, code)
	if err != nil {
		return nil, errors.New("err.auth.oauth_failed", err.Error())
	}

	u := &user.User{
		Username:     oauthInfo.Username,
		Nickname:     oauthInfo.Nickname,
		Avatar:       oauthInfo.Avatar,
		Email:        oauthInfo.Email,
		Phone:        oauthInfo.Phone,
		Source:       provider,
		SourceUserID: oauthInfo.SourceUserID,
		Enabled:      true,
		Role:         "user",
	}
	saved, err := s.userSvc.CreateOrUpdateUser(ctx, u)
	if err != nil {
		return nil, err
	}

	for _, dept := range oauthInfo.Departments {
		w, err := s.userSvc.SyncWorkspace(ctx, saved.ID, user.DeptInfo(dept))
		if err != nil {
			return nil, err
		}
		_ = s.userSvc.AddWorkspaceMember(ctx, w.ID, saved.ID, "member")
	}

	accessToken, err := jwtutil.Generate(s.cfg.Auth.JWTSecret, saved.ID, saved.Username, saved.Role, s.cfg.Auth.AccessExpireSec)
	if err != nil {
		return nil, errors.New("err.auth.token_failed", err.Error())
	}
	refreshToken, err := jwtutil.Generate(s.cfg.Auth.JWTSecret, saved.ID, saved.Username, saved.Role, s.cfg.Auth.RefreshExpireSec)
	if err != nil {
		return nil, errors.New("err.auth.token_failed", err.Error())
	}

	return &LoginResult{
		User:         saved,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims, err := jwtutil.Parse(s.cfg.Auth.JWTSecret, refreshToken)
	if err != nil {
		return nil, errors.New("err.auth.invalid_token", "invalid refresh token")
	}
	accessToken, _ := jwtutil.Generate(s.cfg.Auth.JWTSecret, claims.UserID, claims.Username, claims.Role, s.cfg.Auth.AccessExpireSec)
	newRefreshToken, _ := jwtutil.Generate(s.cfg.Auth.JWTSecret, claims.UserID, claims.Username, claims.Role, s.cfg.Auth.RefreshExpireSec)
	return &TokenPair{AccessToken: accessToken, RefreshToken: newRefreshToken}, nil
}

func (s *service) Me(ctx context.Context, userID int64) (*user.User, error) {
	return s.userSvc.GetUser(ctx, userID)
}

func (s *service) verifyState(state string) bool {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	exp, ok := s.states[state]
	if !ok {
		return false
	}
	delete(s.states, state)
	return time.Now().Before(exp)
}

func (s *service) cleanupStates() {
	now := time.Now()
	for st, exp := range s.states {
		if now.After(exp) {
			delete(s.states, st)
		}
	}
}

func randomState() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
