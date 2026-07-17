package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareMigratesPendingDataDirectoryAndKeepsSource(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "bootstrap.json")
	source := filepath.Join(root, "source")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(filepath.Join(source, "images", "todo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "shirashi.db"), []byte("db"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "images", "todo", "one.png"), []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveBootstrap(configPath, Bootstrap{DataDir: source, PendingDataDir: target}); err != nil {
		t.Fatal(err)
	}

	got, err := prepareAt(configPath, source)
	if err != nil {
		t.Fatal(err)
	}
	if got.DataDir != target || got.RestartPending || got.PendingDataDir != "" {
		t.Fatalf("state = %#v", got)
	}
	for _, path := range []string{filepath.Join(source, "shirashi.db"), filepath.Join(target, "shirashi.db"), filepath.Join(target, "images", "todo", "one.png")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s: %v", path, err)
		}
	}
	config, err := loadBootstrap(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if config.DataDir != target || config.PendingDataDir != "" {
		t.Fatalf("config = %#v", config)
	}
}

func TestPrepareKeepsPendingWhenTargetIsNotEmpty(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "bootstrap.json")
	source := filepath.Join(root, "source")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "foreign.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveBootstrap(configPath, Bootstrap{DataDir: source, PendingDataDir: target}); err != nil {
		t.Fatal(err)
	}

	got, err := prepareAt(configPath, source)
	if err != nil {
		t.Fatal(err)
	}
	if got.DataDir != source || !got.RestartPending || got.MigrationError == "" {
		t.Fatalf("state = %#v", got)
	}
	if _, err := os.Stat(filepath.Join(target, "foreign.txt")); err != nil {
		t.Fatal(err)
	}
}
