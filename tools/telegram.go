package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type TelegramPublisher struct {
	BotToken string
	ChatID   string
}

type TelegramMessage struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

type TelegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description,omitempty"`
	Result      struct {
		MessageID int `json:"message_id"`
	} `json:"result,omitempty"`
}

func NewTelegramPublisher(botToken, chatID string) *TelegramPublisher {
	return &TelegramPublisher{
		BotToken: botToken,
		ChatID:   chatID,
	}
}

func (tp *TelegramPublisher) PublishPost(postTitle, postBody string) (string, error) {
	// Format message with Markdown
	message := fmt.Sprintf("📝 *%s*\n\n%s", postTitle, postBody)

	// Prepare request
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", tp.BotToken)

	payload := TelegramMessage{
		ChatID:    tp.ChatID,
		Text:      message,
		ParseMode: "Markdown",
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Send request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var telegramResp TelegramResponse
	if err := json.Unmarshal(body, &telegramResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if !telegramResp.OK {
		return "", fmt.Errorf("telegram API error: %s", telegramResp.Description)
	}

	return fmt.Sprintf("✅ Published to chat %s! Message ID: %d",
		tp.ChatID, telegramResp.Result.MessageID), nil
}
