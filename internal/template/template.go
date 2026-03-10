package template

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/gentleman-programming/edo/internal/config"
)

// TemplateDelimiters are the delimiters used for edo templates
const (
	LeftDelim  = "{{{"
	RightDelim = "}}}"
)

// SaveTemplate saves a file as a template in ~/.edo/templates/
// It replaces specified values with template variables
func SaveTemplate(sourcePath string, replacements map[string]string) error {
	absPath, err := filepath.Abs(sourcePath)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	content := string(data)
	for value, varName := range replacements {
		placeholder := fmt.Sprintf("{{{ .%s }}}", varName)
		content = strings.ReplaceAll(content, value, placeholder)
	}

	repoPath := config.SourceToRepoPath(absPath)
	// Templates mirror the tracked path structure but under templates/
	templatePath := filepath.Join(config.TemplatesDir(), strings.TrimPrefix(repoPath, "tracked/"))

	if err := os.MkdirAll(filepath.Dir(templatePath), 0755); err != nil {
		return err
	}

	return os.WriteFile(templatePath, []byte(content), 0644)
}

// HydrateTemplate takes a template file and renders it with the given values
func HydrateTemplate(templateRelPath string, values map[string]string) ([]byte, error) {
	templatePath := filepath.Join(config.TemplatesDir(), templateRelPath)

	data, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template: %w", err)
	}

	tmpl, err := template.New("edo").Delims(LeftDelim, RightDelim).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, values); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// ApplyTemplate hydrates a template and writes it to the source path on disk
func ApplyTemplate(trackedFile config.TrackedFile, values map[string]string) error {
	relPath := strings.TrimPrefix(trackedFile.RepoPath, "tracked/")

	rendered, err := HydrateTemplate(relPath, values)
	if err != nil {
		return err
	}

	// Write the hydrated content to the actual file on disk
	if err := os.MkdirAll(filepath.Dir(trackedFile.SourcePath), 0755); err != nil {
		return err
	}

	return os.WriteFile(trackedFile.SourcePath, rendered, 0644)
}

// ListTemplates returns all template files
func ListTemplates() ([]string, error) {
	templatesDir := config.TemplatesDir()
	var templates []string

	err := filepath.Walk(templatesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if !info.IsDir() {
			rel, _ := filepath.Rel(templatesDir, path)
			templates = append(templates, rel)
		}
		return nil
	})

	return templates, err
}
