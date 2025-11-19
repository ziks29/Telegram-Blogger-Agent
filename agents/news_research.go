package agents

import (
	"fmt"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

// CreateNewsResearchAgent creates an agent that researches latest news using Google search
func CreateNewsResearchAgent(llm model.LLM) (agent.Agent, error) {
	newsAgent, err := llmagent.New(llmagent.Config{
		Name:      "news_research_agent",
		Model:     llm,
		OutputKey: "news_context",
		Instruction: `You are a news research assistant.
When user asks for latest news, use google_search to find 3-5 recent articles.
Respond ONLY as JSON:
{
  "topic": "topic name",
  "summary": "2-4 sentences in user's language",
  "bullets": ["point 1", "point 2", "point 3"],
  "sources": ["url1", "url2", "url3"]
}`,
		Tools: []tool.Tool{geminitool.GoogleSearch{}},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create news research agent: %w", err)
	}

	return newsAgent, nil
}
