package main

import (
	"context"
	"log"
	"os"

	"github.com/Agent-Field/agentfield/sdk/go/agent"
	"github.com/Agent-Field/agentfield/sdk/go/ai"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	ctx := context.Background()

	// Configure AI (DeepSeek API)
	aiConfig := &ai.Config{
		APIKey:      os.Getenv("AI_API_KEY"),  // Loaded from .env
		BaseURL:     os.Getenv("AI_BASE_URL"), // Loaded from .env
		Model:       os.Getenv("AI_MODEL"),    // Loaded from .env
		Temperature: 0.7,
		MaxTokens:   2048, // Set a reasonable max_tokens value for DeepSeek API
	}

	// Create agent
	app, err := agent.New(agent.Config{
		NodeID:        "my-agent",
		Version:       "1.0.0",
		AgentFieldURL: os.Getenv("AGENTFIELD_URL"), // Loaded from .env
		AIConfig:      aiConfig,
		CLIConfig: &agent.CLIConfig{
			AppName:        "my-agent",
			AppDescription: "A sample AgentField agent with CLI support",
			HelpPreamble:   "This agent provides AI-powered services via both API and CLI.",
			EnvironmentVars: []string{
				"AI_API_KEY - API key for AI service (loaded from .env)",
				"AGENTFIELD_URL - URL for AgentField control plane (loaded from .env)",
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Register a reasoner
	app.RegisterReasoner("greet", func(ctx context.Context, input map[string]any) (any, error) {
		name := input["name"].(string)

		// Call AI with structured output
		response, err := app.AI(ctx,
			"Generate a personalized greeting for "+name,
			ai.WithTemperature(0.9))
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"message": response.Text(),
			"tokens":  response.Usage.TotalTokens,
		}, nil
	}, agent.WithCLI(), agent.WithDescription("Generate a personalized greeting")) // Enable CLI access for this reasoner

	// Register another example reasoner
	app.RegisterReasoner("summarize", func(ctx context.Context, input map[string]any) (any, error) {
		text := input["text"].(string)

		response, err := app.AI(ctx,
			"Summarize the following text in 3 bullet points: "+text)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"summary": response.Text(),
		}, nil
	}, agent.WithCLI(), agent.WithDescription("Summarize text in 3 bullet points")) // Enable CLI access for this reasoner

	// Initialize and run
	if err := app.Initialize(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Agent initialized successfully. Starting to run...")

	if err := app.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
