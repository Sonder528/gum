package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/charmbracelet/gum/choose"
	"github.com/charmbracelet/gum/confirm"
	"github.com/charmbracelet/gum/input"
	"github.com/charmbracelet/gum/internal/config"
	"github.com/charmbracelet/gum/table"
)

type TestRealCLI struct {
	Config  kong.ConfigFlag  `help:"Load configuration."`
	Choose  choose.Options   `cmd:"" help:"Choose an option"`
	Input   input.Options    `cmd:"" help:"Prompt for input"`
	Confirm confirm.Options  `cmd:"" help:"Confirm action"`
	Table   table.Options    `cmd:"" help:"Render table"`
}

func TestRealConfigFileLoading(t *testing.T) {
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
  show-help: true
  limit: 1
  ordered: false
  no-limit: false
  cursor-prefix: "• "
  selected-prefix: "✓ "
  input-delimiter: "\n"
  output-delimiter: "\n"
  label-delimiter: ""
  strip-ansi: true
  padding: "0 0"

input:
  placeholder: "What's your name?"
  prompt: "? "
  show-help: true
  width: 50
  char-limit: 400
  password: false
  header: ""
  strip-ansi: true
  padding: "0 0"
  cursor.mode: "blink"

confirm:
  prompt: "Continue?"
  default: true
  affirmative: "OK"
  negative: "Cancel"
  show-output: false
  show-help: true
  padding: "0 0"

table:
  separator: "|"
  border: "thick"
  show-help: true
  hide-count: false
  height: 20
  print: false
  lazy-quotes: false
  fields-per-record: 0
  return-column: 0
  padding: "0 0"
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

	t.Run("Choose config loading", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"choose"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Choose.Height != 15 {
			t.Errorf("expected choose.Height to be 15, got %d", cli.Choose.Height)
		}
		if cli.Choose.Cursor != "* " {
			t.Errorf("expected choose.Cursor to be '* ', got %q", cli.Choose.Cursor)
		}
		if cli.Choose.Header != "Select an option:" {
			t.Errorf("expected choose.Header to be 'Select an option:', got %q", cli.Choose.Header)
		}
		if !cli.Choose.ShowHelp {
			t.Errorf("expected choose.ShowHelp to be true")
		}
		if cli.Choose.Limit != 1 {
			t.Errorf("expected choose.Limit to be 1, got %d", cli.Choose.Limit)
		}
	})

	t.Run("Input config loading", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"input"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Input.Placeholder != "What's your name?" {
			t.Errorf("expected input.Placeholder to be 'What's your name?', got %q", cli.Input.Placeholder)
		}
		if cli.Input.Prompt != "? " {
			t.Errorf("expected input.Prompt to be '? ', got %q", cli.Input.Prompt)
		}
		if cli.Input.Width != 50 {
			t.Errorf("expected input.Width to be 50, got %d", cli.Input.Width)
		}
		if !cli.Input.ShowHelp {
			t.Errorf("expected input.ShowHelp to be true")
		}
		if cli.Input.CharLimit != 400 {
			t.Errorf("expected input.CharLimit to be 400, got %d", cli.Input.CharLimit)
		}
	})

	t.Run("Confirm config loading", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"confirm"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if !cli.Confirm.Default {
			t.Errorf("expected confirm.Default to be true")
		}
		if cli.Confirm.Affirmative != "OK" {
			t.Errorf("expected confirm.Affirmative to be 'OK', got %q", cli.Confirm.Affirmative)
		}
		if cli.Confirm.Negative != "Cancel" {
			t.Errorf("expected confirm.Negative to be 'Cancel', got %q", cli.Confirm.Negative)
		}
		if !cli.Confirm.ShowHelp {
			t.Errorf("expected confirm.ShowHelp to be true")
		}
	})

	t.Run("Table config loading", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"table"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Table.Separator != "|" {
			t.Errorf("expected table.Separator to be '|', got %q", cli.Table.Separator)
		}
		if cli.Table.Border != "thick" {
			t.Errorf("expected table.Border to be 'thick', got %q", cli.Table.Border)
		}
		if cli.Table.Height != 20 {
			t.Errorf("expected table.Height to be 20, got %d", cli.Table.Height)
		}
		if !cli.Table.ShowHelp {
			t.Errorf("expected table.ShowHelp to be true")
		}
	})
}

func TestRealConfigFileOverride(t *testing.T) {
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
`
	if err := os.WriteFile(yamlFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to create test config file: %v", err)
	}

	t.Run("Choose command line override", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"choose", "--height", "25", "--cursor", "-> "})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Choose.Height != 25 {
			t.Errorf("expected choose.Height to be 25 (overridden), got %d", cli.Choose.Height)
		}
		if cli.Choose.Cursor != "-> " {
			t.Errorf("expected choose.Cursor to be '-> ' (overridden), got %q", cli.Choose.Cursor)
		}
		if cli.Choose.Header != "Select an option:" {
			t.Errorf("expected choose.Header to be 'Select an option:' (from config), got %q", cli.Choose.Header)
		}
	})

	t.Run("Input command line override", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"input", "--width", "80", "--prompt", ">> "})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Input.Width != 80 {
			t.Errorf("expected input.Width to be 80 (overridden), got %d", cli.Input.Width)
		}
		if cli.Input.Prompt != ">> " {
			t.Errorf("expected input.Prompt to be '>> ' (overridden), got %q", cli.Input.Prompt)
		}
		if cli.Input.Placeholder != "What's your name?" {
			t.Errorf("expected input.Placeholder to be 'What's your name?' (from config), got %q", cli.Input.Placeholder)
		}
	})
}

func TestRealMultipleConfigFormats(t *testing.T) {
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
`
	if err := os.WriteFile(yamlFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to create yaml config file: %v", err)
	}

	jsonFile := filepath.Join(tmpDir, "gum.json")
	jsonContent := `{
  "input": {
    "placeholder": "Enter value...",
    "width": 60
  }
}`
	if err := os.WriteFile(jsonFile, []byte(jsonContent), 0644); err != nil {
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

	t.Run("YAML config with Choose", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"choose"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Choose.Height != 15 {
			t.Errorf("expected choose.Height to be 15, got %d", cli.Choose.Height)
		}
		if cli.Choose.Cursor != "* " {
			t.Errorf("expected choose.Cursor to be '* ', got %q", cli.Choose.Cursor)
		}
	})

	t.Run("JSON config with Input", func(t *testing.T) {
		var cli TestRealCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.JSON, jsonFile),
			kong.Vars{
				"defaultHeight":           "0",
				"defaultWidth":            "0",
				"defaultAlign":            "left",
				"defaultBorder":           "none",
				"defaultBorderForeground": "",
				"defaultBorderBackground": "",
				"defaultBackground":       "",
				"defaultForeground":       "",
				"defaultMargin":           "0 0",
				"defaultPadding":          "0 0",
				"defaultUnderline":        "false",
				"defaultBold":             "false",
				"defaultFaint":            "false",
				"defaultItalic":           "false",
				"defaultStrikethrough":    "false",
			},
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"input"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Input.Placeholder != "Enter value..." {
			t.Errorf("expected input.Placeholder to be 'Enter value...', got %q", cli.Input.Placeholder)
		}
		if cli.Input.Width != 60 {
			t.Errorf("expected input.Width to be 60, got %d", cli.Input.Width)
		}
	})
}
