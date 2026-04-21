package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/gum/internal/config"
)

func TestConfigFileLoadingWithDotNotation(t *testing.T) {
	tmpDir := t.TempDir()

	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	defer func() { _ = os.Chdir(oldWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to change to temp directory: %v", err)
	}

	yamlFile := filepath.Join(tmpDir, ".gum.yaml")
	yamlContent := `choose:
  height: 15
  cursor: "* "
  header: "Select an option:"
  cursor.foreground: "212"
  cursor.bold: true
  header.foreground: "99"
input:
  placeholder: "What's your name?"
  prompt: "? "
  width: 50
  prompt.foreground: "212"
`
	if err := os.WriteFile(yamlFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to create test config file: %v", err)
	}

	configFiles := config.FindConfigFiles()

	var foundYAML bool
	for _, f := range configFiles {
		if f.Path == yamlFile && f.Format == "yaml" {
			foundYAML = true
			break
		}
	}
	if !foundYAML {
		t.Fatalf("expected to find test config file: %s", yamlFile)
	}

	grouped := config.GroupByFormat(configFiles)
	yamlPaths := grouped["yaml"]

	var hasTestConfig bool
	for _, p := range yamlPaths {
		if p == yamlFile {
			hasTestConfig = true
			break
		}
	}
	if !hasTestConfig {
		t.Fatalf("expected test config file to be in yaml group")
	}
}

func TestMultipleConfigFormats(t *testing.T) {
	tmpDir := t.TempDir()

	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	defer func() { _ = os.Chdir(oldWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to change to temp directory: %v", err)
	}

	yamlFile := filepath.Join(tmpDir, ".gum.yaml")
	if err := os.WriteFile(yamlFile, []byte("choose:\n  height: 15\n"), 0644); err != nil {
		t.Fatalf("failed to create yaml config file: %v", err)
	}

	jsonFile := filepath.Join(tmpDir, "gum.json")
	if err := os.WriteFile(jsonFile, []byte("{\"input\": {\"placeholder\": \"test\"}}"), 0644); err != nil {
		t.Fatalf("failed to create json config file: %v", err)
	}

	configFiles := config.FindConfigFiles()

	formats := make(map[string]bool)
	for _, f := range configFiles {
		formats[f.Format] = true
	}

	if !formats["yaml"] {
		t.Errorf("expected to find yaml config file")
	}
	if !formats["json"] {
		t.Errorf("expected to find json config file")
	}
}

