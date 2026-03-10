package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/edo/internal/config"
	"github.com/gentleman-programming/edo/internal/repo"
	edotemplate "github.com/gentleman-programming/edo/internal/template"
)

// TestFullWorkflow tests the complete edo workflow:
// init -> add -> commit -> modify -> status -> sync -> commit -> template -> apply -> restore
func TestFullWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// === INIT ===
	r, err := repo.Init()
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	cfg := &config.Config{
		TrackedFiles:   []config.TrackedFile{},
		TemplateValues: config.TemplateValues{},
	}
	config.Save(cfg)
	repo.InitialCommit(r)

	// === ADD ===
	// Create a test file
	testFile := filepath.Join(tmpDir, "myapp.conf")
	originalContent := "server_ip=192.168.1.100\ndb_host=db.internal\nport=8080\n"
	os.WriteFile(testFile, []byte(originalContent), 0644)

	repoPath, err := repo.CopyFileToRepo(testFile)
	if err != nil {
		t.Fatalf("CopyFileToRepo failed: %v", err)
	}

	cfg.AddTrackedFile(testFile, repoPath, false)
	config.Save(cfg)
	repo.StageFile(r, repoPath)
	repo.StageFile(r, config.ConfigFile)

	// === COMMIT ===
	err = repo.Commit(r, "feat: track myapp.conf")
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// === VERIFY TRACKED ===
	cfg, _ = config.Load()
	if !cfg.IsTracked(testFile) {
		t.Error("file should be tracked after add")
	}

	// === MODIFY ON DISK ===
	modifiedContent := "server_ip=10.0.0.1\ndb_host=db.internal\nport=9090\n"
	os.WriteFile(testFile, []byte(modifiedContent), 0644)

	// === VERIFY DIFF ===
	repoFilePath := filepath.Join(config.EdoDir(), repoPath)
	repoData, _ := os.ReadFile(repoFilePath)
	diskData, _ := os.ReadFile(testFile)

	if string(repoData) == string(diskData) {
		t.Error("repo and disk should differ after modification")
	}

	// === SYNC ===
	newRepoPath, err := repo.CopyFileToRepo(testFile)
	if err != nil {
		t.Fatalf("Sync CopyFileToRepo failed: %v", err)
	}
	repo.StageFile(r, newRepoPath)

	// === COMMIT SYNC ===
	err = repo.Commit(r, "chore: sync updated configs")
	if err != nil {
		t.Fatalf("Commit after sync failed: %v", err)
	}

	// Verify repo now matches disk
	repoData, _ = os.ReadFile(repoFilePath)
	if string(repoData) != modifiedContent {
		t.Errorf("repo should match disk after sync, got %q", string(repoData))
	}

	// === TEMPLATE ===
	// Mark as template and create replacements
	cfg, _ = config.Load()
	for i, tf := range cfg.TrackedFiles {
		if tf.SourcePath == testFile {
			cfg.TrackedFiles[i].IsTemplate = true
		}
	}

	replacements := map[string]string{
		"10.0.0.1": "ServerIP",
		"9090":     "Port",
	}
	err = edotemplate.SaveTemplate(testFile, replacements)
	if err != nil {
		t.Fatalf("SaveTemplate failed: %v", err)
	}

	// === SET VALUES ===
	cfg.TemplateValues["ServerIP"] = "172.16.0.50"
	cfg.TemplateValues["Port"] = "3000"
	config.Save(cfg)

	// === APPLY ===
	cfg, _ = config.Load()
	for _, tf := range cfg.TrackedFiles {
		if tf.IsTemplate {
			err = edotemplate.ApplyTemplate(tf, cfg.TemplateValues)
			if err != nil {
				t.Fatalf("ApplyTemplate failed: %v", err)
			}
		}
	}

	// Verify hydrated content
	hydrated, _ := os.ReadFile(testFile)
	hydratedStr := string(hydrated)

	if !containsStr(hydratedStr, "172.16.0.50") {
		t.Error("applied file should contain hydrated ServerIP")
	}
	if !containsStr(hydratedStr, "3000") {
		t.Error("applied file should contain hydrated Port")
	}
	if containsStr(hydratedStr, "10.0.0.1") {
		t.Error("applied file should NOT contain original IP")
	}

	// === RESTORE ===
	// Restore from repo (the synced version, not the hydrated one)
	repoData, _ = os.ReadFile(repoFilePath)
	os.WriteFile(testFile, repoData, 0644)

	restored, _ := os.ReadFile(testFile)
	if string(restored) != modifiedContent {
		t.Errorf("restored file should match repo version, got %q", string(restored))
	}

	// === REMOVE ===
	cfg, _ = config.Load()
	cfg.RemoveTrackedFile(testFile)
	config.Save(cfg)

	cfg, _ = config.Load()
	if cfg.IsTracked(testFile) {
		t.Error("file should not be tracked after remove")
	}
}

// TestMultipleFilesWorkflow tests tracking multiple files simultaneously
func TestMultipleFilesWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	r, _ := repo.Init()
	cfg := &config.Config{
		TrackedFiles:   []config.TrackedFile{},
		TemplateValues: config.TemplateValues{},
	}
	config.Save(cfg)
	repo.InitialCommit(r)

	// Create multiple files
	files := map[string]string{
		filepath.Join(tmpDir, "file1.conf"): "content1",
		filepath.Join(tmpDir, "file2.conf"): "content2",
		filepath.Join(tmpDir, "file3.conf"): "content3",
	}

	for path, content := range files {
		os.WriteFile(path, []byte(content), 0644)
		repoPath, err := repo.CopyFileToRepo(path)
		if err != nil {
			t.Fatalf("CopyFileToRepo(%s) failed: %v", path, err)
		}
		cfg.AddTrackedFile(path, repoPath, false)
		repo.StageFile(r, repoPath)
	}

	config.Save(cfg)
	repo.StageFile(r, config.ConfigFile)
	repo.Commit(r, "feat: track 3 files")

	// Verify all tracked
	cfg, _ = config.Load()
	if len(cfg.TrackedFiles) != 3 {
		t.Errorf("expected 3 tracked files, got %d", len(cfg.TrackedFiles))
	}

	// Modify one, verify diff detection
	os.WriteFile(filepath.Join(tmpDir, "file2.conf"), []byte("modified content2"), 0644)

	repoFile2 := filepath.Join(config.EdoDir(), config.SourceToRepoPath(filepath.Join(tmpDir, "file2.conf")))
	repoData, _ := os.ReadFile(repoFile2)
	diskData, _ := os.ReadFile(filepath.Join(tmpDir, "file2.conf"))

	if string(repoData) == string(diskData) {
		t.Error("file2 should show as modified")
	}
}

// TestTemplateValuesPreserveCase ensures template keys are case-sensitive
func TestTemplateValuesPreserveCase(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	os.MkdirAll(config.EdoDir(), 0755)

	cfg := &config.Config{
		TrackedFiles: []config.TrackedFile{},
		TemplateValues: config.TemplateValues{
			"ServerIP":   "10.0.0.1",
			"serverip":   "10.0.0.2",
			"SERVERIP":   "10.0.0.3",
			"CamelCase":  "value1",
			"snake_case": "value2",
		},
	}

	config.Save(cfg)
	loaded, _ := config.Load()

	if loaded.TemplateValues["ServerIP"] != "10.0.0.1" {
		t.Errorf("ServerIP = %q, want '10.0.0.1'", loaded.TemplateValues["ServerIP"])
	}
	if loaded.TemplateValues["serverip"] != "10.0.0.2" {
		t.Errorf("serverip = %q, want '10.0.0.2'", loaded.TemplateValues["serverip"])
	}
	if loaded.TemplateValues["SERVERIP"] != "10.0.0.3" {
		t.Errorf("SERVERIP = %q, want '10.0.0.3'", loaded.TemplateValues["SERVERIP"])
	}
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
