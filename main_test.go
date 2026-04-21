package main

import (
	"testing"
)

func TestExtractConfigFlagFromArgs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "no config flag",
			args:     []string{"gum", "choose", "a", "b"},
			expected: "",
		},
		{
			name:     "config flag with space",
			args:     []string{"gum", "--config", "/path/to/config.yaml", "choose"},
			expected: "/path/to/config.yaml",
		},
		{
			name:     "config flag with equals",
			args:     []string{"gum", "--config=/path/to/config.yaml", "choose"},
			expected: "/path/to/config.yaml",
		},
		{
			name:     "config flag with single dash",
			args:     []string{"gum", "-config", "/path/to/config.json", "input"},
			expected: "/path/to/config.json",
		},
		{
			name:     "config flag with single dash and equals",
			args:     []string{"gum", "-config=/path/to/config.toml", "confirm"},
			expected: "/path/to/config.toml",
		},
		{
			name:     "config flag at end",
			args:     []string{"gum", "choose", "--config", "config.yaml"},
			expected: "config.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractConfigFlagFromArgs(tt.args)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGetConfigFileFormat(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{
			name:     "yaml extension",
			path:     "/path/to/config.yaml",
			expected: "yaml",
		},
		{
			name:     "yml extension",
			path:     "/path/to/config.yml",
			expected: "yaml",
		},
		{
			name:     "json extension",
			path:     "/path/to/config.json",
			expected: "json",
		},
		{
			name:     "toml extension",
			path:     "/path/to/config.toml",
			expected: "toml",
		},
		{
			name:     "uppercase extension",
			path:     "/path/to/config.YAML",
			expected: "yaml",
		},
		{
			name:     "unknown extension",
			path:     "/path/to/config.txt",
			expected: "",
		},
		{
			name:     "no extension",
			path:     "/path/to/config",
			expected: "",
		},
		{
			name:     "relative path",
			path:     "./config.yaml",
			expected: "yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getConfigFileFormat(tt.path)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}
