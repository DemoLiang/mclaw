package chat

import (
	"fmt"
	"strings"

	"github.com/DemoLiang/mclaw/internal/kb"
)

func BuildSystemPrompt(agentSystemPrompt string, chunks []kb.Chunk) string {
	var sb strings.Builder
	sb.WriteString(agentSystemPrompt)
	sb.WriteString("\n\nYou have access to the following reference materials:\n")
	for i, c := range chunks {
		sb.WriteString(fmt.Sprintf("\n[Source %d]:\n%s\n", i+1, c.Content))
	}
	sb.WriteString("\nAnswer based on the above references when relevant. Cite the source number if applicable.")
	return sb.String()
}
