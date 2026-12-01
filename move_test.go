package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

var moveFixture = []byte(`# Keep order notes.
menu:
  - label: A
    items:
      - label: Alpha # move this note with the entry
        run: [ssh, example.invalid]
        icon: terminal
      - label: Beta
        open: ./beta.txt
      - label: Subfolder
        items: []
  - label: B
    items: []
  - label: Root
    run: [cmd.exe, /c, exit]
`)

func TestMoveWithinFolder(t *testing.T) {
	result, err := movedConfig(moveRequest{From: []int{0, 0}, Parent: []int{0}, Index: 3, Data: moveFixture})
	if err != nil {
		t.Fatal(err)
	}
	config, _ := ParseConfig(result)
	if config.Menu[0].Items[0].Label != "Beta" || config.Menu[0].Items[2].Label != "Alpha" {
		t.Fatal("wrong order")
	}
	if config.Menu[0].Items[2].Icon != "terminal" || !bytes.Contains(result, []byte("# move this note with the entry")) {
		t.Fatal("entry metadata lost")
	}
}

func TestMoveAcrossFoldersAndRoot(t *testing.T) {
	result, err := movedConfig(moveRequest{From: []int{0, 0}, Parent: []int{1}, Index: 0, Data: moveFixture})
	if err != nil {
		t.Fatal(err)
	}
	config, _ := ParseConfig(result)
	if len(config.Menu[0].Items) != 2 || config.Menu[1].Items[0].Label != "Alpha" {
		t.Fatal("cross-folder move failed")
	}
	result, err = movedConfig(moveRequest{From: []int{1, 0}, Parent: nil, Index: 0, Data: result})
	if err != nil {
		t.Fatal(err)
	}
	config, _ = ParseConfig(result)
	if config.Menu[0].Label != "Alpha" || config.Menu[2].Items == nil || len(config.Menu[2].Items) != 0 {
		t.Fatal("root move or empty source folder failed")
	}
}

func TestMoveFolderKeepsChildrenAndResolvesShiftedDestination(t *testing.T) {
	result, err := movedConfig(moveRequest{From: []int{0}, Parent: []int{1}, Index: 0, Data: moveFixture})
	if err != nil {
		t.Fatal(err)
	}
	config, _ := ParseConfig(result)
	if len(config.Menu) != 2 || config.Menu[0].Label != "B" || config.Menu[0].Items[0].Items[0].Label != "Alpha" {
		t.Fatal("folder contents or shifted destination lost")
	}
}

func TestMoveRejectsCyclesAndInvalidDestinations(t *testing.T) {
	for _, request := range []moveRequest{
		{From: []int{0}, Parent: []int{0}, Index: 0},
		{From: []int{0}, Parent: []int{0, 2}, Index: 0},
		{From: []int{0}, Parent: []int{2}, Index: 0},
		{From: []int{99}, Index: 0},
		{From: []int{2}, Index: 99},
		{From: nil, Index: 0},
	} {
		request.Data = moveFixture
		if _, err := movedConfig(request); err == nil {
			t.Fatal("invalid move accepted", request)
		}
	}
}

func TestMoveNoOpPreservesFileAndBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rc.yaml")
	if err := os.WriteFile(path, moveFixture, 0600); err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{0, 1} {
		request := moveRequest{From: []int{0, 0}, Parent: []int{0}, Index: index, Data: moveFixture}
		if err := saveMove(path, request); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(path)
	if !bytes.Equal(data, moveFixture) {
		t.Fatal("no-op reformatted file")
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatal("no-op created backup")
	}
}

func TestMoveSaveBackupAndConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rc.yaml")
	if err := os.WriteFile(path, moveFixture, 0600); err != nil {
		t.Fatal(err)
	}
	request := moveRequest{From: []int{2}, Parent: []int{1}, Index: 0, Data: moveFixture}
	if err := saveMove(path, request); err != nil {
		t.Fatal(err)
	}
	backup, _ := os.ReadFile(path + ".bak")
	if !bytes.Equal(backup, moveFixture) {
		t.Fatal("original backup missing")
	}
	if err := saveMove(path, request); err == nil {
		t.Fatal("stale drag overwrote newer data")
	}
}
