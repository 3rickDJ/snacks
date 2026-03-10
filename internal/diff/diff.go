package diff

import (
	"fmt"
	"os"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
)

// InlineDiff produces a colored inline diff between two strings
func InlineDiff(repoContent, diskContent string) string {
	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(repoContent, diskContent, true)
	diffs = dmp.DiffCleanupSemantic(diffs)

	var sb strings.Builder
	for _, d := range diffs {
		switch d.Type {
		case diffmatchpatch.DiffDelete:
			sb.WriteString(colorRed)
			sb.WriteString("- ")
			lines := strings.Split(d.Text, "\n")
			sb.WriteString(strings.Join(lines, "\n- "))
			sb.WriteString(colorReset)
		case diffmatchpatch.DiffInsert:
			sb.WriteString(colorGreen)
			sb.WriteString("+ ")
			lines := strings.Split(d.Text, "\n")
			sb.WriteString(strings.Join(lines, "\n+ "))
			sb.WriteString(colorReset)
		case diffmatchpatch.DiffEqual:
			sb.WriteString(colorGray)
			sb.WriteString(d.Text)
			sb.WriteString(colorReset)
		}
	}

	return sb.String()
}

// UnifiedDiff produces a unified diff style output
func UnifiedDiff(sourcePath, repoFilePath string) (string, bool, error) {
	// Read the file from disk (current state)
	diskData, err := os.ReadFile(sourcePath)
	if err != nil {
		return "", false, fmt.Errorf("cannot read disk file %s: %w", sourcePath, err)
	}

	// Read the file from repo (tracked state)
	repoData, err := os.ReadFile(repoFilePath)
	if err != nil {
		return "", false, fmt.Errorf("cannot read repo file %s: %w", repoFilePath, err)
	}

	diskContent := string(diskData)
	repoContent := string(repoData)

	if diskContent == repoContent {
		return "", false, nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s--- tracked (edo)%s\n", colorRed, colorReset))
	sb.WriteString(fmt.Sprintf("%s+++ disk (current)%s\n", colorGreen, colorReset))

	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(repoContent, diskContent, true)
	diffs = dmp.DiffCleanupSemantic(diffs)

	// Build line-by-line diff
	repoLines := strings.Split(repoContent, "\n")
	diskLines := strings.Split(diskContent, "\n")

	// Simple line diff
	maxLines := len(repoLines)
	if len(diskLines) > maxLines {
		maxLines = len(diskLines)
	}

	i, j := 0, 0
	for i < len(repoLines) || j < len(diskLines) {
		if i < len(repoLines) && j < len(diskLines) {
			if repoLines[i] == diskLines[j] {
				sb.WriteString(fmt.Sprintf("%s %s%s\n", colorGray, repoLines[i], colorReset))
				i++
				j++
			} else {
				sb.WriteString(fmt.Sprintf("%s-%s%s\n", colorRed, repoLines[i], colorReset))
				sb.WriteString(fmt.Sprintf("%s+%s%s\n", colorGreen, diskLines[j], colorReset))
				i++
				j++
			}
		} else if i < len(repoLines) {
			sb.WriteString(fmt.Sprintf("%s-%s%s\n", colorRed, repoLines[i], colorReset))
			i++
		} else {
			sb.WriteString(fmt.Sprintf("%s+%s%s\n", colorGreen, diskLines[j], colorReset))
			j++
		}
	}

	return sb.String(), true, nil
}

// FileStatus returns a short status indicator for a tracked file
func FileStatus(sourcePath, repoFilePath string) string {
	// Check if source exists
	_, diskErr := os.Stat(sourcePath)
	_, repoErr := os.Stat(repoFilePath)

	if diskErr != nil && repoErr == nil {
		return colorRed + "D" + colorReset // Deleted from disk
	}
	if diskErr == nil && repoErr != nil {
		return colorGreen + "?" + colorReset // Not yet in repo
	}
	if diskErr != nil && repoErr != nil {
		return colorRed + "!" + colorReset // Missing everywhere
	}

	// Both exist, compare
	diskData, _ := os.ReadFile(sourcePath)
	repoData, _ := os.ReadFile(repoFilePath)

	if string(diskData) == string(repoData) {
		return colorGreen + "=" + colorReset // In sync
	}

	return colorYellow + "M" + colorReset // Modified
}
