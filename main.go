// Package main is Gum: a tool for glamorous shell scripts.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/alecthomas/kong"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/config"
	"github.com/charmbracelet/gum/internal/exit"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

const shaLen = 7

var (
	// Version contains the application version number. It's set via ldflags
	// when building.
	Version = ""

	// CommitSHA contains the SHA of the commit that this application was built
	// against. It's set via ldflags when building.
	CommitSHA = ""
)

var bubbleGumPink = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

func buildConfigOptions(files []config.ConfigFile) []kong.Option {
	var options []kong.Option

	grouped := config.GroupByFormat(files)

	if yamlFiles, ok := grouped["yaml"]; ok && len(yamlFiles) > 0 {
		options = append(options, kong.Configuration(kong.YAML, yamlFiles...))
	}

	if jsonFiles, ok := grouped["json"]; ok && len(jsonFiles) > 0 {
		options = append(options, kong.Configuration(kong.JSON, jsonFiles...))
	}

	if tomlFiles, ok := grouped["toml"]; ok && len(tomlFiles) > 0 {
		options = append(options, kong.Configuration(kong.TOML, tomlFiles...))
	}

	return options
}

func extractConfigFlagFromArgs(args []string) string {
	for i, arg := range args {
		if arg == "--config" || arg == "-config" {
			if i+1 < len(args) {
				return args[i+1]
			}
		}
		if strings.HasPrefix(arg, "--config=") {
			return strings.TrimPrefix(arg, "--config=")
		}
		if strings.HasPrefix(arg, "-config=") {
			return strings.TrimPrefix(arg, "-config=")
		}
	}
	return ""
}

func getConfigFileFormat(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		return "yaml"
	case ".json":
		return "json"
	case ".toml":
		return "toml"
	default:
		return ""
	}
}

func main() {
	lipgloss.SetColorProfile(termenv.NewOutput(os.Stderr).Profile)

	if Version == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Sum != "" {
			Version = info.Main.Version
		} else {
			Version = "unknown (built from source)"
		}
	}
	version := fmt.Sprintf("gum version %s", Version)
	if len(CommitSHA) >= shaLen {
		version += " (" + CommitSHA[:shaLen] + ")"
	}

	gum := &Gum{}

	configFiles := config.FindConfigFiles()

	customConfigPath := extractConfigFlagFromArgs(os.Args)
	if customConfigPath == "" {
		customConfigPath = os.Getenv("GUM_CONFIG")
	}

	if customConfigPath != "" {
		if absPath, err := filepath.Abs(customConfigPath); err == nil {
			customConfigPath = absPath
		}
		format := getConfigFileFormat(customConfigPath)
		if format != "" {
			configFiles = append(configFiles, config.ConfigFile{
				Path:   customConfigPath,
				Format: format,
			})
		}
	}

	configOptions := buildConfigOptions(configFiles)

	kongOptions := []kong.Option{
		kong.Description(fmt.Sprintf("A tool for %s shell scripts.", bubbleGumPink.Render("glamorous"))),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact:             true,
			Summary:             false,
			NoExpandSubcommands: true,
		}),
		kong.Vars{
			"version":                 version,
			"versionNumber":           Version,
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
	}

	kongOptions = append(kongOptions, configOptions...)

	ctx := kong.Parse(gum, kongOptions...)
	if err := ctx.Run(); err != nil {
		var ex exit.ErrExit
		if errors.As(err, &ex) {
			os.Exit(int(ex))
		}
		if errors.Is(err, tea.ErrInterrupted) {
			os.Exit(exit.StatusAborted)
		}
		if errors.Is(err, tea.ErrProgramKilled) {
			fmt.Fprintln(os.Stderr, "timed out")
			os.Exit(exit.StatusTimeout)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
