package repo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/edo/internal/config"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func setupRepoTest(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	return tmpDir
}

func TestInit(t *testing.T) {
	setupRepoTest(t)

	repo, err := Init()
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	if repo == nil {
		t.Fatal("Init() returned nil repo")
	}

	// Verify directories were created
	dirs := []string{
		config.EdoDir(),
		config.TrackedDir(),
		config.TemplatesDir(),
	}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			t.Errorf("directory %s was not created", dir)
		}
	}

	// Verify .git exists
	gitDir := filepath.Join(config.EdoDir(), ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		t.Error(".git directory was not created")
	}
}

func TestInitIdempotent(t *testing.T) {
	setupRepoTest(t)

	repo1, err := Init()
	if err != nil {
		t.Fatalf("first Init() error = %v", err)
	}

	repo2, err := Init()
	if err != nil {
		t.Fatalf("second Init() error = %v", err)
	}

	if repo1 == nil || repo2 == nil {
		t.Fatal("Init() returned nil repo")
	}
}

func TestOpenBeforeInit(t *testing.T) {
	setupRepoTest(t)

	_, err := Open()
	if err == nil {
		t.Error("Open() should fail before Init()")
	}
}

func TestCopyFileToRepo(t *testing.T) {
	tmpDir := setupRepoTest(t)
	Init()

	// Create a source file
	sourceFile := filepath.Join(tmpDir, "testfile.conf")
	content := "test content here"
	os.WriteFile(sourceFile, []byte(content), 0644)

	repoPath, err := CopyFileToRepo(sourceFile)
	if err != nil {
		t.Fatalf("CopyFileToRepo() error = %v", err)
	}

	if repoPath == "" {
		t.Fatal("CopyFileToRepo() returned empty repo path")
	}

	// Verify file was copied
	destPath := filepath.Join(config.EdoDir(), repoPath)
	data, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("copied file not readable: %v", err)
	}

	if string(data) != content {
		t.Errorf("copied content = %q, want %q", string(data), content)
	}
}

func TestCopyFileToRepoNonexistent(t *testing.T) {
	setupRepoTest(t)
	Init()

	_, err := CopyFileToRepo("/nonexistent/file.txt")
	if err == nil {
		t.Error("CopyFileToRepo() should fail for nonexistent file")
	}
}

func TestCommitAndLog(t *testing.T) {
	setupRepoTest(t)
	r, err := Init()
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Save config so InitialCommit can stage it
	cfg := &config.Config{TrackedFiles: []config.TrackedFile{}, TemplateValues: config.TemplateValues{}}
	config.Save(cfg)

	// Create initial commit
	if err := InitialCommit(r); err != nil {
		t.Fatalf("InitialCommit() error = %v", err)
	}

	// Create a file and stage it
	testFile := filepath.Join(config.TrackedDir(), "test.txt")
	os.MkdirAll(filepath.Dir(testFile), 0755)
	os.WriteFile(testFile, []byte("hello"), 0644)

	if err := StageFile(r, "tracked/test.txt"); err != nil {
		t.Fatalf("StageFile() error = %v", err)
	}

	// Commit
	if err := Commit(r, "test commit"); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}

	// Verify commit exists in log
	ref, err := r.Head()
	if err != nil {
		t.Fatalf("Head() error = %v", err)
	}

	commit, err := r.CommitObject(ref.Hash())
	if err != nil {
		t.Fatalf("CommitObject() error = %v", err)
	}

	if commit.Message != "test commit" {
		t.Errorf("commit message = %q, want 'test commit'", commit.Message)
	}
}

func TestInitialCommit(t *testing.T) {
	setupRepoTest(t)
	r, err := Init()
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Save a config so there's something to commit
	cfg := &config.Config{
		TrackedFiles:   []config.TrackedFile{},
		TemplateValues: config.TemplateValues{},
	}
	config.Save(cfg)

	if err := InitialCommit(r); err != nil {
		t.Fatalf("InitialCommit() error = %v", err)
	}

	// Verify we can get HEAD
	ref, err := r.Head()
	if err != nil {
		t.Fatalf("Head() error after InitialCommit = %v", err)
	}

	commit, err := r.CommitObject(ref.Hash())
	if err != nil {
		t.Fatalf("CommitObject() error = %v", err)
	}

	if commit.Message != "edo: initial commit" {
		t.Errorf("initial commit message = %q, want 'edo: initial commit'", commit.Message)
	}
}

func TestMultipleCommits(t *testing.T) {
	setupRepoTest(t)
	r, _ := Init()
	cfg := &config.Config{TrackedFiles: []config.TrackedFile{}, TemplateValues: config.TemplateValues{}}
	config.Save(cfg)
	InitialCommit(r)

	// Make 3 commits
	for i := 0; i < 3; i++ {
		file := filepath.Join(config.TrackedDir(), "file.txt")
		os.MkdirAll(filepath.Dir(file), 0755)
		os.WriteFile(file, []byte("version "+string(rune('A'+i))), 0644)
		StageFile(r, "tracked/file.txt")
		Commit(r, "commit "+string(rune('1'+i)))
	}

	// Count commits
	ref, _ := r.Head()
	iter, _ := r.Log(&git.LogOptions{From: ref.Hash()})

	count := 0
	iter.ForEach(func(c *object.Commit) error {
		count++
		return nil
	})

	// 3 commits + initial = 4
	if count != 4 {
		t.Errorf("expected 4 commits, got %d", count)
	}
}

func TestSetRemote(t *testing.T) {
	setupRepoTest(t)
	r, _ := Init()

	err := SetRemote(r, "origin", "https://github.com/test/repo.git")
	if err != nil {
		t.Fatalf("SetRemote() error = %v", err)
	}

	// Verify remote
	remote, err := r.Remote("origin")
	if err != nil {
		t.Fatalf("Remote() error = %v", err)
	}

	urls := remote.Config().URLs
	if len(urls) == 0 || urls[0] != "https://github.com/test/repo.git" {
		t.Errorf("remote URL = %v, want https://github.com/test/repo.git", urls)
	}
}

func TestSetRemoteOverwrite(t *testing.T) {
	setupRepoTest(t)
	r, _ := Init()

	SetRemote(r, "origin", "https://old.url/repo.git")
	SetRemote(r, "origin", "https://new.url/repo.git")

	remote, _ := r.Remote("origin")
	urls := remote.Config().URLs

	if len(urls) == 0 || urls[0] != "https://new.url/repo.git" {
		t.Errorf("remote URL should be updated, got %v", urls)
	}
}
