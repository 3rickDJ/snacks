package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSourceToRepoPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		os       string
	}{
		{
			name:     "unix absolute path",
			input:    "/etc/nginx/nginx.conf",
			expected: "tracked/etc/nginx/nginx.conf",
			os:       "darwin",
		},
		{
			name:     "unix home path",
			input:    "/Users/john/.bashrc",
			expected: "tracked/Users/john/.bashrc",
			os:       "darwin",
		},
		{
			name:     "unix nested path",
			input:    "/var/www/html/index.html",
			expected: "tracked/var/www/html/index.html",
			os:       "linux",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.os != "" && tt.os != runtime.GOOS {
				t.Skipf("skipping %s-only test on %s", tt.os, runtime.GOOS)
			}

			result := SourceToRepoPath(tt.input)
			if result != tt.expected {
				t.Errorf("SourceToRepoPath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRepoToSourcePath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix-only test")
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple path",
			input:    "tracked/etc/hosts",
			expected: "/etc/hosts",
		},
		{
			name:     "nested path",
			input:    "tracked/Users/john/.config/nvim/init.lua",
			expected: "/Users/john/.config/nvim/init.lua",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RepoToSourcePath(tt.input)
			if result != tt.expected {
				t.Errorf("RepoToSourcePath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRoundTripPathConversion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix-only test")
	}

	paths := []string{
		"/etc/nginx/nginx.conf",
		"/var/www/html/index.html",
		"/Users/someone/.bashrc",
		"/tmp/test.conf",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			repoPath := SourceToRepoPath(path)
			restored := RepoToSourcePath(repoPath)
			if restored != path {
				t.Errorf("round trip failed: %q -> %q -> %q", path, repoPath, restored)
			}
		})
	}
}

func TestConfigLoadSave(t *testing.T) {
	// Use a temp dir as home to isolate tests
	tmpDir := t.TempDir()
	edoDir := filepath.Join(tmpDir, ".edo")
	os.MkdirAll(edoDir, 0755)

	// Override EdoDir for testing
	origHome := os.Getenv("HOME")
	t.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	cfg := &Config{
		TrackedFiles: []TrackedFile{
			{
				SourcePath: "/etc/hosts",
				RepoPath:   "tracked/etc/hosts",
				IsTemplate: false,
			},
			{
				SourcePath: "/tmp/app.conf",
				RepoPath:   "tracked/tmp/app.conf",
				IsTemplate: true,
			},
		},
		TemplateValues: TemplateValues{
			"ServerIP": "10.0.0.1",
			"DBHost":   "db.internal",
		},
	}

	// Save
	if err := Save(cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(ConfigPath()); os.IsNotExist(err) {
		t.Fatal("config file was not created")
	}

	// Load
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify tracked files
	if len(loaded.TrackedFiles) != 2 {
		t.Errorf("expected 2 tracked files, got %d", len(loaded.TrackedFiles))
	}

	if loaded.TrackedFiles[0].SourcePath != "/etc/hosts" {
		t.Errorf("expected source_path '/etc/hosts', got %q", loaded.TrackedFiles[0].SourcePath)
	}

	if !loaded.TrackedFiles[1].IsTemplate {
		t.Error("expected second file to be a template")
	}

	// Verify template values preserve case
	if loaded.TemplateValues["ServerIP"] != "10.0.0.1" {
		t.Errorf("expected ServerIP='10.0.0.1', got %q", loaded.TemplateValues["ServerIP"])
	}

	if loaded.TemplateValues["DBHost"] != "db.internal" {
		t.Errorf("expected DBHost='db.internal', got %q", loaded.TemplateValues["DBHost"])
	}
}

func TestConfigLoadNonexistent(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() should not error on missing file, got: %v", err)
	}

	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	if len(cfg.TrackedFiles) != 0 {
		t.Errorf("expected 0 tracked files, got %d", len(cfg.TrackedFiles))
	}
}

func TestIsTracked(t *testing.T) {
	cfg := &Config{
		TrackedFiles: []TrackedFile{
			{SourcePath: "/etc/hosts", RepoPath: "tracked/etc/hosts"},
			{SourcePath: "/tmp/app.conf", RepoPath: "tracked/tmp/app.conf"},
		},
	}

	if !cfg.IsTracked("/etc/hosts") {
		t.Error("expected /etc/hosts to be tracked")
	}

	if cfg.IsTracked("/etc/nginx/nginx.conf") {
		t.Error("expected /etc/nginx/nginx.conf to NOT be tracked")
	}
}

func TestAddRemoveTrackedFile(t *testing.T) {
	cfg := &Config{
		TrackedFiles: []TrackedFile{},
	}

	cfg.AddTrackedFile("/etc/hosts", "tracked/etc/hosts", false)
	if len(cfg.TrackedFiles) != 1 {
		t.Fatalf("expected 1 file, got %d", len(cfg.TrackedFiles))
	}

	cfg.AddTrackedFile("/tmp/app.conf", "tracked/tmp/app.conf", true)
	if len(cfg.TrackedFiles) != 2 {
		t.Fatalf("expected 2 files, got %d", len(cfg.TrackedFiles))
	}

	cfg.RemoveTrackedFile("/etc/hosts")
	if len(cfg.TrackedFiles) != 1 {
		t.Fatalf("expected 1 file after remove, got %d", len(cfg.TrackedFiles))
	}

	if cfg.TrackedFiles[0].SourcePath != "/tmp/app.conf" {
		t.Errorf("wrong file remained: %q", cfg.TrackedFiles[0].SourcePath)
	}
}
