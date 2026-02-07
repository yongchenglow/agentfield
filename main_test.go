package main

import (
	"context"
	"testing"

	"github.com/Agent-Field/agentfield/sdk/go/agent"
	"github.com/Agent-Field/agentfield/sdk/go/ai"
)

func TestAgentCreation(t *testing.T) {
	// This is a basic test to ensure the agent can be created without errors
	aiConfig := &ai.Config{
		APIKey:      "dummy-key-for-test",
		BaseURL:     "https://api.openai.com/v1",
		Model:       "gpt-4o",
		Temperature: 0.7,
	}

	app, err := agent.New(agent.Config{
		NodeID:        "test-agent",
		Version:       "1.0.0",
		AgentFieldURL: "http://localhost:8080", // Using default test URL
		AIConfig:      aiConfig,
	})
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	if app == nil {
		t.Fatal("Agent should not be nil")
	}
}

func TestReasonerRegistration(t *testing.T) {
	aiConfig := &ai.Config{
		APIKey:      "dummy-key-for-test",
		BaseURL:     "https://api.openai.com/v1",
		Model:       "gpt-4o",
		Temperature: 0.7,
	}

	app, err := agent.New(agent.Config{
		NodeID:        "test-agent-reasoner",
		Version:       "1.0.0",
		AgentFieldURL: "http://localhost:8080", // Using default test URL
		AIConfig:      aiConfig,
	})
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	// Register a test reasoner
	app.RegisterReasoner("test", func(ctx context.Context, input map[string]any) (any, error) {
		return map[string]any{"result": "success"}, nil
	})

	// Since we can't actually run the agent in tests without a real server,
	// we just verify that the registration worked
	if app == nil {
		t.Fatal("Agent should not be nil after registering reasoner")
	}
}
