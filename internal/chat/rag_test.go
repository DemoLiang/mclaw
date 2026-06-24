package chat

import (
	"strings"
	"testing"

	"github.com/DemoLiang/mclaw/internal/kb"
)

func TestBuildSystemPrompt(t *testing.T) {
	chunks := []kb.Chunk{{Content: "company address is Beijing"}}
	prompt := BuildSystemPrompt("You are helpful.", chunks)
	if !strings.Contains(prompt, "Beijing") {
		t.Fatal("expected reference content in prompt")
	}
}
