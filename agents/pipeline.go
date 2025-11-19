package agents

import (
	"context"
	"fmt"
	"telegram-blogger-agent/config"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/genai"
)

// CreateBlogPipeline creates the main blog generation and publishing pipeline
func CreateBlogPipeline(cfg *config.Config) (agent.Agent, error) {
	ctx := context.Background()

	// Create model
	llm, err := gemini.NewModel(ctx, cfg.GeminiModel, &genai.ClientConfig{
		APIKey: cfg.GoogleAPIKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini model: %w", err)
	}

	// 1. Language Detector
	langDetector, err := CreateLanguageDetector(llm)
	if err != nil {
		return nil, err
	}

	// 2. News Research Agent
	newsResearch, err := CreateNewsResearchAgent(llm)
	if err != nil {
		return nil, err
	}

	// 3. Idea Refiner
	ideaRefiner, err := CreateIdeaRefiner(llm, newsResearch)
	if err != nil {
		return nil, err
	}

	// 4. Post Writer
	postWriter, err := CreatePostWriter(llm)
	if err != nil {
		return nil, err
	}

	// 5. Telegram Publisher
	telegramPublisher, err := CreateTelegramPublisher(llm, cfg)
	if err != nil {
		return nil, err
	}

	// Create Sequential Pipeline
	pipeline, err := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "blog_pipeline",
			Description: "Blog generation and Telegram publishing pipeline",
			SubAgents: []agent.Agent{
				langDetector,
				ideaRefiner,
				postWriter,
				telegramPublisher,
			},
		},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create pipeline: %w", err)
	}

	return pipeline, nil
}
