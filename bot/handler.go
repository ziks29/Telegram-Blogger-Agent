package bot

import (
	"context"
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/artifact"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

type Handler struct {
	bot             *tgbotapi.BotAPI
	agent           agent.Agent
	runner          *runner.Runner
	sessionService  session.Service
	artifactService artifact.Service
	chatID          string
	debugging       bool
}

func NewHandler(botToken string, defaultChatID string, blogAgent agent.Agent, debug bool) (*Handler, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	bot.Debug = debug

	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Create session and artifact services
	sessionService := session.InMemoryService()
	artifactService := artifact.InMemoryService()

	// Create runner
	runnerInstance, err := runner.New(runner.Config{
		Agent:           blogAgent,
		SessionService:  sessionService,
		ArtifactService: artifactService,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create runner: %w", err)
	}

	return &Handler{
		bot:             bot,
		agent:           blogAgent,
		runner:          runnerInstance,
		sessionService:  sessionService,
		artifactService: artifactService,
		chatID:          defaultChatID,
		debugging:       debug,
	}, nil
}

func (h *Handler) Start(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := h.bot.GetUpdatesChan(u)

	log.Println("Bot is running. Send /start to begin...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping bot...")
			h.bot.StopReceivingUpdates()
			return nil
		case update := <-updates:
			if update.Message == nil {
				continue
			}

			// Handle commands
			if update.Message.IsCommand() {
				h.handleCommand(update.Message)
				continue
			}

			// Handle regular messages
			h.handleMessage(ctx, update.Message)
		}
	}
}

func (h *Handler) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "start":
		welcomeText := `👋 *Welcome to Telegram Blogger Agent!*

This bot helps you create professional blog posts using AI.

*What I can do:*
• 🌍 Detect language automatically (Russian, English, German, Spanish, French)
• 📰 Research latest news on any topic
• ✍️ Generate well-structured blog posts (1200-1600 characters)
• 📱 Publish directly to your Telegram channel

*How to use:*
Just send me any topic or idea, and I'll create a blog post for you!

*Examples:*
• "Write about Bitcoin"
• "Напиши о последних новостях AI"
• "Latest developments in quantum computing"

Let's create something amazing! 🚀`

		msg := tgbotapi.NewMessage(message.Chat.ID, welcomeText)
		msg.ParseMode = "Markdown"
		if _, err := h.bot.Send(msg); err != nil {
			log.Printf("Error sending welcome message: %v", err)
		}

	case "help":
		helpText := `*Available Commands:*

/start - Show welcome message
/help - Show this help message

*How to create a blog post:*
Simply send me your topic or idea as a regular message (not a command).

Example: "Write about artificial intelligence"`

		msg := tgbotapi.NewMessage(message.Chat.ID, helpText)
		msg.ParseMode = "Markdown"
		if _, err := h.bot.Send(msg); err != nil {
			log.Printf("Error sending help message: %v", err)
		}

	default:
		msg := tgbotapi.NewMessage(message.Chat.ID, "Unknown command. Use /help to see available commands.")
		if _, err := h.bot.Send(msg); err != nil {
			log.Printf("Error sending unknown command response: %v", err)
		}
	}
}

func (h *Handler) handleMessage(ctx context.Context, message *tgbotapi.Message) {
	chatID := message.Chat.ID
	userMessage := message.Text

	log.Printf("Received message from %s: %s", message.From.UserName, userMessage)

	// Send "typing" action
	typing := tgbotapi.NewChatAction(chatID, tgbotapi.ChatTyping)
	if _, err := h.bot.Send(typing); err != nil {
		log.Printf("Error sending typing action: %v", err)
	}

	// Send initial response
	processingMsg := tgbotapi.NewMessage(chatID, "🤖 Processing your request...\n⏳ This may take a minute.")
	sentMsg, err := h.bot.Send(processingMsg)
	if err != nil {
		log.Printf("Error sending processing message: %v", err)
	}

	// Create user content
	userContent := genai.NewContentFromText(userMessage, "user")

	// Generate unique IDs for user and session
	userID := fmt.Sprintf("tg_%d", message.From.ID)
	sessionID := fmt.Sprintf("chat_%d", chatID)

	// Create run config
	runConfig := agent.RunConfig{
		StreamingMode: agent.StreamingModeNone,
	}

	// Run the blog pipeline
	var response strings.Builder
	var hasError bool

	for event, err := range h.runner.Run(ctx, userID, sessionID, userContent, runConfig) {
		if err != nil {
			log.Printf("Error during agent run: %v", err)
			errorText := fmt.Sprintf("❌ Error generating blog post:\n%v", err)
			msg := tgbotapi.NewMessage(chatID, errorText)
			if _, err := h.bot.Send(msg); err != nil {
				log.Printf("Error sending error message: %v", err)
			}
			hasError = true
			break
		}

		// Log the event for debugging
		if h.debugging && event != nil {
			log.Printf("Event: %+v", event)
		}

		// Collect text responses from event content
		if event != nil && event.Content != nil && event.Content.Parts != nil {
			for _, part := range event.Content.Parts {
				if part.Text != "" {
					response.WriteString(part.Text)
					response.WriteString("\n")
				}
			}
		}
	}

	if hasError {
		return
	}

	// Delete processing message
	if sentMsg.MessageID != 0 {
		deleteMsg := tgbotapi.NewDeleteMessage(chatID, sentMsg.MessageID)
		if _, err := h.bot.Request(deleteMsg); err != nil {
			log.Printf("Error deleting processing message: %v", err)
		}
	}

	// Build final response message
	var finalResponse strings.Builder
	finalResponse.WriteString("✅ *Blog post created and published!*\n\n")

	if response.Len() > 0 {
		responseText := response.String()
		if len(responseText) > 1000 {
			finalResponse.WriteString(fmt.Sprintf("📝 *Result:*\n%s...\n\n", responseText[:1000]))
		} else {
			finalResponse.WriteString(fmt.Sprintf("📝 *Result:*\n%s\n\n", responseText))
		}
	}

	finalResponse.WriteString("💡 Send me another topic to create more posts!")

	msg := tgbotapi.NewMessage(chatID, finalResponse.String())
	msg.ParseMode = "Markdown"
	if _, err := h.bot.Send(msg); err != nil {
		log.Printf("Error sending result message: %v", err)
	}

	log.Printf("Successfully processed message from %s", message.From.UserName)
}
