package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestCatalogue(t *testing.T) {
	for _, name := range []string{"folder", "terminal", "web", "file", "script", "settings", "reload", "quit"} {
		img, err := png.Decode(bytes.NewReader(catalogueIcon(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
			t.Fatal(name, img.Bounds())
		}
	}
}

func TestAutomaticFallbackIcons(t *testing.T) {
	for _, tc := range []struct {
		entry Entry
		want  string
	}{
		{Entry{Items: []Entry{}}, "folder"},
		{Entry{Run: []string{"terminal-fixture.exe"}}, "terminal"},
		{Entry{Run: []string{"pwsh.exe"}}, "script"},
		{Entry{Open: "https://example.invalid"}, "web"},
		{Entry{Open: "./example.txt"}, "file"},
	} {
		if got := fallbackIcon(tc.entry); got != tc.want {
			t.Errorf("fallback for %+v = %q, want %q", tc.entry, got, tc.want)
		}
	}
}
