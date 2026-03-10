package template

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/edo/internal/config"
)

func setupTestEnv(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Create edo directories
	for _, dir := range []string{
		config.EdoDir(),
		config.TrackedDir(),
		config.TemplatesDir(),
	} {
		os.MkdirAll(dir, 0755)
	}

	return tmpDir
}

func TestSaveTemplate(t *testing.T) {
	tmpDir := setupTestEnv(t)

	// Create a source file
	sourceFile := filepath.Join(tmpDir, "app.conf")
	content := `server {
    listen 80;
    proxy_pass http://192.168.1.100:8080;
    upstream db.internal.mycompany.com;
    redis 10.0.0.50;
}`
	os.WriteFile(sourceFile, []byte(content), 0644)

	replacements := map[string]string{
		"192.168.1.100":              "AppServerIP",
		"db.internal.mycompany.com":  "DBHost",
		"10.0.0.50":                  "RedisHost",
	}

	if err := SaveTemplate(sourceFile, replacements); err != nil {
		t.Fatalf("SaveTemplate() error = %v", err)
	}

	// Verify template file was created
	repoPath := config.SourceToRepoPath(sourceFile)
	relPath := repoPath[len("tracked/"):]
	templatePath := filepath.Join(config.TemplatesDir(), relPath)

	data, err := os.ReadFile(templatePath)
	if err != nil {
		t.Fatalf("template file not created: %v", err)
	}

	templateContent := string(data)

	// Check replacements
	if !contains(templateContent, "{{{ .AppServerIP }}}") {
		t.Error("template should contain {{{ .AppServerIP }}}")
	}
	if !contains(templateContent, "{{{ .DBHost }}}") {
		t.Error("template should contain {{{ .DBHost }}}")
	}
	if !contains(templateContent, "{{{ .RedisHost }}}") {
		t.Error("template should contain {{{ .RedisHost }}}")
	}

	// Original values should NOT be present
	if contains(templateContent, "192.168.1.100") {
		t.Error("template should not contain original IP 192.168.1.100")
	}
}

func TestHydrateTemplate(t *testing.T) {
	tmpDir := setupTestEnv(t)

	// Create a template file manually
	templateContent := `server {
    listen 80;
    proxy_pass http://{{{ .AppServerIP }}}:8080;
    upstream {{{ .DBHost }}};
    redis {{{ .RedisHost }}};
}`
	relPath := filepath.Join(tmpDir[1:], "app.conf") // strip leading /
	templatePath := filepath.Join(config.TemplatesDir(), relPath)
	os.MkdirAll(filepath.Dir(templatePath), 0755)
	os.WriteFile(templatePath, []byte(templateContent), 0644)

	values := map[string]string{
		"AppServerIP": "10.20.30.40",
		"DBHost":      "prod-db.corp",
		"RedisHost":   "10.20.30.99",
	}

	result, err := HydrateTemplate(relPath, values)
	if err != nil {
		t.Fatalf("HydrateTemplate() error = %v", err)
	}

	rendered := string(result)

	if !contains(rendered, "10.20.30.40") {
		t.Error("hydrated template should contain AppServerIP value")
	}
	if !contains(rendered, "prod-db.corp") {
		t.Error("hydrated template should contain DBHost value")
	}
	if !contains(rendered, "10.20.30.99") {
		t.Error("hydrated template should contain RedisHost value")
	}

	// Template placeholders should NOT be in output
	if contains(rendered, "{{{ .AppServerIP }}}") {
		t.Error("hydrated template should not contain placeholders")
	}
}

func TestApplyTemplate(t *testing.T) {
	tmpDir := setupTestEnv(t)

	// Create template file
	templateContent := `host={{{ .ServerIP }}}`
	sourceFile := filepath.Join(tmpDir, "test.conf")
	relPath := filepath.Join(tmpDir[1:], "test.conf")
	templatePath := filepath.Join(config.TemplatesDir(), relPath)
	os.MkdirAll(filepath.Dir(templatePath), 0755)
	os.WriteFile(templatePath, []byte(templateContent), 0644)

	tf := config.TrackedFile{
		SourcePath: sourceFile,
		RepoPath:   "tracked/" + relPath,
		IsTemplate: true,
	}

	values := map[string]string{"ServerIP": "172.16.0.1"}

	if err := ApplyTemplate(tf, values); err != nil {
		t.Fatalf("ApplyTemplate() error = %v", err)
	}

	// Verify the file was written to disk
	data, err := os.ReadFile(sourceFile)
	if err != nil {
		t.Fatalf("source file not written: %v", err)
	}

	if string(data) != "host=172.16.0.1" {
		t.Errorf("expected 'host=172.16.0.1', got %q", string(data))
	}
}

func TestHydrateTemplateMissingVar(t *testing.T) {
	setupTestEnv(t)

	// Template with a var that won't be provided
	templateContent := `host={{{ .MissingVar }}}`
	templatePath := filepath.Join(config.TemplatesDir(), "missing.conf")
	os.MkdirAll(filepath.Dir(templatePath), 0755)
	os.WriteFile(templatePath, []byte(templateContent), 0644)

	values := map[string]string{} // no values

	result, err := HydrateTemplate("missing.conf", values)
	if err != nil {
		t.Fatalf("HydrateTemplate() should handle missing vars, got error: %v", err)
	}

	// Go templates render missing map keys as "<no value>"
	rendered := string(result)
	if contains(rendered, "{{{ .MissingVar }}}") {
		t.Error("placeholder should have been processed")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
