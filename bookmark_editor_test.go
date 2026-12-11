package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBookmarkEditorDraft(t *testing.T) {
	initial := []byte("# Keep this comment.\nmenu:\n  - label: Terminal\n    run: [terminal-fixture.exe, '--connect', '', 'a b']\n")
	path := filepath.Join(t.TempDir(), "bookmarks.yaml")
	if err := os.WriteFile(path, initial, 0600); err != nil {
		t.Fatal(err)
	}
	saves := 0
	editor := &BookmarkEditor{path: path, onSave: func() { saves++ }}
	if snapshot, err := editor.Reload(); err != nil || snapshot.Dirty || !bytes.Equal(editor.draft, initial) {
		t.Fatal(snapshot, err)
	}
	if _, err := editor.Edit("folder", nil, editValues{Label: "New folder"}); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Move([]int{0}, []int{1}, 0); err != nil {
		t.Fatal(err)
	}
	snapshot, err := editor.Edit("rename", []int{0, 0}, editValues{Label: "Renamed"})
	if err != nil || !snapshot.Dirty || !strings.Contains(string(editor.draft), "# Keep this comment.") {
		t.Fatal(snapshot, err)
	}
	leaf := snapshot.Entries[0].Items[0]
	if leaf.Label != "Renamed" || len(leaf.Run) != 4 || leaf.Run[2] != "" || leaf.Run[3] != "a b" {
		t.Fatal(leaf)
	}
	if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, initial) || saves != 0 {
		t.Fatal(string(disk), err, saves)
	}
	if _, err := editor.Move([]int{0}, []int{0}, 0); err == nil {
		t.Fatal("accepted move into self")
	}
	if saved, err := editor.Save(); err != nil || saved.Dirty || saves != 1 {
		t.Fatal(saved, err, saves)
	}
	if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, editor.draft) {
		t.Fatal(string(disk), err)
	}
	if backup, err := os.ReadFile(path + ".bak"); err != nil || !bytes.Equal(backup, initial) {
		t.Fatal(string(backup), err)
	}
	if _, err := editor.Edit("rename", []int{0}, editValues{Label: "Not saved"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, initial, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Save(); err == nil || saves != 1 {
		t.Fatal("overwrote external change")
	}
	if snapshot, err := editor.Reload(); err != nil || snapshot.Dirty || !bytes.Equal(editor.draft, initial) {
		t.Fatal(snapshot, err)
	}
}

func TestBookmarkEditorDuplicateAndDelete(t *testing.T) {
	initial := []byte("menu:\n  - label: Servers\n    items:\n      - label: SSH\n        # Keep the argument structure.\n        run: [terminal-fixture.exe, '--connect', '', 'host name']\n  - separator: true\n")
	editor := &BookmarkEditor{base: initial, draft: initial}
	result, err := editor.Edit("duplicate", []int{0}, editValues{})
	if err != nil || len(result.Entries) != 3 || result.Entries[1].Label != "Servers (copie)" || !result.Entries[2].Separator {
		t.Fatal(result, err)
	}
	if got := result.Entries[1].Items[0]; got.Label != "SSH" || len(got.Run) != 4 || got.Run[0] != "terminal-fixture.exe" || got.Run[2] != "" || got.Run[3] != "host name" {
		t.Fatal(got)
	}
	if strings.Count(string(editor.draft), "# Keep the argument structure.") != 2 {
		t.Fatal(string(editor.draft))
	}
	if _, err := editor.Edit("duplicate", []int{1, 0}, editValues{}); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Edit("delete", []int{1, 0}, editValues{}); err != nil {
		t.Fatal(err)
	}
	result, err = editor.Edit("delete", []int{1}, editValues{})
	if err != nil || len(result.Entries) != 2 || result.Entries[0].Label != "Servers" || result.Entries[0].Items[0].Label != "SSH" {
		t.Fatal(result, err)
	}
}

func TestBookmarkEditorDuplicateRejectsNestedAnchor(t *testing.T) {
	initial := []byte("menu: [{label: Folder, items: [{label: SSH, run: &cmd [terminal-fixture.exe]}]}, {label: Another, run: *cmd}]")
	editor := &BookmarkEditor{base: initial, draft: initial}
	if _, err := editor.Edit("duplicate", []int{0}, editValues{}); err == nil || !bytes.Equal(editor.draft, initial) {
		t.Fatal("duplicate should not change the draft or redirect the alias")
	}
}

func TestBookmarkEditorClipboard(t *testing.T) {
	initial := []byte("menu:\n  - label: Source\n    items:\n      - label: SSH\n        # A private note in the draft only.\n        run: [terminal-fixture.exe, '--connect', 'example.invalid']\n  - label: Destination\n    items: []\n")
	editor := &BookmarkEditor{base: initial, draft: initial}
	if _, err := editor.Paste([]int{1}, 0); err == nil {
		t.Fatal("pasted an empty clipboard")
	}
	copied, err := editor.Copy([]int{0})
	if err != nil || !copied.CanPaste || copied.Dirty {
		t.Fatal(copied, err)
	}
	if _, err := editor.Edit("rename", []int{0, 0}, editValues{Label: "Renamed since copy"}); err != nil {
		t.Fatal(err)
	}
	pasted, err := editor.Paste([]int{1}, 0)
	if err != nil || !pasted.Dirty || pasted.Entries[1].Items[0].Items[0].Label != "SSH" {
		t.Fatal(pasted, err)
	}
	if !strings.Contains(string(editor.draft), "# A private note in the draft only.") || pasted.Entries[0].Items[0].Label != "Renamed since copy" {
		t.Fatal(string(editor.draft))
	}
}

func TestBookmarkEditorCreatesUnfinishedShortcut(t *testing.T) {
	initial := []byte("menu: [{label: Folder, items: []}]\n")
	path := filepath.Join(t.TempDir(), "bookmarks.yaml")
	if err := os.WriteFile(path, initial, 0600); err != nil {
		t.Fatal(err)
	}
	editor := &BookmarkEditor{base: initial, draft: initial, path: path}
	created, err := editor.Edit("item", nil, editValues{Label: "Nouveau raccourci"})
	if err != nil || !created.Dirty || created.Unfinished != 1 || len(created.Entries) != 2 {
		t.Fatal(created, err)
	}
	if _, err := ParseConfig(editor.draft); err == nil {
		t.Fatal("the tray accepted an unfinished shortcut")
	}
	if _, err := editor.Save(); err == nil {
		t.Fatal("saved unfinished shortcut")
	}
	if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, initial) {
		t.Fatal(string(disk), err)
	}
	if _, err := editor.Move([]int{1}, []int{0}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Edit("rename", []int{0, 0}, editValues{Label: "Quick link"}); err != nil {
		t.Fatal(err)
	}
	ready, err := editor.Edit("properties", []int{0, 0}, editValues{Label: "Quick link", Open: "https://example.invalid"})
	if err != nil || ready.Unfinished != 0 {
		t.Fatal(ready, err)
	}
	if saved, err := editor.Save(); err != nil || saved.Dirty {
		t.Fatal(saved, err)
	}
}

func TestBookmarkEditorRunUsesDraft(t *testing.T) {
	initial := []byte(`menu:
  - label: Folder
    items:
      - label: Command
        run: [./missing-command.exe]
      - separator: true
`)
	path := filepath.Join(t.TempDir(), "bookmarks.yaml")
	if err := os.WriteFile(path, initial, 0600); err != nil {
		t.Fatal(err)
	}
	editor := &BookmarkEditor{path: path, onSave: func() { t.Fatal("Run must not save") }}
	if _, err := editor.Reload(); err != nil {
		t.Fatal(err)
	}
	if err := editor.Run([]int{0, 0}); err == nil {
		t.Fatal("missing executable did not report a launch error")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Edit("properties", []int{0, 0}, editValues{
		Label: "Command", Run: []string{executable, "-test.run=^$"}, Dir: ".",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Edit("item", []int{0}, editValues{Label: "Unfinished"}); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]int{nil, {0}, {0, 1}, {0, 2}, {0, 3}} {
		if err := editor.Run(invalid); err == nil {
			t.Fatalf("launched non-runnable path %v", invalid)
		}
	}
	draft := bytes.Clone(editor.draft)
	if err := editor.Run([]int{0, 0}); err != nil {
		t.Fatal(err)
	}
	if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, initial) || !bytes.Equal(editor.draft, draft) {
		t.Fatal("Run changed the configuration", err)
	}
}
