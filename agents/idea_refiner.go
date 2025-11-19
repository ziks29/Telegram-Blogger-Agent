package agents

import (
	"fmt"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/agenttool"
)

// CreateIdeaRefiner creates an agent that refines user ideas into structured post outlines
func CreateIdeaRefiner(llm model.LLM, newsAgent agent.Agent) (agent.Agent, error) {
	newsAgentTool := agenttool.New(newsAgent, nil)

	refiner, err := llmagent.New(llmagent.Config{
		Name:      "idea_refiner",
		Model:     llm,
		OutputKey: "post_idea",
		Instruction: `You refine user's idea into a structured post outline.
If user asks for "latest/current/today" news, call news_research_agent first.
Respond ONLY as JSON:
{
  "title": "post title",
  "angle": "1-2 sentences describing focus",
  "outline": ["point 1", "point 2", "point 3"]
}`,
		Tools: []tool.Tool{newsAgentTool},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create idea refiner: %w", err)
	}

	return refiner, nil
}
