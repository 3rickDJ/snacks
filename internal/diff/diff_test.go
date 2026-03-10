package diff

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileStatusInSync(t *testing.T) {
	tmpDir := t.TempDir()
	content := []byte("same content")

	file1 := filepath.Join(tmpDir, "file1")
	file2 := filepath.Join(tmpDir, "file2")
	os.WriteFile(file1, content, 0644)
	os.WriteFile(file2, content, 0644)

	status := FileStatus(file1, file2)
	// Should contain "=" (in sync)
	if !containsRune(status, '=') {
		t.Errorf("expected '=' status for identical files, got %q", status)
	}
}

func TestFileStatusModified(t *testing.T) {
	tmpDir := t.TempDir()

	file1 := filepath.Join(tmpDir, "file1")
	file2 := filepath.Join(tmpDir, "file2")
	os.WriteFile(file1, []byte("content A"), 0644)
	os.WriteFile(file2, []byte("content B"), 0644)

	status := FileStatus(file1, file2)
	if !containsRune(status, 'M') {
		t.Errorf("expected 'M' status for modified files, got %q", status)
	}
}

func TestFileStatusDeleted(t *testing.T) {
	tmpDir := t.TempDir()

	repoFile := filepath.Join(tmpDir, "repo")
	os.WriteFile(repoFile, []byte("content"), 0644)

	status := FileStatus("/nonexistent/path", repoFile)
	if !containsRune(status, 'D') {
		t.Errorf("expected 'D' status for deleted file, got %q", status)
	}
}

func TestUnifiedDiffNoDifference(t *testing.T) {
	tmpDir := t.TempDir()
	content := []byte("identical\ncontent\nhere\n")

	file1 := filepath.Join(tmpDir, "source")
	file2 := filepath.Join(tmpDir, "repo")
	os.WriteFile(file1, content, 0644)
	os.WriteFile(file2, content, 0644)

	output, changed, err := UnifiedDiff(file1, file2)
	if err != nil {
		t.Fatalf("UnifiedDiff() error = %v", err)
	}
	if changed {
		t.Error("expected no changes for identical files")
	}
	if output != "" {
		t.Errorf("expected empty output, got %q", output)
	}
}

func TestUnifiedDiffWithChanges(t *testing.T) {
	tmpDir := t.TempDir()

	sourceFile := filepath.Join(tmpDir, "source")
	repoFile := filepath.Join(tmpDir, "repo")
	os.WriteFile(sourceFile, []byte("line1\nchanged_line\nline3\n"), 0644)
	os.WriteFile(repoFile, []byte("line1\noriginal_line\nline3\n"), 0644)

	output, changed, err := UnifiedDiff(sourceFile, repoFile)
	if err != nil {
		t.Fatalf("UnifiedDiff() error = %v", err)
	}
	if !changed {
		t.Error("expected changes to be detected")
	}
	if output == "" {
		t.Error("expected non-empty diff output")
	}
}

func TestUnifiedDiffMissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	existingFile := filepath.Join(tmpDir, "exists")
	os.WriteFile(existingFile, []byte("content"), 0644)

	_, _, err := UnifiedDiff("/nonexistent", existingFile)
	if err == nil {
		t.Error("expected error when source file is missing")
	}

	_, _, err = UnifiedDiff(existingFile, "/nonexistent")
	if err == nil {
		t.Error("expected error when repo file is missing")
	}
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}
