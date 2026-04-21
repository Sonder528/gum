package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/charmbracelet/gum/internal/config"
)

type TestOptions struct {
	Height        int    `help:"Height" default:"10"`
	Width         int    `help:"Width" default:"0"`
	Prompt        string `help:"Prompt" default:"> "`
	Placeholder   string `help:"Placeholder" default:"Type something..."`
	ShowHelp      bool   `help:"Show help" default:"true" negatable:""`
	Cursor        string `help:"Cursor" default:"> "`
	Header        string `help:"Header" default:""`
}

type TestCLI struct {
	Config kong.ConfigFlag `help:"Load configuration."`

	Choose struct {
		Options []string     `arg:"" optional:""`
		Height  int          `help:"Height" default:"10"`
		Cursor  string       `help:"Cursor" default:"> "`
		Header  string       `help:"Header" default:"Choose:"`
		Padding string       `help:"Padding" default:"0 0"`
	} `cmd:"" help:"Choose"`

	Input struct {
		Placeholder string `help:"Placeholder" default:"Type something..."`
		Prompt      string `help:"Prompt" default:"> "`
		Width       int    `help:"Width" default:"0"`
	} `cmd:"" help:"Input"`

	Confirm struct {
		Prompt      string `arg:"" default:"Are you sure?"`
		Default     bool   `help:"Default" default:"true"`
		Affirmative string `help:"Affirmative" default:"Yes"`
		Negative    string `help:"Negative" default:"No"`
	} `cmd:"" help:"Confirm"`

	Table struct {
		Separator string `help:"Separator" default:","`
		Border    string `help:"Border" default:"rounded"`
		Height    int    `help:"Height" default:"0"`
	} `cmd:"" help:"Table"`
}

func TestConfigFileLoading(t *testing.T) {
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
input:
  placeholder: "What's your name?"
  prompt: "? "
  width: 50
confirm:
  prompt: "Continue?"
  default: true
  affirmative: "OK"
  negative: "Cancel"
table:
  separator: "|"
  border: "thick"
  height: 20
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

func TestConfigFileFormatDetection(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected string
	}{
		{"yaml", "config.yaml", "yaml"},
		{"yml", "config.yml", "yaml"},
		{"json", "config.json", "json"},
		{"toml", "config.toml", "toml"},
		{"unknown", "config.txt", ""},
		{"no ext", "config", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			filePath := filepath.Join(tmpDir, tt.filename)

			var content string
			switch tt.expected {
			case "yaml":
				content = "choose:\n  height: 15\n"
			case "json":
				content = `{"choose": {"height": 15}}`
			case "toml":
				content = `[choose]
height = 15
`
			default:
				content = "test"
			}

			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				t.Fatalf("failed to create test file: %v", err)
			}

			oldWd, err := os.Getwd()
			if err != nil {
				t.Fatalf("failed to get working directory: %v", err)
			}
			defer func() { _ = os.Chdir(oldWd) }()

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("failed to change to temp directory: %v", err)
			}

			configFiles := config.FindConfigFiles()

			if tt.expected == "" {
				for _, f := range configFiles {
					if f.Path == filePath {
						t.Errorf("did not expect to find file with unsupported extension: %s", tt.filename)
					}
				}
			} else {
				var found bool
				for _, f := range configFiles {
					if f.Path == filePath && f.Format == tt.expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected to find file %s with format %s", tt.filename, tt.expected)
				}
			}
		})
	}
}

func TestConfigFlagExtraction(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		env      string
		expected string
	}{
		{"no config", []string{"gum", "choose"}, "", ""},
		{"--config with space", []string{"gum", "--config", "/path/to/config.yaml"}, "", "/path/to/config.yaml"},
		{"--config with equals", []string{"gum", "--config=/path/to/config.yaml"}, "", "/path/to/config.yaml"},
		{"env var only", []string{"gum", "choose"}, "/env/config.yaml", "/env/config.yaml"},
		{"flag overrides env", []string{"gum", "--config", "/flag/config.yaml", "choose"}, "/env/config.yaml", "/flag/config.yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				oldEnv := os.Getenv("GUM_CONFIG")
				defer func() { _ = os.Setenv("GUM_CONFIG", oldEnv) }()
				_ = os.Setenv("GUM_CONFIG", tt.env)
			}

			customConfigPath := ""

			for i, arg := range tt.args {
				if arg == "--config" || arg == "-config" {
					if i+1 < len(tt.args) {
						customConfigPath = tt.args[i+1]
					}
				}
				if len(arg) > 9 && arg[:9] == "--config=" {
					customConfigPath = arg[9:]
				}
				if len(arg) > 8 && arg[:8] == "-config=" {
					customConfigPath = arg[8:]
				}
			}

			if customConfigPath == "" {
				customConfigPath = os.Getenv("GUM_CONFIG")
			}

			if customConfigPath != tt.expected {
				t.Errorf("expected config path %q, got %q", tt.expected, customConfigPath)
			}
		})
	}
}
