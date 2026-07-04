package handler

import (
	"net/http"

	"github.com/DemoLiang/mclaw/internal/agent"
	"github.com/DemoLiang/mclaw/internal/auth"
	"github.com/DemoLiang/mclaw/internal/chat"
	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/DemoLiang/mclaw/internal/kb"
	"github.com/DemoLiang/mclaw/internal/llm"
	"github.com/DemoLiang/mclaw/internal/middleware"
	"github.com/DemoLiang/mclaw/internal/user"
	"github.com/DemoLiang/mclaw/pkg/db"
	"github.com/DemoLiang/mclaw/pkg/filestore"
	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, ctx *config.ServiceContext) {
	conn := db.New(ctx.Config.DB.DataSource)

	userRepo := user.NewRepo(conn)
	userSvc := user.NewService(userRepo)
	authSvc := auth.NewService(ctx.Config, userSvc)
	authHandler := auth.NewHandler(authSvc)

	llmClient := llm.NewClient(ctx.Config.LLM)

	kbRepo := kb.NewRepo(conn)
	kbSvc := kb.NewService(kbRepo, userSvc, filestore.NewLocalStore("data/files"), llmClient)
	kbHandler := kb.NewHandler(kbSvc)

	agentRepo := agent.NewRepo(conn)
	agentSvc := agent.NewService(agentRepo, userSvc, kbSvc)
	agentHandler := agent.NewHandler(agentSvc)

	chatRepo := chat.NewRepo(conn)
	chatSvc := chat.NewService(chatRepo, agentSvc, kbSvc, llmClient, userSvc)
	chatHandler := chat.NewHandler(chatSvc)

	server.AddRoutes(
		[]rest.Route{
			{Method: http.MethodGet, Path: "/auth/login", Handler: authHandler.LoginURL},
			{Method: http.MethodGet, Path: "/auth/callback", Handler: authHandler.Callback},
			{Method: http.MethodPost, Path: "/auth/refresh", Handler: authHandler.Refresh},
		},
	)

	protectedRoutes := []rest.Route{
		{Method: http.MethodGet, Path: "/auth/me", Handler: authHandler.Me},
		{Method: http.MethodPost, Path: "/workspaces", Handler: user.NewHandler(userSvc).CreateWorkspace},
		{Method: http.MethodPost, Path: "/workspaces/:id/members", Handler: user.NewHandler(userSvc).AddMember},
		{Method: http.MethodGet, Path: "/workspaces", Handler: user.NewHandler(userSvc).ListWorkspaces},
		{Method: http.MethodGet, Path: "/users", Handler: user.NewHandler(userSvc).List},
		{Method: http.MethodPost, Path: "/kbs", Handler: kbHandler.Create},
		{Method: http.MethodGet, Path: "/kbs", Handler: kbHandler.List},
		{Method: http.MethodGet, Path: "/kbs/:id", Handler: kbHandler.Get},
		{Method: http.MethodDelete, Path: "/kbs/:id", Handler: kbHandler.Delete},
		{Method: http.MethodPost, Path: "/kbs/:id/acls", Handler: kbHandler.SetACL},
		{Method: http.MethodPost, Path: "/kbs/:id/documents", Handler: kbHandler.UploadDocument},
		{Method: http.MethodGet, Path: "/kbs/:id/documents", Handler: kbHandler.ListDocuments},
		{Method: http.MethodPost, Path: "/kbs/:id/search", Handler: kbHandler.Search},
		{Method: http.MethodPost, Path: "/agents", Handler: agentHandler.Create},
		{Method: http.MethodGet, Path: "/agents", Handler: agentHandler.List},
		{Method: http.MethodGet, Path: "/agents/:id", Handler: agentHandler.Get},
		{Method: http.MethodPut, Path: "/agents/:id", Handler: agentHandler.Update},
		{Method: http.MethodDelete, Path: "/agents/:id", Handler: agentHandler.Delete},
		{Method: http.MethodPost, Path: "/agents/:id/bind-kbs", Handler: agentHandler.BindKBs},
		{Method: http.MethodGet, Path: "/agents/:id/kbs", Handler: agentHandler.ListKBBindings},
		{Method: http.MethodPost, Path: "/conversations", Handler: chatHandler.CreateConversation},
		{Method: http.MethodGet, Path: "/conversations", Handler: chatHandler.ListConversations},
		{Method: http.MethodGet, Path: "/conversations/:id/messages", Handler: chatHandler.ListMessages},
		{Method: http.MethodPost, Path: "/chat/completions", Handler: chatHandler.Chat},
	}

	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{middleware.JWTAuth(ctx.Config.Auth.JWTSecret)},
			protectedRoutes...,
		),
	)
}
