package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig(t *testing.T) {
	if _, err := ParseConfig(example); err != nil {
		t.Fatal(err)
	}
	for name, input := range map[string]string{
		"icon override":         `menu: [{label: Shell, run: [ssh], icon: terminal}]`,
		"typo":                  "menu: [{label: Test, runs: [test]}]",
		"two actions":           "menu: [{label: Test, run: [test], open: file}]",
		"empty executable":      "menu: [{label: Test, run: []}]",
		"empty label":           "menu: [{open: file}]",
		"separator with action": "menu: [{separator: true, open: file}]",
		"dir without command":   "menu: [{label: Test, open: file, dir: test}]",
		"multiple documents":    "menu: [{label: Test, run: [test]}]\n---\nmenu: []",
		"duplicate keys":        "menu: [{label: Test, label: Other, run: [test]}]",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseConfig([]byte(input)); err == nil {
				t.Fatal("accepted invalid config")
			}
		})
	}
	config, err := ParseConfig([]byte(`menu:
  - label: Folder
    items:
      - label: Shell
        run: ['tool.exe', 'argument with spaces', 'a&b', '']
  - separator: true
  - label: Link
    open: https://example.invalid
`))
	if err != nil {
		t.Fatal(err)
	}
	if config.Menu[0].Items[0].Run[1] != "argument with spaces" {
		t.Fatal("argument changed")
	}
}

func TestHomeConfig(t *testing.T) {
	dir := t.TempDir()
	path, err := ConfigPath("", dir)
	if err != nil || path != filepath.Join(dir, ".traymark.yaml") {
		t.Fatal(path, err)
	}
	path, err = ConfigPath(filepath.Join(dir, "custom.yaml"), "unused")
	if err != nil || path != filepath.Join(dir, "custom.yaml") {
		t.Fatal(path, err)
	}
}

func TestHomeConfigPrefersTraymarkAndFallsBackToLegacy(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, ".ttysrc.yaml")
	if err := os.WriteFile(legacy, example, 0600); err != nil {
		t.Fatal(err)
	}
	if path, err := ConfigPath("", dir); err != nil || path != legacy {
		t.Fatal(path, err)
	}
	current := filepath.Join(dir, ".traymark.yaml")
	if err := os.WriteFile(current, example, 0600); err != nil {
		t.Fatal(err)
	}
	if path, err := ConfigPath("", dir); err != nil || path != current {
		t.Fatal(path, err)
	}
}

func TestSeedPreservesExistingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.yaml")
	if err := seedConfig(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("invalid draft"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := seedConfig(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "invalid draft" {
		t.Fatal("configuration overwritten", err)
	}
}

func TestExpand(t *testing.T) {
	t.Setenv("TRAYMARK_TEST", "path with spaces")
	for _, input := range []string{"${TRAYMARK_TEST}/x", "%TRAYMARK_TEST%/x"} {
		if result := expand(input); result != "path with spaces/x" {
			t.Fatal(result)
		}
	}
	if result := expand("100% valid"); result != "100% valid" {
		t.Fatal(result)
	}
}
