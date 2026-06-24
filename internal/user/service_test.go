package user

import (
	"context"
	"testing"

	"github.com/DemoLiang/mclaw/pkg/db"
)

func TestCreateOrUpdateUser(t *testing.T) {
	conn := db.New("postgres://mclaw:mclaw@localhost:5432/mclaw_test?sslmode=disable")
	repo := NewRepo(conn)
	svc := NewService(repo)
	ctx := context.Background()

	u := &User{
		Username:     "testuser",
		Nickname:     "Test User",
		Source:       "wecom",
		SourceUserID: "wecom-123",
		Enabled:      true,
		Role:         "user",
	}

	created, err := svc.CreateOrUpdateUser(ctx, u)
	if err != nil {
		t.Fatalf("create user failed: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected user id")
	}

	existing, err := svc.CreateOrUpdateUser(ctx, u)
	if err != nil {
		t.Fatalf("second create failed: %v", err)
	}
	if existing.ID != created.ID {
		t.Fatal("expected same user id")
	}
}
