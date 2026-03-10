package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gentleman-programming/edo/internal/config"

	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Init creates the edo directory and initializes a git repo at ~/.edo
func Init() (*git.Repository, error) {
	edoDir := config.EdoDir()

	// Create directories
	for _, dir := range []string{edoDir, config.TrackedDir(), config.TemplatesDir()} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Init git repo
	repo, err := git.PlainInit(edoDir, false)
	if err != nil {
		if err == git.ErrRepositoryAlreadyExists {
			return git.PlainOpen(edoDir)
		}
		return nil, fmt.Errorf("failed to init git repo: %w", err)
	}

	// Set default git config
	cfg, err := repo.Config()
	if err != nil {
		return nil, err
	}
	cfg.User.Name = "edo"
	cfg.User.Email = "edo@local"
	if err := repo.SetConfig(cfg); err != nil {
		return nil, err
	}

	return repo, nil
}

// Open opens the existing git repo at ~/.edo
func Open() (*git.Repository, error) {
	return git.PlainOpen(config.EdoDir())
}

// CopyFileToRepo copies a system file into the repo's tracked directory
func CopyFileToRepo(sourcePath string) (string, error) {
	absPath, err := filepath.Abs(sourcePath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve path: %w", err)
	}

	repoPath := config.SourceToRepoPath(absPath)
	destPath := filepath.Join(config.EdoDir(), repoPath)

	// Create parent directories
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create directories: %w", err)
	}

	// Read source file
	data, err := os.ReadFile(absPath)
	if err != nil {
		return "", fmt.Errorf("failed to read source file: %w", err)
	}

	// Write to repo
	if err := os.WriteFile(destPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write to repo: %w", err)
	}

	return repoPath, nil
}

// StageFile adds a file to the git index
func StageFile(repo *git.Repository, repoPath string) error {
	wt, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	_, err = wt.Add(repoPath)
	if err != nil {
		return fmt.Errorf("failed to stage file: %w", err)
	}

	return nil
}

// StageAll stages all changes in the worktree
func StageAll(repo *git.Repository) error {
	wt, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Stage tracked directory
	_, err = wt.Add("tracked")
	if err != nil {
		// If tracked dir doesn't exist yet, that's ok
		return nil
	}

	// Also stage config
	_, err = wt.Add(config.ConfigFile)
	if err != nil {
		return nil
	}

	// Stage templates if they exist
	wt.Add("templates")

	return nil
}

// Commit creates a commit with the given message
func Commit(repo *git.Repository, message string) error {
	wt, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	_, err = wt.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "edo",
			Email: "edo@local",
			When:  time.Now(),
		},
	})
	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	return nil
}

// InitialCommit creates the first commit with config
func InitialCommit(repo *git.Repository) error {
	wt, err := repo.Worktree()
	if err != nil {
		return err
	}

	_, err = wt.Add(config.ConfigFile)
	if err != nil {
		return err
	}

	// Add .gitignore
	gitignorePath := filepath.Join(config.EdoDir(), ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte(""), 0644); err != nil {
		return err
	}
	_, err = wt.Add(".gitignore")
	if err != nil {
		return err
	}

	_, err = wt.Commit("edo: initial commit", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "edo",
			Email: "edo@local",
			When:  time.Now(),
		},
		AllowEmptyCommits: true,
	})

	return err
}

// GetWorktreeStatus returns the worktree status
func GetWorktreeStatus(repo *git.Repository) (git.Status, error) {
	wt, err := repo.Worktree()
	if err != nil {
		return nil, err
	}

	// Set core.quotepath to false to handle special characters
	cfg, err := repo.Config()
	if err == nil {
		if cfg.Raw.Section("core") != nil {
			cfg.Raw.Section("core").SetOption("quotepath", "false")
			repo.SetConfig(cfg)
		}
	}

	return wt.Status()
}

// SetConfig sets a git config value
func SetConfig(repo *git.Repository, section, key, value string) error {
	cfg, err := repo.Config()
	if err != nil {
		return err
	}

	cfg.Raw.Section(section).SetOption(key, value)
	return repo.Storer.SetConfig(cfg)
}

// GetConfig gets a git config value
func GetConfig(repo *git.Repository, section, key string) (string, error) {
	cfg, err := repo.Config()
	if err != nil {
		return "", err
	}

	return cfg.Raw.Section(section).Option(key), nil
}

// SetRemote adds or updates a remote
func SetRemote(repo *git.Repository, name, url string) error {
	_, err := repo.CreateRemote(&gitconfig.RemoteConfig{
		Name: name,
		URLs: []string{url},
	})
	if err == git.ErrRemoteExists {
		if err := repo.DeleteRemote(name); err != nil {
			return err
		}
		_, err = repo.CreateRemote(&gitconfig.RemoteConfig{
			Name: name,
			URLs: []string{url},
		})
	}
	return err
}
