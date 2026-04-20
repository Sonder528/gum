package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alecthomas/kong"
)

type TestGumChoose struct {
	Height          int      `help:"Height of the list" default:"10"`
	Cursor          string   `help:"Cursor prefix" default:"> "`
	Header          string   `help:"Header" default:"Choose:"`
	ShowHelp        bool     `help:"Show help" default:"true" negatable:""`
	Limit           int      `help:"Limit" default:"1"`
	Ordered         bool     `help:"Ordered" default:"false"`
	CursorPrefix    string   `help:"Cursor prefix" default:"• "`
	SelectedPrefix  string   `help:"Selected prefix" default:"✓ "`
	Selected        []string `help:"Selected options" default:""`
	InputDelimiter  string   `help:"Input delimiter" default:"\n"`
	OutputDelimiter string   `help:"Output delimiter" default:"\n"`
	LabelDelimiter  string   `help:"Label delimiter" default:""`
	StripANSI       bool     `help:"Strip ANSI" default:"true" negatable:""`
	Padding         string   `help:"Padding" default:"0 0"`
}

type TestGumInput struct {
	Placeholder string `help:"Placeholder" default:"Type something..."`
	Prompt      string `help:"Prompt" default:"> "`
	ShowHelp    bool   `help:"Show help" default:"true" negatable:""`
	Width       int    `help:"Width" default:"0"`
	CharLimit   int    `help:"Char limit" default:"400"`
	Password    bool   `help:"Password" default:"false"`
	Header      string `help:"Header" default:""`
	StripANSI   bool   `help:"Strip ANSI" default:"true" negatable:""`
	Padding     string `help:"Padding" default:"0 0"`
}

type TestGumConfirm struct {
	Prompt      string `arg:"" help:"Prompt" default:"Are you sure?"`
	Default     bool   `help:"Default" default:"true"`
	Affirmative string `help:"Affirmative" default:"Yes"`
	Negative    string `help:"Negative" default:"No"`
	ShowOutput  bool   `help:"Show output" default:"false"`
	ShowHelp    bool   `help:"Show help" default:"true" negatable:""`
	Padding     string `help:"Padding" default:"0 0"`
}

type TestGumTable struct {
	Separator       string   `help:"Separator" default:","`
	Columns         []string `help:"Columns" default:""`
	Widths          []int    `help:"Widths" default:""`
	Height          int      `help:"Height" default:"0"`
	Print           bool     `help:"Print" default:"false"`
	File            string   `help:"File" default:""`
	Border          string   `help:"Border" default:"rounded" enum:"rounded,thick,normal,hidden,double,none"`
	ShowHelp        bool     `help:"Show help" default:"true" negatable:""`
	HideCount       bool     `help:"Hide count" default:"false" negatable:""`
	LazyQuotes      bool     `help:"Lazy quotes" default:"false"`
	FieldsPerRecord int      `help:"Fields per record" default:"0"`
	ReturnColumn    int      `help:"Return column" default:"0"`
	Padding         string   `help:"Padding" default:"0 0"`
}

type TestGumCLI struct {
	Config kong.ConfigFlag `help:"Load configuration."`

	Choose  TestGumChoose  `cmd:"" help:"Choose an option"`
	Input   TestGumInput   `cmd:"" help:"Prompt for input"`
	Confirm TestGumConfirm `cmd:"" help:"Confirm action"`
	Table   TestGumTable   `cmd:"" help:"Render table"`
}

func TestConfigFileLoading_Integration(t *testing.T) {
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

	configFiles := FindConfigFiles()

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

	grouped := GroupByFormat(configFiles)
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

	t.Run("Test Choose config loading", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"choose"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Choose.Height != 15 {
			t.Errorf("expected choose.height to be 15, got %d", cli.Choose.Height)
		}
		if cli.Choose.Cursor != "* " {
			t.Errorf("expected choose.cursor to be '* ', got %q", cli.Choose.Cursor)
		}
		if cli.Choose.Header != "Select an option:" {
			t.Errorf("expected choose.header to be 'Select an option:', got %q", cli.Choose.Header)
		}
		if !cli.Choose.ShowHelp {
			t.Errorf("expected choose.show-help to be true")
		}
	})

	t.Run("Test Input config loading", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"input"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Input.Placeholder != "What's your name?" {
			t.Errorf("expected input.placeholder to be 'What's your name?', got %q", cli.Input.Placeholder)
		}
		if cli.Input.Prompt != "? " {
			t.Errorf("expected input.prompt to be '? ', got %q", cli.Input.Prompt)
		}
		if cli.Input.Width != 50 {
			t.Errorf("expected input.width to be 50, got %d", cli.Input.Width)
		}
	})

	t.Run("Test Confirm config loading", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"confirm"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if !cli.Confirm.Default {
			t.Errorf("expected confirm.default to be true")
		}
		if cli.Confirm.Affirmative != "OK" {
			t.Errorf("expected confirm.affirmative to be 'OK', got %q", cli.Confirm.Affirmative)
		}
		if cli.Confirm.Negative != "Cancel" {
			t.Errorf("expected confirm.negative to be 'Cancel', got %q", cli.Confirm.Negative)
		}
	})

	t.Run("Test Table config loading", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"table"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Table.Separator != "|" {
			t.Errorf("expected table.separator to be '|', got %q", cli.Table.Separator)
		}
		if cli.Table.Border != "thick" {
			t.Errorf("expected table.border to be 'thick', got %q", cli.Table.Border)
		}
		if cli.Table.Height != 20 {
			t.Errorf("expected table.height to be 20, got %d", cli.Table.Height)
		}
	})
}

func TestConfigFileOverride_Integration(t *testing.T) {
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

	t.Run("Test command line overrides config file - Choose", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"choose", "--height", "25", "--cursor", "-> "})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Choose.Height != 25 {
			t.Errorf("expected choose.height to be 25 (overridden), got %d", cli.Choose.Height)
		}
		if cli.Choose.Cursor != "-> " {
			t.Errorf("expected choose.cursor to be '-> ' (overridden), got %q", cli.Choose.Cursor)
		}
		if cli.Choose.Header != "Select an option:" {
			t.Errorf("expected choose.header to be 'Select an option:' (from config), got %q", cli.Choose.Header)
		}
	})

	t.Run("Test command line overrides config file - Input", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"input", "--width", "80", "--prompt", ">> "})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Input.Width != 80 {
			t.Errorf("expected input.width to be 80 (overridden), got %d", cli.Input.Width)
		}
		if cli.Input.Prompt != ">> " {
			t.Errorf("expected input.prompt to be '>> ' (overridden), got %q", cli.Input.Prompt)
		}
		if cli.Input.Placeholder != "What's your name?" {
			t.Errorf("expected input.placeholder to be 'What's your name?' (from config), got %q", cli.Input.Placeholder)
		}
	})
}

func TestMultipleConfigFormats_Integration(t *testing.T) {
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

	configFiles := FindConfigFiles()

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

	t.Run("Test YAML config with Choose", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.YAML, yamlFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"choose"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Choose.Height != 15 {
			t.Errorf("expected choose.height to be 15, got %d", cli.Choose.Height)
		}
		if cli.Choose.Cursor != "* " {
			t.Errorf("expected choose.cursor to be '* ', got %q", cli.Choose.Cursor)
		}
	})

	t.Run("Test JSON config with Input", func(t *testing.T) {
		var cli TestGumCLI

		parser, err := kong.New(&cli,
			kong.Description("Test CLI"),
			kong.UsageOnError(),
			kong.Configuration(kong.JSON, jsonFile),
		)
		if err != nil {
			t.Fatalf("failed to create kong parser: %v", err)
		}

		_, err = parser.Parse([]string{"input"})
		if err != nil {
			t.Fatalf("failed to parse args: %v", err)
		}

		if cli.Input.Placeholder != "Enter value..." {
			t.Errorf("expected input.placeholder to be 'Enter value...', got %q", cli.Input.Placeholder)
		}
		if cli.Input.Width != 60 {
			t.Errorf("expected input.width to be 60, got %d", cli.Input.Width)
		}
	})
}
