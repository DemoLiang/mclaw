package chat

import (
	"context"
	"strings"

	"github.com/DemoLiang/mclaw/internal/agent"
	"github.com/DemoLiang/mclaw/internal/kb"
	"github.com/DemoLiang/mclaw/internal/llm"
	"github.com/DemoLiang/mclaw/internal/user"
	"github.com/DemoLiang/mclaw/pkg/errors"
	"github.com/google/uuid"
)

type Service interface {
	CreateConversation(ctx context.Context, userID, agentID int64) (*Conversation, error)
	ListConversations(ctx context.Context, userID int64) ([]Conversation, error)
	ListMessages(ctx context.Context, userID int64, conversationID string) ([]Message, error)
	Chat(ctx context.Context, userID int64, conversationID, userMessage string, onToken func(string)) error
}

type service struct {
	repo      Repo
	agentSvc  agent.Service
	kbSvc     kb.Service
	llmClient *llm.Client
	userSvc   user.Service
}

func NewService(repo Repo, agentSvc agent.Service, kbSvc kb.Service, llmClient *llm.Client, userSvc user.Service) Service {
	return &service{
		repo:      repo,
		agentSvc:  agentSvc,
		kbSvc:     kbSvc,
		llmClient: llmClient,
		userSvc:   userSvc,
	}
}

func (s *service) CreateConversation(ctx context.Context, userID, agentID int64) (*Conversation, error) {
	a, err := s.agentSvc.Get(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	conv := &Conversation{
		ConversationID: uuid.New().String(),
		UserID:         userID,
		AgentID:        agentID,
		WorkspaceID:    a.WorkspaceID,
		Title:          "New Chat",
	}
	if _, err := s.repo.CreateConversation(ctx, conv); err != nil {
		return nil, err
	}
	return s.repo.GetConversation(ctx, conv.ConversationID)
}

func (s *service) ListConversations(ctx context.Context, userID int64) ([]Conversation, error) {
	return s.repo.ListConversations(ctx, userID)
}

func (s *service) ListMessages(ctx context.Context, userID int64, conversationID string) ([]Message, error) {
	conv, err := s.repo.GetConversation(ctx, conversationID)
	if err != nil || conv.UserID != userID {
		return nil, errors.New("err.chat.not_found", "conversation not found")
	}
	return s.repo.ListMessages(ctx, conversationID)
}

func (s *service) Chat(ctx context.Context, userID int64, conversationID, userMessage string, onToken func(string)) error {
	conv, err := s.repo.GetConversation(ctx, conversationID)
	if err != nil || conv.UserID != userID {
		return errors.New("err.chat.not_found", "conversation not found")
	}
	a, err := s.agentSvc.Get(ctx, userID, conv.AgentID)
	if err != nil {
		return err
	}

	_, _ = s.repo.CreateMessage(ctx, &Message{
		ConversationID: conversationID,
		Role:           "user",
		Content:        userMessage,
		Status:         "completed",
	})

	var chunks []kb.Chunk
	if a.PrimaryKBID != nil {
		chunks, _ = s.kbSvc.Search(ctx, userID, *a.PrimaryKBID, userMessage, 5)
	}

	systemPrompt := BuildSystemPrompt(a.SystemPrompt, chunks)
	messages := []llm.Message{{Role: "system", Content: systemPrompt}}
	history, _ := s.repo.ListMessages(ctx, conversationID)
	for _, m := range history {
		if m.Role == "user" || m.Role == "assistant" {
			messages = append(messages, llm.Message{Role: m.Role, Content: m.Content})
		}
	}

	msgID, _ := s.repo.CreateMessage(ctx, &Message{
		ConversationID: conversationID,
		Role:           "assistant",
		Content:        "",
		Status:         "generating",
		RuntimeModel:   a.ModelName,
	})

	stream, err := s.llmClient.ChatStream(ctx, messages)
	if err != nil {
		_ = s.repo.UpdateMessage(ctx, msgID, "", "failed", 0)
		return errors.New("err.chat.llm_failed", err.Error())
	}

	var full strings.Builder
	for token := range stream {
		full.WriteString(token)
		if onToken != nil {
			onToken(token)
		}
	}

	content := full.String()
	_ = s.repo.UpdateMessage(ctx, msgID, content, "completed", len(content))
	_ = s.repo.UpdateLastActive(ctx, conversationID)

	if len(history) <= 1 {
		title := userMessage
		if len(title) > 20 {
			title = title[:20]
		}
		_ = s.repo.UpdateTitle(ctx, conversationID, title)
	}

	return nil
}
