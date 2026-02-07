# Agentfield Go SDK Example

This is a basic example demonstrating how to use the Agentfield Go SDK to create an AI-powered agent with dual-mode functionality (service and CLI).

## Prerequisites

- Go 1.21 or later
- An API key for an AI service (such as DeepSeek, OpenAI, etc.)
- AgentField server running locally or accessible remotely

## Setup

1. Install AgentField (follow instructions at https://github.com/Agent-Field/agentfield)
2. Clone this repository
3. Install dependencies:

   ```bash
   go mod tidy
   ```

## Configuration

Create a `.env` file in the root directory with your environment variables:

```bash
AI_API_KEY=your-ai-api-key
AGENTFIELD_URL=http://localhost:8080
AI_BASE_URL=https://api.deepseek.com
AI_MODEL=deepseek-chat
```

Alternatively, you can set environment variables directly:

```bash
export AI_API_KEY="your-ai-api-key"
export AGENTFIELD_URL="http://localhost:8080"
export AI_BASE_URL="https://api.deepseek.com"
export AI_MODEL="deepseek-chat"
```

## Running the Example

Before running the example, make sure your AgentField server is running locally or accessible at the configured AGENTFIELD_URL.

To start the AgentField server:
```bash
af server
```

Then run the agent as a service:

```bash
go run main.go
```

Or explicitly run in service mode:

```bash
go run main.go serve
```

### CLI Mode

The agent supports CLI mode for direct command-line interaction with registered reasoners:

```bash
# List available reasoners
go run main.go list

# Get help
go run main.go help

# Use the greet reasoner
go run main.go greet --set name=John

# Use the summarize reasoner
go run main.go summarize --input '{"text":"Long text to summarize..."}'

# Use the summarize reasoner with input from stdin
echo '{"text":"Some text to summarize"}' | go run main.go summarize

# Use the summarize reasoner with input from file
go run main.go summarize --input-file input.json

# Specify output format (json, pretty, yaml)
go run main.go greet --set name=Jane --output json
```

## Understanding the Example

The example creates an agent with two reasoners:

1. **greet**: Takes a "name" parameter and generates a personalized greeting
2. **summarize**: Takes a "text" parameter and summarizes it in 3 bullet points

Both reasoners use AI to generate responses and return structured output. Both reasoners are enabled for CLI access.

## Environment Variables

- `AI_API_KEY`: Your AI service API key (replaces OPENAI_API_KEY and OPENROUTER_API_KEY)
- `AGENTFIELD_URL`: URL of your AgentField control plane (default: "<http://localhost:8080>")
- `AI_BASE_URL`: Base URL for your AI service API (default: "<https://api.deepseek.com>")
- `AI_MODEL`: Model name to use for AI requests (default: "deepseek-chat")

## CLI Options

- `--set key=value`: Set individual input parameters (repeatable)
- `--input <json>`: Provide input as JSON string
- `--input-file <path>`: Load input from JSON file
- `--output <fmt>`: Output format: json, pretty, yaml (default: pretty)
- `--no-color`: Disable colorized output
- `--help`: Show help information

## Next Steps

- Customize the reasoners to fit your specific use case
- Add more sophisticated AI prompts
- Integrate with external APIs or databases
- Deploy your agent to a serverless platform
