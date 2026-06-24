package handler

import (
	"net/http"

	"github.com/DemoLiang/mclaw/internal/auth"
	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/DemoLiang/mclaw/internal/middleware"
	"github.com/DemoLiang/mclaw/internal/user"
	"github.com/DemoLiang/mclaw/pkg/db"
	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, ctx *config.ServiceContext) {
	conn := db.New(ctx.Config.DB.DataSource)

	userRepo := user.NewRepo(conn)
	userSvc := user.NewService(userRepo)
	authSvc := auth.NewService(ctx.Config, userSvc)
	authHandler := auth.NewHandler(authSvc)
	userHandler := user.NewHandler(userSvc)

	server.AddRoutes(
		[]rest.Route{
			{Method: http.MethodGet, Path: "/auth/login", Handler: authHandler.LoginURL},
			{Method: http.MethodGet, Path: "/auth/callback", Handler: authHandler.Callback},
			{Method: http.MethodPost, Path: "/auth/refresh", Handler: authHandler.Refresh},
		},
	)

	protectedRoutes := []rest.Route{
		{Method: http.MethodGet, Path: "/auth/me", Handler: authHandler.Me},
		{Method: http.MethodGet, Path: "/users", Handler: userHandler.List},
		{Method: http.MethodGet, Path: "/workspaces", Handler: userHandler.ListWorkspaces},
	}
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{middleware.JWTAuth(ctx.Config.Auth.JWTSecret)},
			protectedRoutes...,
		),
	)
}
