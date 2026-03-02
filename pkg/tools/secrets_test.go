package tools

import (
	"context"
	"testing"

	"github.com/sipeed/picoclaw/pkg/secrets"
)

func TestGetSecretTool_Execute(t *testing.T) {
	workspace := t.TempDir()
	store := secrets.NewSecretStore(workspace)
	store.Set("TEST_KEY", "test_value", secrets.SourceHuman, "")

	tool := NewGetSecretTool(store)

	// Verify tool metadata
	if tool.Name() != "get_secret" {
		t.Fatalf("expected name 'get_secret', got %q", tool.Name())
	}

	// Successful get
	result := tool.Execute(context.Background(), map[string]any{"key": "TEST_KEY"})
	if result.IsError {
		t.Fatalf("expected success, got error: %s", result.ForLLM)
	}
	if !result.Silent {
		t.Fatal("expected silent result")
	}
	if result.ForLLM != "test_value" {
		t.Fatalf("expected 'test_value', got %q", result.ForLLM)
	}

	// Missing key
	result = tool.Execute(context.Background(), map[string]any{"key": "MISSING"})
	if !result.IsError {
		t.Fatal("expected error for missing key")
	}

	// Empty key
	result = tool.Execute(context.Background(), map[string]any{"key": ""})
	if !result.IsError {
		t.Fatal("expected error for empty key")
	}
}

func TestSetSecretTool_Execute(t *testing.T) {
	workspace := t.TempDir()
	store := secrets.NewSecretStore(workspace)

	tool := NewSetSecretTool(store)

	if tool.Name() != "set_secret" {
		t.Fatalf("expected name 'set_secret', got %q", tool.Name())
	}

	// Successful set
	result := tool.Execute(context.Background(), map[string]any{
		"key":   "NEW_KEY",
		"value": "new_value",
		"skill": "viditrend",
	})
	if result.IsError {
		t.Fatalf("expected success, got error: %s", result.ForLLM)
	}
	if !result.Silent {
		t.Fatal("expected silent result")
	}

	// Verify it was stored
	val, ok := store.Get("NEW_KEY")
	if !ok || val != "new_value" {
		t.Fatalf("expected stored value 'new_value', got ok=%v val=%q", ok, val)
	}

	// Missing key
	result = tool.Execute(context.Background(), map[string]any{"value": "v"})
	if !result.IsError {
		t.Fatal("expected error for missing key")
	}

	// Missing value
	result = tool.Execute(context.Background(), map[string]any{"key": "k"})
	if !result.IsError {
		t.Fatal("expected error for missing value")
	}
}
