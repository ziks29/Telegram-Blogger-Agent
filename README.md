# Telegram Blogger Agent - ADK Go

A standalone Telegram blog post generator powered by Google's Agent Development Kit (ADK) for Go and Gemini AI.

## Features

- 🤖 **Telegram Bot Mode** - Direct messaging via Telegram bot
- 🌐 **ADK Web Server** - Full-stack web UI, REST API, and console modes
- 🔥 **Hot Reload** - Air support for instant code reload during development
- 🌍 Multi-language support (automatic language detection)
- 📰 AI-powered news research with Google Search
- ✍️ Intelligent blog post generation (1200-1600 characters)
- 📱 Automatic publishing to Telegram channels
- 🔄 Sequential agent pipeline architecture
- 💻 Interactive web interface and CLI
- 🔌 REST API for integrations
- 🤝 A2A (Agent-to-Agent) protocol support

## Project Structure

```
telegram-blogger-agent/
├── go.mod                      # Go module definition
├── go.sum                      # Dependency checksums
├── main.go                     # CLI application entry point
├── server.go                   # Web service (optional)
├── .env                        # Environment variables
├── config/
│   └── config.go              # Configuration management
├── agents/
│   └── pipeline.go            # Agent pipeline and orchestration
└── tools/
    └── telegram.go            # Telegram API integration
```

## Setup

### 1. Prerequisites

- Go 1.24.4 or higher (automatically managed)
- Google API Key (for Gemini)
- Telegram Bot Token
- Telegram Chat ID

### 2. Configure Environment

Edit the [.env](.env) file:

```env
GOOGLE_API_KEY=your_google_api_key_here
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=41361615
GEMINI_MODEL=gemini-2.5-flash-lite
```

### 3. Install Dependencies

```bash
go mod download
```

## Usage

### 🤖 Telegram Bot Mode (Recommended for End Users)

Run the bot to receive messages directly via Telegram:

```bash
./blogger-agent.exe bot
```

**How to use:**
1. Start the bot with the command above
2. Open Telegram and find your bot using the token you configured
3. Send `/start` to see what the bot can do
4. Send any topic or idea as a regular message (e.g., "Write about Bitcoin")
5. The bot will generate and publish a blog post automatically!

**Example conversation:**
```
You: /start
Bot: 👋 Welcome to Telegram Blogger Agent!
     This bot helps you create professional blog posts using AI...

You: Write about artificial intelligence
Bot: 🤖 Processing your request...
     ✅ Blog post created and published!
```

Press `Ctrl+C` to stop the bot.

### 🌐 Web UI Mode

Start with interactive web interface:

```bash
./blogger-agent.exe web api webui
```

Then open `http://localhost:8080` in your browser and start chatting with your agent!

### 💻 Console Mode (Interactive CLI)

Run in terminal:

```bash
./blogger-agent.exe console
```

Type your queries directly:
```
> Write about Bitcoin in Russian
> Напиши о последних новостях AI
```

### 🔌 API-Only Mode

REST API server:

```bash
./blogger-agent.exe web api -port=8080
```

Send requests:

```bash
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Write about Bitcoin",
    "agent_name": "blog_pipeline"
  }'
```

### 📖 Full Documentation

See [ADK_WEB_USAGE.md](ADK_WEB_USAGE.md) for complete usage guide.

## Development Mode (Hot Reload) 🔥

### With Makefile (Recommended)

```bash
# Install Air first
make install-air

# Start development with Telegram Bot
make dev-bot

# Or Web UI
make dev

# Or console mode
make dev-console

# Or API only
make dev-api
```

### Manual Air Commands

```bash
# Install Air
go install github.com/air-verse/air@latest

# Web UI with hot reload
air -c .air.web.toml

# Console with hot reload
air

# API with hot reload
air -c .air.api.toml
```

**What happens:**
1. Edit any `.go` file
2. Air detects changes
3. Rebuilds automatically
4. Restarts the server
5. See changes instantly! ⚡

See [AIR_USAGE.md](AIR_USAGE.md) for detailed Air documentation.

## Agent Pipeline

The application uses a sequential agent pipeline:

1. **Language Detector** - Identifies input language
2. **News Research Agent** - Searches for latest news (optional)
3. **Idea Refiner** - Creates structured post outline
4. **Post Writer** - Generates Telegram-style content
5. **Telegram Publisher** - Publishes to channel

## Architecture

### Agents

- [agents/pipeline.go](agents/pipeline.go) - Orchestrates the agent workflow
- Each agent uses Gemini LLM with specific instructions
- Agents communicate through shared state

### Tools

- [tools/telegram.go](tools/telegram.go) - Telegram API client
- Google Search (built-in ADK tool)

### Configuration

- [config/config.go](config/config.go) - Environment management
- Loads from `.env` or system environment variables

## Development

### Build

```bash
go build -o blogger-agent .
```

### Test

```bash
go test ./...
```

### Format Code

```bash
go fmt ./...
```

## Docker Deployment

Create `Dockerfile`:

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go build -o blogger-agent .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/blogger-agent .
COPY .env .
CMD ["./blogger-agent"]
```

Build and run:

```bash
docker build -t telegram-blogger .
docker run --env-file .env telegram-blogger
```

## License

MIT

## Support

For issues and questions, please refer to the [Google ADK documentation](https://google.golang.org/adk).
