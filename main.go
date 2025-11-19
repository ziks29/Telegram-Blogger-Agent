package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"telegram-blogger-agent/agents"
	"telegram-blogger-agent/bot"
	"telegram-blogger-agent/config"

	"google.golang.org/adk/artifact"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/adk/session"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Load configuration
	cfg := config.Load()

	if cfg.GoogleAPIKey == "" {
		log.Fatal("GOOGLE_API_KEY is required")
	}
	if cfg.TelegramBotToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}
	if cfg.TelegramChatID == "" {
		log.Fatal("TELEGRAM_CHAT_ID is required")
	}

	// Create blog pipeline agent
	blogPipeline, err := agents.CreateBlogPipeline(cfg)
	if err != nil {
		log.Fatalf("Failed to create blog pipeline: %v", err)
	}

	// Check if user wants to run Telegram bot mode
	runBotMode := false
	for _, arg := range os.Args[1:] {
		if arg == "bot" {
			runBotMode = true
			break
		}
	}

	if runBotMode {
		// Run Telegram Bot Mode
		log.Println("Starting Telegram Bot mode...")
		botHandler, err := bot.NewHandler(cfg.TelegramBotToken, cfg.TelegramChatID, blogPipeline, false)
		if err != nil {
			log.Fatalf("Failed to create bot handler: %v", err)
		}

		// Handle graceful shutdown
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

		go func() {
			<-sigChan
			log.Println("Received shutdown signal...")
			cancel()
		}()

		// Start bot (blocking)
		if err := botHandler.Start(ctx); err != nil {
			log.Fatalf("Bot error: %v", err)
		}
		log.Println("Bot stopped.")
	} else {
		// Run ADK Web Server Mode (default)
		log.Println("Starting ADK Web Server mode...")

		// Create agent loader (supports multiple agents)
		agentLoader, err := services.NewMultiAgentLoader(blogPipeline)
		if err != nil {
			log.Fatalf("Failed to create agent loader: %v", err)
		}

		// Setup services
		sessionService := session.InMemoryService()
		artifactService := artifact.InMemoryService()

		// Configure ADK server
		adkConfig := &adk.Config{
			ArtifactService: artifactService,
			SessionService:  sessionService,
			AgentLoader:     agentLoader,
		}

		// Launch ADK web server
		launcher := full.NewLauncher()
		err = launcher.Execute(ctx, adkConfig, os.Args[1:])
		if err != nil {
			log.Fatalf("Server failed: %v\n\n%s", err, launcher.CommandLineSyntax())
		}
	}
}
