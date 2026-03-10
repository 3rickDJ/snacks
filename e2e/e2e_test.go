package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var edoBinary string

func TestMain(m *testing.M) {
	// Build the binary once before all tests
	tmpBin, err := os.CreateTemp("", "edo-e2e-*")
	if err != nil {
		panic("cannot create temp file for binary: " + err.Error())
	}
	tmpBin.Close()
	edoBinary = tmpBin.Name()

	cmd := exec.Command("go", "build", "-o", edoBinary, "..")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		panic("failed to build edo binary: " + err.Error())
	}

	code := m.Run()

	os.Remove(edoBinary)
	os.Exit(code)
}

// runEdo executes the edo binary with a custom HOME dir
func runEdo(t *testing.T, home string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(edoBinary, args...)
	cmd.Env = append(os.Environ(), "HOME="+home)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// --- E2E Tests ---

func TestE2E_InitCreatesRepo(t *testing.T) {
	home := t.TempDir()

	out, err := runEdo(t, home, "init")
	if err != nil {
		t.Fatalf("edo init failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "Initializing edo") {
		t.Error("expected 'Initializing edo' in output")
	}

	// Verify directory structure
	edoDir := filepath.Join(home, ".edo")
	for _, sub := range []string{".git", "tracked", "templates", "config.yaml"} {
		path := filepath.Join(edoDir, sub)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected %s to exist after init", sub)
		}
	}
}

func TestE2E_InitIdempotent(t *testing.T) {
	home := t.TempDir()

	runEdo(t, home, "init")
	out, err := runEdo(t, home, "init")
	if err != nil {
		t.Fatalf("second edo init failed: %v\nOutput: %s", err, out)
	}
}

func TestE2E_AddAndList(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	// Create a test file
	testFile := filepath.Join(home, "test.conf")
	os.WriteFile(testFile, []byte("key=value"), 0644)

	// Add it
	out, err := runEdo(t, home, "add", testFile)
	if err != nil {
		t.Fatalf("edo add failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, testFile) {
		t.Errorf("expected file path in add output, got: %s", out)
	}

	// List
	out, err = runEdo(t, home, "list")
	if err != nil {
		t.Fatalf("edo list failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, testFile) {
		t.Errorf("expected file in list output, got: %s", out)
	}
}

func TestE2E_CommitAndLog(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "app.conf")
	os.WriteFile(testFile, []byte("setting=1"), 0644)
	runEdo(t, home, "add", testFile)

	// Commit
	out, err := runEdo(t, home, "commit", "-m", "test: add app config")
	if err != nil {
		t.Fatalf("edo commit failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "Committed") {
		t.Errorf("expected 'Committed' in output, got: %s", out)
	}

	// Log
	out, err = runEdo(t, home, "log")
	if err != nil {
		t.Fatalf("edo log failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "test: add app config") {
		t.Errorf("expected commit message in log, got: %s", out)
	}

	if !strings.Contains(out, "initial commit") {
		t.Errorf("expected initial commit in log, got: %s", out)
	}
}

func TestE2E_StatusShowsModified(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "app.conf")
	os.WriteFile(testFile, []byte("version=1"), 0644)
	runEdo(t, home, "add", testFile)
	runEdo(t, home, "commit", "-m", "initial")

	// Modify the file on disk
	os.WriteFile(testFile, []byte("version=2"), 0644)

	out, err := runEdo(t, home, "status")
	if err != nil {
		t.Fatalf("edo status failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "M") {
		t.Errorf("expected 'M' (modified) in status, got: %s", out)
	}
}

func TestE2E_StatusWithDiff(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "app.conf")
	os.WriteFile(testFile, []byte("host=old.server.com"), 0644)
	runEdo(t, home, "add", testFile)
	runEdo(t, home, "commit", "-m", "initial")

	os.WriteFile(testFile, []byte("host=new.server.com"), 0644)

	out, err := runEdo(t, home, "status", "-d")
	if err != nil {
		t.Fatalf("edo status -d failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "old.server.com") || !strings.Contains(out, "new.server.com") {
		t.Errorf("expected diff content in status -d output, got: %s", out)
	}
}

func TestE2E_DiffCommand(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "app.conf")
	os.WriteFile(testFile, []byte("original"), 0644)
	runEdo(t, home, "add", testFile)
	runEdo(t, home, "commit", "-m", "initial")

	os.WriteFile(testFile, []byte("modified"), 0644)

	out, err := runEdo(t, home, "diff", testFile)
	if err != nil {
		t.Fatalf("edo diff failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, testFile) {
		t.Errorf("expected file path in diff output, got: %s", out)
	}
}

func TestE2E_SyncAndCommit(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "app.conf")
	os.WriteFile(testFile, []byte("v1"), 0644)
	runEdo(t, home, "add", testFile)
	runEdo(t, home, "commit", "-m", "v1")

	// Modify on disk
	os.WriteFile(testFile, []byte("v2"), 0644)

	// Sync pulls disk changes into repo
	out, err := runEdo(t, home, "sync")
	if err != nil {
		t.Fatalf("edo sync failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "Synced") {
		t.Errorf("expected 'Synced' in output, got: %s", out)
	}

	// Commit the sync
	out, err = runEdo(t, home, "commit", "-m", "v2 sync")
	if err != nil {
		t.Fatalf("edo commit after sync failed: %v\nOutput: %s", err, out)
	}

	// Status should be clean
	out, _ = runEdo(t, home, "status")
	if !strings.Contains(out, "in sync") {
		t.Errorf("expected 'in sync' after sync+commit, got: %s", out)
	}
}

func TestE2E_RestoreFile(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "app.conf")
	os.WriteFile(testFile, []byte("original"), 0644)
	runEdo(t, home, "add", testFile)
	runEdo(t, home, "commit", "-m", "original")

	// Overwrite on disk
	os.WriteFile(testFile, []byte("corrupted"), 0644)

	// Restore
	out, err := runEdo(t, home, "restore", testFile)
	if err != nil {
		t.Fatalf("edo restore failed: %v\nOutput: %s", err, out)
	}

	// Verify content restored
	data, _ := os.ReadFile(testFile)
	if string(data) != "original" {
		t.Errorf("restore did not revert file, got: %q", string(data))
	}
}

func TestE2E_RestoreAll(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	files := map[string]string{
		filepath.Join(home, "a.conf"): "content_a",
		filepath.Join(home, "b.conf"): "content_b",
	}

	for path, content := range files {
		os.WriteFile(path, []byte(content), 0644)
		runEdo(t, home, "add", path)
	}
	runEdo(t, home, "commit", "-m", "track files")

	// Corrupt both
	for path := range files {
		os.WriteFile(path, []byte("corrupted"), 0644)
	}

	out, err := runEdo(t, home, "restore", "--all")
	if err != nil {
		t.Fatalf("edo restore --all failed: %v\nOutput: %s", err, out)
	}

	for path, expected := range files {
		data, _ := os.ReadFile(path)
		if string(data) != expected {
			t.Errorf("restore --all failed for %s: got %q, want %q", path, string(data), expected)
		}
	}
}

func TestE2E_RemoveFile(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	testFile := filepath.Join(home, "remove-me.conf")
	os.WriteFile(testFile, []byte("content"), 0644)
	runEdo(t, home, "add", testFile)

	// Remove tracking
	out, err := runEdo(t, home, "remove", testFile)
	if err != nil {
		t.Fatalf("edo remove failed: %v\nOutput: %s", err, out)
	}

	// File should still exist on disk
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("edo remove should NOT delete file from disk")
	}

	// Should not appear in list
	out, _ = runEdo(t, home, "list")
	if strings.Contains(out, "remove-me.conf") {
		t.Error("removed file should not appear in list")
	}
}

func TestE2E_TemplateWorkflow(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	// Create config with IPs
	testFile := filepath.Join(home, "nginx.conf")
	os.WriteFile(testFile, []byte("server 192.168.1.10;\nupstream db.local;\n"), 0644)

	// Add as template
	runEdo(t, home, "add", "-t", testFile)

	// Create template
	out, err := runEdo(t, home, "template", testFile, "192.168.1.10=ServerIP", "db.local=DBHost")
	if err != nil {
		t.Fatalf("edo template failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "Template created") {
		t.Errorf("expected 'Template created', got: %s", out)
	}

	// Set values
	runEdo(t, home, "set", "ServerIP", "10.0.0.99")
	runEdo(t, home, "set", "DBHost", "prod-db.corp")

	// Verify get
	out, _ = runEdo(t, home, "get")
	if !strings.Contains(out, "ServerIP") || !strings.Contains(out, "10.0.0.99") {
		t.Errorf("get should show set values, got: %s", out)
	}

	// Apply
	out, err = runEdo(t, home, "apply")
	if err != nil {
		t.Fatalf("edo apply failed: %v\nOutput: %s", err, out)
	}

	// Verify hydrated content
	data, _ := os.ReadFile(testFile)
	content := string(data)

	if !strings.Contains(content, "10.0.0.99") {
		t.Errorf("applied file should contain hydrated ServerIP, got: %s", content)
	}
	if !strings.Contains(content, "prod-db.corp") {
		t.Errorf("applied file should contain hydrated DBHost, got: %s", content)
	}
	if strings.Contains(content, "192.168.1.10") {
		t.Errorf("applied file should NOT contain original IP, got: %s", content)
	}
}

func TestE2E_TemplateValuesPreserveCase(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	runEdo(t, home, "set", "CamelCase", "value1")
	runEdo(t, home, "set", "UPPER", "value2")
	runEdo(t, home, "set", "lower", "value3")

	out, _ := runEdo(t, home, "get")

	if !strings.Contains(out, "CamelCase = value1") {
		t.Errorf("CamelCase not preserved, got: %s", out)
	}
	if !strings.Contains(out, "UPPER = value2") {
		t.Errorf("UPPER not preserved, got: %s", out)
	}
	if !strings.Contains(out, "lower = value3") {
		t.Errorf("lower not preserved, got: %s", out)
	}
}

func TestE2E_Version(t *testing.T) {
	home := t.TempDir()

	out, err := runEdo(t, home, "version")
	if err != nil {
		t.Fatalf("edo version failed: %v\nOutput: %s", err, out)
	}

	if !strings.Contains(out, "edo") {
		t.Errorf("expected 'edo' in version output, got: %s", out)
	}

	if !strings.Contains(out, "darwin") && !strings.Contains(out, "linux") && !strings.Contains(out, "windows") {
		t.Errorf("expected platform in version output, got: %s", out)
	}
}

func TestE2E_CommitNothingToCommit(t *testing.T) {
	home := t.TempDir()
	runEdo(t, home, "init")

	out, _ := runEdo(t, home, "commit", "-m", "empty")
	if !strings.Contains(out, "Nothing to commit") {
		t.Errorf("expected 'Nothing to commit', got: %s", out)
	}
}

func TestE2E_StatusEmpty(t *testing.T) {
	home := t.TempDir()

	// Manually create a minimal edo repo with no tracked files
	edoDir := filepath.Join(home, ".edo")
	os.MkdirAll(filepath.Join(edoDir, "tracked"), 0755)
	os.MkdirAll(filepath.Join(edoDir, "templates"), 0755)
	os.WriteFile(filepath.Join(edoDir, "config.yaml"), []byte("tracked_files: []\ntemplate_values: {}\n"), 0644)

	// Init to create git
	runEdo(t, home, "init")

	out, _ := runEdo(t, home, "status")
	// Should show the auto-detected files from init, not error
	if strings.Contains(out, "error") || strings.Contains(out, "Error") {
		t.Errorf("status should not error, got: %s", out)
	}
}

func TestE2E_FullLifecycle(t *testing.T) {
	home := t.TempDir()

	// 1. Init
	out, err := runEdo(t, home, "init")
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}

	// 2. Create files
	configFile := filepath.Join(home, "myapp.ini")
	os.WriteFile(configFile, []byte("[server]\nhost=192.168.1.50\nport=8080\n"), 0644)

	dbFile := filepath.Join(home, "db.yml")
	os.WriteFile(dbFile, []byte("host: db.internal\nport: 5432\n"), 0644)

	// 3. Add both
	runEdo(t, home, "add", "-t", configFile)
	runEdo(t, home, "add", dbFile)

	// 4. Commit
	out, err = runEdo(t, home, "commit", "-m", "feat: track app configs")
	if err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}

	// 5. Verify list shows both
	out, _ = runEdo(t, home, "list")
	if !strings.Contains(out, "myapp.ini") || !strings.Contains(out, "db.yml") {
		t.Errorf("list should show both files, got: %s", out)
	}

	// 6. Template the config file
	runEdo(t, home, "template", configFile, "192.168.1.50=AppHost", "8080=AppPort")
	runEdo(t, home, "set", "AppHost", "10.0.0.1")
	runEdo(t, home, "set", "AppPort", "3000")

	// 7. Apply template
	runEdo(t, home, "apply")
	data, _ := os.ReadFile(configFile)
	if !strings.Contains(string(data), "10.0.0.1") {
		t.Errorf("apply should hydrate template, got: %s", string(data))
	}

	// 8. Modify db file on disk
	os.WriteFile(dbFile, []byte("host: new-db.internal\nport: 5433\n"), 0644)

	// 9. Status should show modified
	out, _ = runEdo(t, home, "status")
	if !strings.Contains(out, "M") {
		t.Errorf("status should show modified, got: %s", out)
	}

	// 10. Sync + commit
	runEdo(t, home, "sync")
	runEdo(t, home, "commit", "-m", "chore: update db config")

	// 11. Log should have 3 commits
	out, _ = runEdo(t, home, "log")
	if !strings.Contains(out, "feat: track app configs") || !strings.Contains(out, "chore: update db config") {
		t.Errorf("log should show both commits, got: %s", out)
	}

	// 12. Restore db file to previous version won't work since we committed the new version,
	// but restore should give us the latest tracked version
	os.WriteFile(dbFile, []byte("corrupted"), 0644)
	runEdo(t, home, "restore", dbFile)
	data, _ = os.ReadFile(dbFile)
	if !strings.Contains(string(data), "new-db.internal") {
		t.Errorf("restore should give latest tracked version, got: %s", string(data))
	}

	// 13. Remove one file
	runEdo(t, home, "remove", dbFile)
	out, _ = runEdo(t, home, "list")
	if strings.Contains(out, "db.yml") {
		t.Error("removed file should not appear in list")
	}
}
