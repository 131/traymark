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
	if len(config.Menu) == 0 {
		return nil, errors.New("menu must contain at least one entry")
	}
	if err := validateEntries(config.Menu, "menu"); err != nil {
		return nil, err
	}
	return &config, nil
}

func validateEntries(entries []Entry, parent string) error {
	for i, entry := range entries {
		path := fmt.Sprintf("%s[%d]", parent, i+1)
		count := 0
		for _, present := range []bool{entry.Items != nil, entry.Run != nil, entry.Open != "", entry.Separator} {
			if present {
				count++
			}
		}
		if count != 1 {
			return fmt.Errorf("%s: choose exactly one of items, run, open, separator", path)
		}
		if entry.Separator {
			if entry.Label != "" || entry.Dir != "" {
				return fmt.Errorf("%s: separator cannot have label or dir", path)
			}
			continue
		}
		if strings.TrimSpace(entry.Label) == "" {
			return fmt.Errorf("%s: label is required", path)
		}
		if entry.Dir != "" && entry.Run == nil {
			return fmt.Errorf("%s: dir requires run", path)
		}
		if entry.Run != nil && (len(entry.Run) == 0 || strings.TrimSpace(entry.Run[0]) == "") {
			return fmt.Errorf("%s: run requires an executable", path)
		}
		if entry.Items != nil {
			if len(entry.Items) == 0 {
				return fmt.Errorf("%s: folder is empty", path)
			}
			if err := validateEntries(entry.Items, path+".items"); err != nil {
				return err
			}
		}
	}
	return nil
}

func ConfigPath(explicit, executable, userConfig string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	portable := filepath.Join(filepath.Dir(executable), ".ttysrc.yaml")
	if _, err := os.Stat(portable); err == nil {
		return portable, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return filepath.Join(userConfig, "ttys-bookmarks", "settings.yaml"), nil
}
