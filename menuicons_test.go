package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestCatalogue(t *testing.T) {
	for _, name := range []string{"folder", "terminal", "web", "file", "script", "settings", "reload", "quit", "putty"} {
		img, err := png.Decode(bytes.NewReader(catalogueIcon(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
			t.Fatal(name, img.Bounds())
		}
		if !knownIcon(name) {
			t.Fatal(name)
		}
	}
	if _, err := ParseConfig([]byte("menu: [{label: Shell, run: [ssh], icon: absent}]")); err == nil {
		t.Fatal("unknown icon accepted")
	}
	if _, err := ParseConfig([]byte("menu: [{label: Shell, run: [ssh], icon: terminal}]")); err != nil {
		t.Fatal(err)
	}
}
