package agents

import (
	"fmt"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
)

// CreateLanguageDetector creates an agent that detects the language of user input
func CreateLanguageDetector(llm model.LLM) (agent.Agent, error) {
	langDetector, err := llmagent.New(llmagent.Config{
		Name:      "language_detector",
		Model:     llm,
		OutputKey: "language_info",
		Instruction: `You detect the language of user input.
Respond ONLY as JSON:
{
  "language_code": "ru" | "en" | "de" | "es" | "fr" | "other",
  "language_name": "Russian" | "English" | "German" | "Spanish" | "French" | "Other"
}`,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create language detector: %w", err)
	}

	return langDetector, nil
}
