package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeFileIcon(t *testing.T) {
	path := filepath.Join(os.Getenv("WINDIR"), "System32", "cmd.exe")
	data := nativeFileIcon(path)
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	opaque, transparent := false, false
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			opaque = opaque || a > 0
			transparent = transparent || a == 0
		}
	}
	if !opaque || !transparent {
		t.Fatal("icon lost transparency or is empty")
	}
	if nativeFileIcon(filepath.Join(t.TempDir(), "missing.exe")) != nil {
		t.Fatal("missing file has native icon")
	}
}
