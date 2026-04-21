package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindConfigFiles(t *testing.T) {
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
		t.Fatalf("failed to create test config file: %v", err)
	}

	jsonFile := filepath.Join(tmpDir, "gum.json")
	if err := os.WriteFile(jsonFile, []byte("{\"input\": {\"placeholder\": \"test\"}"), 0644); err != nil {
		t.Fatalf("failed to create test config file: %v", err)
	}

	files := FindConfigFiles()

	var hasYAML, hasJSON bool
	for _, f := range files {
		if f.Path == yamlFile && f.Format == "yaml" {
			hasYAML = true
		}
		if f.Path == jsonFile && f.Format == "json" {
			hasJSON = true
		}
	}

	if !hasYAML {
		t.Errorf("expected to find .gum.yaml config file")
	}
	if !hasJSON {
		t.Errorf("expected to find gum.json config file")
	}
}

func TestGroupByFormat(t *testing.T) {
	files := []ConfigFile{
		{Path: "/a/.gum.yaml", Format: "yaml"},
		{Path: "/b/.gum.yml", Format: "yaml"},
		{Path: "/c/gum.json", Format: "json"},
		{Path: "/d/gum.toml", Format: "toml"},
	}

	grouped := GroupByFormat(files)

	if len(grouped["yaml"]) == nil || len(grouped["yaml"]) != 2 {
		t.Errorf("expected 2 yaml files, got %d", len(grouped["yaml"]))
	}
	if len(grouped["json"]) == nil || len(grouped["json"]) != 1 {
		t.Errorf("expected 1 json file, got %d", len(grouped["json"]))
	}
	if len(grouped["toml"]) == nil || len(grouped["toml"]) != 1 {
		t.Errorf("expected 1 toml file, got %d", len(grouped["toml"]))
	}
}

func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()

	existingFile := filepath.Join(tmpDir, "test.yaml")
	if err := os.WriteFile(existingFile, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	if !fileExists(existingFile) != true {
		t.Errorf("expected fileExists should return true for existing file")
	}

	nonExistentFile := filepath.Join(tmpDir, "nonexistent.yaml")
	if fileExists(nonExistentFile) != false {
		t.Errorf("expected fileExists should return false for non-existent file")
	}

	if fileExists(tmpDir) != false {
		t.Errorf("expected fileExists should return false for directory")
	}
}
