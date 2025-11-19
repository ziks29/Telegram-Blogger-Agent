package agents

import (
	"fmt"
	"telegram-blogger-agent/config"
	"telegram-blogger-agent/tools"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// CreateTelegramPublisher creates an agent that publishes blog posts to Telegram
func CreateTelegramPublisher(llm model.LLM, cfg *config.Config) (agent.Agent, error) {
	// Create Telegram tool
	telegramTool := tools.NewTelegramPublisher(
		cfg.TelegramBotToken,
		cfg.TelegramChatID,
	)

	// Define input/output types for the function tool
	type PublishInput struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	type PublishOutput struct {
		Result string `json:"result"`
	}

	// Create handler function
	handler := func(ctx tool.Context, input PublishInput) PublishOutput {
		result, err := telegramTool.PublishPost(input.Title, input.Body)
		if err != nil {
			return PublishOutput{Result: fmt.Sprintf("Error: %v", err)}
		}
		return PublishOutput{Result: result}
	}

	// Create function tool
	publishFunc, err := functiontool.New(
		functiontool.Config{
			Name:        "publish_to_telegram_bot",
			Description: "Publishes a blog post to Telegram channel",
		},
		handler,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create publish function tool: %w", err)
	}

	publisher, err := llmagent.New(llmagent.Config{
		Name:      "telegram_publisher",
		Model:     llm,
		OutputKey: "publication_result",
		Instruction: `You publish blog posts to Telegram.
Extract title and body from post_raw_text in state.
Call publish_to_telegram_bot with both parameters.`,
		Tools: []tool.Tool{publishFunc},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram publisher: %w", err)
	}

	return publisher, nil
}
