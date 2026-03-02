package secrets

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sipeed/picoclaw/pkg/fileutil"
)

// SecretSource identifies how a secret was stored.
type SecretSource string

const (
	SourceHuman  SecretSource = "human"
	SourceAgent  SecretSource = "agent"
	SourceSkill  SecretSource = "skill"
	SourceEnv    SecretSource = "env"
	SourceDocker SecretSource = "docker"
	SourceLegacy SecretSource = "legacy"
)

// SecretEntry represents a single stored secret.
type SecretEntry struct {
	Key       string       `json:"key"`
	Value     string       `json:"value"`
	Source    SecretSource `json:"source"`
	Skill     string       `json:"skill,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// secretsFile is the on-disk JSON structure.
type secretsFile struct {
	Version int            `json:"version"`
	Secrets []SecretEntry  `json:"secrets"`
}

// SecretStore is the central secret manager.
type SecretStore struct {
	workspace string
	mu        sync.RWMutex
	cache     *secretsFile
}

// NewSecretStore creates a new SecretStore for the given workspace.
// It auto-migrates legacy plain text secret files on first use.
func NewSecretStore(workspace string) *SecretStore {
	s := &SecretStore{workspace: workspace}
	s.migrateIfNeeded()
	return s
}

func (s *SecretStore) secretsDir() string {
	return filepath.Join(s.workspace, "secrets")
}

func (s *SecretStore) secretsFilePath() string {
	return filepath.Join(s.secretsDir(), "secrets.json")
}

// Get retrieves a secret value by key using the resolution priority:
// 1. Env var PICOCLAW_SECRET_{KEY}
// 2. Docker secrets: /run/secrets/{key} file, then scan /run/secrets/*.env
// 3. Workspace secrets.json
// 4. Legacy: plain text file {workspace}/secrets/{key}
func (s *SecretStore) Get(key string) (string, bool) {
	// 1. Environment variable
	envKey := "PICOCLAW_SECRET_" + toEnvName(key)
	if v, ok := os.LookupEnv(envKey); ok {
		return v, true
	}

	// 2. Docker secrets
	if v, ok := s.getDockerSecret(key); ok {
		return v, true
	}

	// 3. secrets.json
	s.mu.RLock()
	defer s.mu.RUnlock()
	sf := s.loadFile()
	for _, e := range sf.Secrets {
		if strings.EqualFold(e.Key, key) {
			return e.Value, true
		}
	}

	// 4. Legacy plain text file
	legacyPath := filepath.Join(s.secretsDir(), key)
	if data, err := os.ReadFile(legacyPath); err == nil {
		v := strings.TrimSpace(string(data))
		if v != "" {
			return v, true
		}
	}

	return "", false
}

// Set stores a secret value in secrets.json.
func (s *SecretStore) Set(key, value string, source SecretSource, skill string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf := s.loadFile()
	now := time.Now().UTC()

	found := false
	for i := range sf.Secrets {
		if strings.EqualFold(sf.Secrets[i].Key, key) {
			sf.Secrets[i].Value = value
			sf.Secrets[i].Source = source
			sf.Secrets[i].Skill = skill
			sf.Secrets[i].UpdatedAt = now
			found = true
			break
		}
	}

	if !found {
		sf.Secrets = append(sf.Secrets, SecretEntry{
			Key:       key,
			Value:     value,
			Source:    source,
			Skill:     skill,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	return s.saveFile(sf)
}

// Delete removes a secret from secrets.json.
func (s *SecretStore) Delete(key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf := s.loadFile()
	filtered := make([]SecretEntry, 0, len(sf.Secrets))
	deleted := false
	for _, e := range sf.Secrets {
		if strings.EqualFold(e.Key, key) {
			deleted = true
			continue
		}
		filtered = append(filtered, e)
	}

	if !deleted {
		return false, nil
	}

	sf.Secrets = filtered
	return true, s.saveFile(sf)
}

// List returns metadata for all stored secrets (no values).
func (s *SecretStore) List() []SecretEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sf := s.loadFile()
	result := make([]SecretEntry, len(sf.Secrets))
	for i, e := range sf.Secrets {
		result[i] = SecretEntry{
			Key:       e.Key,
			Source:    e.Source,
			Skill:     e.Skill,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			// Value intentionally omitted
		}
	}
	return result
}

// Keys returns just the secret key names (for system prompt).
func (s *SecretStore) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sf := s.loadFile()
	keys := make([]string, len(sf.Secrets))
	for i, e := range sf.Secrets {
		keys[i] = e.Key
	}
	return keys
}

// Has returns true if the key exists via any resolution source.
func (s *SecretStore) Has(key string) bool {
	_, ok := s.Get(key)
	return ok
}

// loadFile reads secrets.json from disk (caller must hold lock).
func (s *SecretStore) loadFile() *secretsFile {
	if s.cache != nil {
		return s.cache
	}

	sf := &secretsFile{Version: 1}
	data, err := os.ReadFile(s.secretsFilePath())
	if err != nil {
		s.cache = sf
		return sf
	}

	if err := json.Unmarshal(data, sf); err != nil {
		s.cache = &secretsFile{Version: 1}
		return s.cache
	}

	s.cache = sf
	return sf
}

// saveFile writes secrets.json atomically (caller must hold write lock).
func (s *SecretStore) saveFile(sf *secretsFile) error {
	sf.Version = 1
	data, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal secrets: %w", err)
	}

	if err := fileutil.WriteFileAtomic(s.secretsFilePath(), data, 0o600); err != nil {
		return fmt.Errorf("failed to write secrets file: %w", err)
	}

	s.cache = sf
	return nil
}

// getDockerSecret checks Docker secrets at /run/secrets/.
func (s *SecretStore) getDockerSecret(key string) (string, bool) {
	// Direct file: /run/secrets/{key}
	data, err := os.ReadFile(filepath.Join("/run/secrets", key))
	if err == nil {
		return strings.TrimSpace(string(data)), true
	}

	// Scan .env files in /run/secrets/ for KEY=VALUE
	envFiles, _ := filepath.Glob("/run/secrets/*.env")
	for _, ef := range envFiles {
		if v, ok := scanEnvFile(ef, key); ok {
			return v, true
		}
	}

	return "", false
}

// scanEnvFile scans a .env file for KEY=VALUE matching the given key.
func scanEnvFile(path, key string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), key) {
			return strings.TrimSpace(parts[1]), true
		}
	}
	return "", false
}

// migrateIfNeeded imports secrets from all sources into secrets.json
// if secrets.json doesn't exist yet. Sources: legacy plain text files,
// Docker secrets (/run/secrets/ files and .env files).
func (s *SecretStore) migrateIfNeeded() {
	if _, err := os.Stat(s.secretsFilePath()); err == nil {
		return // secrets.json already exists
	}

	sf := &secretsFile{Version: 1}
	now := time.Now().UTC()
	seen := make(map[string]bool)

	addSecret := func(key, value string, source SecretSource) {
		keyLower := strings.ToLower(key)
		if seen[keyLower] || value == "" {
			return
		}
		seen[keyLower] = true
		sf.Secrets = append(sf.Secrets, SecretEntry{
			Key:       key,
			Value:     value,
			Source:    source,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	// 1. Docker secrets: /run/secrets/*.env files (KEY=VALUE format)
	envFiles, _ := filepath.Glob("/run/secrets/*.env")
	for _, ef := range envFiles {
		scanEnvFileAll(ef, func(key, value string) {
			addSecret(key, value, SourceDocker)
		})
	}

	// 2. Docker secrets: direct files in /run/secrets/ (non-.env)
	dockerEntries, _ := os.ReadDir("/run/secrets")
	for _, entry := range dockerEntries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".env") {
			continue
		}
		data, err := os.ReadFile(filepath.Join("/run/secrets", entry.Name()))
		if err != nil {
			continue
		}
		addSecret(entry.Name(), strings.TrimSpace(string(data)), SourceDocker)
	}

	// 3. Legacy plain text files in {workspace}/secrets/
	dir := s.secretsDir()
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".env") || strings.HasPrefix(name, ".") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		addSecret(name, strings.TrimSpace(string(data)), SourceLegacy)
	}

	if len(sf.Secrets) > 0 {
		s.mu.Lock()
		defer s.mu.Unlock()
		_ = s.saveFile(sf) // best-effort migration
	}
}

// scanEnvFileAll scans a .env file and calls fn for each KEY=VALUE pair.
func scanEnvFileAll(path string, fn func(key, value string)) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if key != "" && value != "" {
				fn(key, value)
			}
		}
	}
}

// toEnvName converts a secret key to environment variable suffix format.
// Uppercases and replaces hyphens with underscores.
func toEnvName(key string) string {
	return strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
}
