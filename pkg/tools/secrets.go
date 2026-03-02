package tools

import (
	"context"
	"fmt"

	"github.com/sipeed/picoclaw/pkg/secrets"
)

// GetSecretTool allows the agent to retrieve secrets by key.
type GetSecretTool struct {
	store *secrets.SecretStore
}

func NewGetSecretTool(store *secrets.SecretStore) *GetSecretTool {
	return &GetSecretTool{store: store}
}

func (t *GetSecretTool) Name() string { return "get_secret" }

func (t *GetSecretTool) Description() string {
	return "Retrieve a secret value by key for inspection or config file generation. For shell commands, prefer using the exec tool's `secrets` parameter instead."
}

func (t *GetSecretTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"key": map[string]any{
				"type":        "string",
				"description": "The secret key to retrieve (e.g., 'VIDITREND_TOKEN', 'vibegigs_api_key')",
			},
		},
		"required": []string{"key"},
	}
}

func (t *GetSecretTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	key, _ := args["key"].(string)
	if key == "" {
		return ErrorResult("key is required")
	}

	value, ok := t.store.Get(key)
	if !ok {
		return ErrorResult(fmt.Sprintf("secret %q not found", key))
	}

	return SilentResult(value)
}

// SetSecretTool allows the agent to store secrets.
type SetSecretTool struct {
	store *secrets.SecretStore
}

func NewSetSecretTool(store *secrets.SecretStore) *SetSecretTool {
	return &SetSecretTool{store: store}
}

func (t *SetSecretTool) Name() string { return "set_secret" }

func (t *SetSecretTool) Description() string {
	return "Store a secret value. Use this to save API keys or tokens received during interactions."
}

func (t *SetSecretTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"key": map[string]any{
				"type":        "string",
				"description": "The secret key name (e.g., 'VIDITREND_TOKEN')",
			},
			"value": map[string]any{
				"type":        "string",
				"description": "The secret value to store",
			},
			"skill": map[string]any{
				"type":        "string",
				"description": "Optional skill name this secret belongs to",
			},
		},
		"required": []string{"key", "value"},
	}
}

func (t *SetSecretTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	key, _ := args["key"].(string)
	if key == "" {
		return ErrorResult("key is required")
	}

	value, _ := args["value"].(string)
	if value == "" {
		return ErrorResult("value is required")
	}

	skill, _ := args["skill"].(string)

	if err := t.store.Set(key, value, secrets.SourceAgent, skill); err != nil {
		return ErrorResult(fmt.Sprintf("failed to store secret: %v", err))
	}

	return SilentResult(fmt.Sprintf("Secret %q stored successfully.", key))
}
