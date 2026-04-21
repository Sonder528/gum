// Package config handles configuration file loading for Gum.
package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// ConfigFile represents a configuration file path and its format.
type ConfigFile struct {
	Path   string
	Format string
}

// FindConfigFiles returns a list of configuration file paths to try loading,
// in order of priority (last one wins).
//
// The search order is:
// 1. .gum.yaml, .gum.yml, .gum.json, .gum.toml in current directory
// 2. gum.yaml, gum.yml, gum.json, gum.toml in current directory
// 3. $XDG_CONFIG_HOME/gum/config.{yaml,yml,json,toml}
// 4. ~/.config/gum/config.{yaml,yml,json,toml}
// 5. ~/.gum.{yaml,yml,json,toml}
// 6. Windows: %APPDATA%\gum\config.*
func FindConfigFiles() []ConfigFile {
	var configFiles []ConfigFile

	formats := []struct {
		ext    string
		format string
	}{
		{".yaml", "yaml"},
		{".yml", "yaml"},
		{".json", "json"},
		{".toml", "toml"},
	}

	cwd, err := os.Getwd()
	if err == nil {
		for _, f := range formats {
			path := filepath.Join(cwd, ".gum"+f.ext)
			if fileExists(path) {
				configFiles = append(configFiles, ConfigFile{Path: path, Format: f.format})
			}
		}

		for _, f := range formats {
			path := filepath.Join(cwd, "gum"+f.ext)
			if fileExists(path) {
				configFiles = append(configFiles, ConfigFile{Path: path, Format: f.format})
			}
		}
	}

	if xdgConfigHome := os.Getenv("XDG_CONFIG_HOME"); xdgConfigHome != "" {
		for _, f := range formats {
			path := filepath.Join(xdgConfigHome, "gum", "config"+f.ext)
			if fileExists(path) {
				configFiles = append(configFiles, ConfigFile{Path: path, Format: f.format})
			}
		}
	}

	if homeDir, err := os.UserHomeDir(); err == nil {
		for _, f := range formats {
			path := filepath.Join(homeDir, ".config", "gum", "config"+f.ext)
			if fileExists(path) {
				configFiles = append(configFiles, ConfigFile{Path: path, Format: f.format})
			}
		}

		for _, f := range formats {
			path := filepath.Join(homeDir, ".gum"+f.ext)
			if fileExists(path) {
				configFiles = append(configFiles, ConfigFile{Path: path, Format: f.format})
			}
		}
	}

	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			for _, f := range formats {
				path := filepath.Join(appData, "gum", "config"+f.ext)
				if fileExists(path) {
					configFiles = append(configFiles, ConfigFile{Path: path, Format: f.format})
				}
			}
		}
	}

	return configFiles
}

// GroupByFormat groups configuration files by their format.
func GroupByFormat(files []ConfigFile) map[string][]string {
	result := make(map[string][]string)
	for _, f := range files {
		result[f.Format] = append(result[f.Format], f.Path)
	}
	return result
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return err == nil && !info.IsDir()
}
