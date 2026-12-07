package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Menu []Entry `yaml:"menu"`
}

// An entry is a folder, a command, a file/URL, or a separator.
type Entry struct {
	Label     string   `yaml:"label,omitempty"`
	Icon      string   `yaml:"icon,omitempty"`
	Items     []Entry  `yaml:"items,omitempty"`
	Run       []string `yaml:"run,omitempty"`
	Open      string   `yaml:"open,omitempty"`
	Dir       string   `yaml:"dir,omitempty"`
	Separator bool     `yaml:"separator,omitempty"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseConfig(data)
}

func ParseConfig(data []byte) (*Config, error) {
	return parseConfig(data, false)
}

func parseConfig(data []byte, draft bool) (*Config, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("expected one YAML document")
	}
	if config.Menu == nil {
		return nil, errors.New("menu must be a list")
	}
	if err := validateEntries(config.Menu, "menu", draft); err != nil {
		return nil, err
	}
	return &config, nil
}

func validateEntries(entries []Entry, parent string, draft bool) error {
	for i, entry := range entries {
		path := fmt.Sprintf("%s[%d]", parent, i+1)
		count := 0
		for _, present := range []bool{entry.Items != nil, entry.Run != nil, entry.Open != "", entry.Separator} {
			if present {
				count++
			}
		}
		if count != 1 && !(draft && count == 0) {
			return fmt.Errorf("%s: choose exactly one of items, run, open, separator", path)
		}
		if entry.Separator {
			if entry.Label != "" || entry.Dir != "" || entry.Icon != "" {
				return fmt.Errorf("%s: separator cannot have label, dir or icon", path)
			}
			continue
		}
		if strings.TrimSpace(entry.Label) == "" {
			return fmt.Errorf("%s: label is required", path)
		}
		if entry.Icon != "" && !knownIcon(entry.Icon) {
			return fmt.Errorf("%s: unknown catalogue icon %q", path, entry.Icon)
		}
		if entry.Dir != "" && entry.Run == nil {
			return fmt.Errorf("%s: dir requires run", path)
		}
		if entry.Run != nil && (len(entry.Run) == 0 || strings.TrimSpace(entry.Run[0]) == "") {
			return fmt.Errorf("%s: run requires an executable", path)
		}
		if entry.Items != nil {
			if err := validateEntries(entry.Items, path+".items", draft); err != nil {
				return err
			}
		}
	}
	return nil
}

func ConfigPath(explicit, home string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	path := filepath.Join(home, ".traymark.yaml")
	if _, err := os.Lstat(path); err == nil {
		return path, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}

	// Keep existing shortcut menus usable after the rename, without moving them.
	legacy := filepath.Join(home, ".ttysrc.yaml")
	if _, err := os.Lstat(legacy); err == nil {
		return legacy, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return path, nil
}
