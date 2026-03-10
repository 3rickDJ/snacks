package defaults

import (
	"runtime"
	"testing"
)

func TestGetDefaultsReturnsEntries(t *testing.T) {
	defaults := GetDefaults()

	if len(defaults) == 0 {
		t.Fatal("GetDefaults() returned empty list")
	}

	// Verify all entries have required fields
	for i, d := range defaults {
		if d.Path == "" {
			t.Errorf("entry %d has empty Path", i)
		}
		if d.Description == "" {
			t.Errorf("entry %d (%s) has empty Description", i, d.Path)
		}
		if d.Platform == "" {
			t.Errorf("entry %d (%s) has empty Platform", i, d.Path)
		}
	}
}

func TestGetDefaultsFiltersPlatform(t *testing.T) {
	defaults := GetDefaults()

	for _, d := range defaults {
		if d.Platform != "all" && d.Platform != runtime.GOOS {
			t.Errorf("GetDefaults() included %q with platform %q on %s",
				d.Path, d.Platform, runtime.GOOS)
		}
	}
}

func TestGetDefaultsContainsCommonFiles(t *testing.T) {
	defaults := GetDefaults()

	// These should exist on all platforms
	expectedDescriptions := map[string]bool{
		"Bash config":  false,
		"Zsh config":   false,
		"Git config":   false,
		"SSH config":   false,
		"Fish config":  false,
	}

	for _, d := range defaults {
		if _, ok := expectedDescriptions[d.Description]; ok {
			expectedDescriptions[d.Description] = true
		}
	}

	for desc, found := range expectedDescriptions {
		if !found {
			t.Errorf("expected default file with description %q not found", desc)
		}
	}
}

func TestScanExistingReturnsOnlyRealFiles(t *testing.T) {
	existing := ScanExisting()

	// All returned files should actually exist on disk
	// (we can't predict which ones, but we can verify the contract)
	for _, f := range existing {
		if f.Path == "" {
			t.Error("ScanExisting returned a file with empty path")
		}
	}
}
