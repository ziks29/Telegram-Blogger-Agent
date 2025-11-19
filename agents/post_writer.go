package agents

import (
	"fmt"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
)

// CreatePostWriter creates an agent that writes Telegram-style posts
func CreatePostWriter(llm model.LLM) (agent.Agent, error) {
	writer, err := llmagent.New(llmagent.Config{
		Name:      "post_writer",
		Model:     llm,
		OutputKey: "post_raw_text",
		Instruction: `You write Telegram-style posts.
Use the post_idea from state.
Post must be 1200-1600 characters, personal tone.
Respond ONLY as JSON:
{
  "title": "final title",
  "body": "final post text"
}`,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create post writer: %w", err)
	}

	return writer, nil
}
