package secrets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSecretStore_SetAndGet(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	err := store.Set("MY_KEY", "my_value", SourceHuman, "")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, ok := store.Get("MY_KEY")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if val != "my_value" {
		t.Fatalf("expected 'my_value', got %q", val)
	}
}

func TestSecretStore_GetNotFound(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	_, ok := store.Get("NONEXISTENT")
	if ok {
		t.Fatal("expected key not to exist")
	}
}

func TestSecretStore_Update(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("KEY", "v1", SourceHuman, "")
	store.Set("KEY", "v2", SourceAgent, "myskill")

	val, ok := store.Get("KEY")
	if !ok || val != "v2" {
		t.Fatalf("expected 'v2', got %q (ok=%v)", val, ok)
	}

	entries := store.List()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Source != SourceAgent {
		t.Fatalf("expected source 'agent', got %q", entries[0].Source)
	}
}

func TestSecretStore_Delete(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("KEY", "val", SourceHuman, "")

	deleted, err := store.Delete("KEY")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if !deleted {
		t.Fatal("expected key to be deleted")
	}

	_, ok := store.Get("KEY")
	if ok {
		t.Fatal("expected key to not exist after delete")
	}

	// Delete non-existent
	deleted, _ = store.Delete("NOPE")
	if deleted {
		t.Fatal("expected false for non-existent key")
	}
}

func TestSecretStore_List(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("A", "va", SourceHuman, "")
	store.Set("B", "vb", SourceAgent, "skill1")

	entries := store.List()
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// Values should be omitted in list
	for _, e := range entries {
		if e.Value != "" {
			t.Fatalf("expected empty value in list, got %q", e.Value)
		}
	}
}

func TestSecretStore_Keys(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("X", "1", SourceHuman, "")
	store.Set("Y", "2", SourceHuman, "")

	keys := store.Keys()
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
}

func TestSecretStore_EnvOverride(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("MY_TOKEN", "from_file", SourceHuman, "")

	t.Setenv("PICOCLAW_SECRET_MY_TOKEN", "from_env")

	val, ok := store.Get("MY_TOKEN")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if val != "from_env" {
		t.Fatalf("expected 'from_env', got %q", val)
	}
}

func TestSecretStore_LegacyFile(t *testing.T) {
	workspace := t.TempDir()
	secretsDir := filepath.Join(workspace, "secrets")
	os.MkdirAll(secretsDir, 0o755)

	// Create a legacy plain text secret file
	os.WriteFile(filepath.Join(secretsDir, "my_token"), []byte("legacy_value\n"), 0o600)

	store := NewSecretStore(workspace)

	// Should be migrated into secrets.json
	val, ok := store.Get("my_token")
	if !ok {
		t.Fatal("expected legacy key to exist after migration")
	}
	if val != "legacy_value" {
		t.Fatalf("expected 'legacy_value', got %q", val)
	}

	// Verify it was migrated (exists in List)
	entries := store.List()
	found := false
	for _, e := range entries {
		if e.Key == "my_token" && e.Source == SourceLegacy {
			found = true
		}
	}
	if !found {
		t.Fatal("expected migrated entry with source 'legacy'")
	}
}

func TestSecretStore_MigrationSkipsJSON(t *testing.T) {
	workspace := t.TempDir()
	secretsDir := filepath.Join(workspace, "secrets")
	os.MkdirAll(secretsDir, 0o755)

	// Create a JSON file that should be skipped
	os.WriteFile(filepath.Join(secretsDir, "config.json"), []byte(`{"key":"val"}`), 0o600)
	// Create a real secret
	os.WriteFile(filepath.Join(secretsDir, "token"), []byte("abc"), 0o600)

	store := NewSecretStore(workspace)

	entries := store.List()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry (skipping .json), got %d", len(entries))
	}
	if entries[0].Key != "token" {
		t.Fatalf("expected key 'token', got %q", entries[0].Key)
	}
}

func TestSecretStore_CaseInsensitiveGet(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("My_Token", "val", SourceHuman, "")

	val, ok := store.Get("my_token")
	if !ok || val != "val" {
		t.Fatalf("expected case-insensitive match, got ok=%v val=%q", ok, val)
	}
}

func TestSecretStore_Persistence(t *testing.T) {
	workspace := t.TempDir()

	// Create and populate
	store1 := NewSecretStore(workspace)
	store1.Set("PERSIST", "value", SourceHuman, "")

	// Create new store from same workspace
	store2 := NewSecretStore(workspace)
	val, ok := store2.Get("PERSIST")
	if !ok || val != "value" {
		t.Fatalf("expected persisted value, got ok=%v val=%q", ok, val)
	}
}

func TestSecretStore_Has(t *testing.T) {
	workspace := t.TempDir()
	store := NewSecretStore(workspace)

	store.Set("EXISTS", "v", SourceHuman, "")

	if !store.Has("EXISTS") {
		t.Fatal("expected Has to return true")
	}
	if store.Has("NOPE") {
		t.Fatal("expected Has to return false")
	}
}

func TestToEnvName(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"my_token", "MY_TOKEN"},
		{"my-token", "MY_TOKEN"},
		{"MyToken", "MYTOKEN"},
	}
	for _, tt := range tests {
		got := toEnvName(tt.input)
		if got != tt.want {
			t.Errorf("toEnvName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
