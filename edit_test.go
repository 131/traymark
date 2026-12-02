package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var editFixture = []byte(`# Keep this personal note.
menu:
  - label: Servers # folder note
    items:
      - label: Old label
        run: [ssh, '-p', '2222', 'example.invalid']
        icon: terminal
      - label: Untouched
        open: https://example.invalid
  - label: Root item
    open: ./file.txt
`)

func TestEditEntry(t *testing.T) {
	for _, action := range []string{"properties", "rename", "folder", "item"} {
		t.Run(action, func(t *testing.T) {
			values := editValues{Label: "New name", Run: []string{"new.exe", "with spaces", "a&b"}, Dir: "./work"}
			result, err := editedConfig(editRequest{Path: []int{0, 0}, Action: action, Data: editFixture}, values)
			if err != nil {
				t.Fatal(err)
			}
			config, err := ParseConfig(result)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(result, []byte("# Keep this personal note.")) || !bytes.Contains(result, []byte("# folder note")) {
				t.Fatal("comments lost")
			}
			if config.Menu[0].Items[1].Label != "Untouched" || config.Menu[1].Open != "./file.txt" {
				t.Fatal("unrelated entry changed")
			}
			selected := config.Menu[0].Items[0]
			if action == "rename" && (selected.Label != "New name" || selected.Run[3] != "example.invalid" || selected.Icon != "terminal") {
				t.Fatal(selected)
			}
			if action == "properties" && (selected.Label != "New name" || selected.Run[1] != "with spaces" || selected.Dir != "./work" || selected.Icon != "terminal") {
				t.Fatal(selected)
			}
			if action == "folder" || action == "item" {
				created := config.Menu[0].Items[2]
				if created.Label != "New name" {
					t.Fatal(created)
				}
				if action == "folder" && created.Items == nil {
					t.Fatal("empty folder not preserved")
				}
			}
		})
	}
}

func TestFolderPropertiesPreserveChildren(t *testing.T) {
	data, err := editedConfig(editRequest{Path: []int{0}, Action: "properties", Data: editFixture}, editValues{Label: "Renamed folder"})
	if err != nil {
		t.Fatal(err)
	}
	config, _ := ParseConfig(data)
	folder := config.Menu[0]
	if folder.Label != "Renamed folder" || len(folder.Items) != 2 || folder.Items[0].Run[3] != "example.invalid" || folder.Items[1].Label != "Untouched" {
		t.Fatal(folder)
	}
}

func TestCreateInsideFolderAndRootSibling(t *testing.T) {
	data, err := editedConfig(editRequest{Path: []int{0}, Action: "folder", Data: editFixture}, editValues{Label: "Empty"})
	if err != nil {
		t.Fatal(err)
	}
	data, err = editedConfig(editRequest{Path: []int{0, 2}, Action: "item", Data: data}, editValues{Label: "Child", Open: "./child.txt"})
	if err != nil {
		t.Fatal(err)
	}
	data, err = editedConfig(editRequest{Path: []int{1}, Action: "folder", Data: data}, editValues{Label: "Root folder"})
	if err != nil {
		t.Fatal(err)
	}
	config, _ := ParseConfig(data)
	if config.Menu[0].Items[2].Items[0].Label != "Child" || config.Menu[2].Label != "Root folder" {
		t.Fatal("wrong creation location")
	}
}

func TestEditSavePreservesExternalChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(path, editFixture, 0600); err != nil {
		t.Fatal(err)
	}
	request := editRequest{Path: []int{0, 0}, Action: "properties", Data: editFixture}
	if err := saveEdit(path, request, editValues{Label: "Saved", Open: "./saved.txt"}); err != nil {
		t.Fatal(err)
	}
	backup, _ := os.ReadFile(path + ".bak")
	if !bytes.Equal(backup, editFixture) {
		t.Fatal("backup differs from original")
	}
	saved, _ := os.ReadFile(path)
	if err := saveEdit(path, request, editValues{Label: "Stale", Open: "./stale.txt"}); err == nil {
		t.Fatal("stale edit accepted")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(saved, after) {
		t.Fatal("external change overwritten")
	}
	request.Data = saved
	if err := saveEdit(path, request, editValues{Label: "", Open: "./saved.txt"}); err == nil {
		t.Fatal("invalid label accepted")
	}
	after, _ = os.ReadFile(path)
	if !bytes.Equal(saved, after) {
		t.Fatal("failed validation modified file")
	}
}

func TestEditAliasRejected(t *testing.T) {
	data := []byte("menu:\n  - &shared {label: Shared, open: ./test}\n  - *shared\n")
	for _, path := range [][]int{{0}, {1}} {
		_, err := editedConfig(editRequest{Path: path, Action: "properties", Data: data}, editValues{Label: "Renamed"})
		if err == nil || !strings.Contains(err.Error(), "alias") {
			t.Fatal(err)
		}
	}
}

func TestDeleteEntry(t *testing.T) {
	for _, path := range [][]int{{0, 0}, {0}, {1}} {
		t.Run(fmt.Sprint(path), func(t *testing.T) {
			result, err := editedConfig(editRequest{Path: path, Action: "delete", Data: editFixture}, editValues{})
			if err != nil {
				t.Fatal(err)
			}
			config, err := ParseConfig(result)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(result, []byte("# Keep this personal note.")) {
				t.Fatal("unrelated comment lost")
			}
			if len(path) == 2 {
				if len(config.Menu[0].Items) != 1 || config.Menu[0].Items[0].Label != "Untouched" || config.Menu[1].Open != "./file.txt" {
					t.Fatal(config)
				}
			} else if len(config.Menu) != 1 {
				t.Fatal(config)
			}
		})
	}
}

func TestDeleteLastEntry(t *testing.T) {
	for _, data := range []string{"menu: [{label: Last, open: ./last}]", "menu: [{label: Folder, items: [{label: Last, open: ./last}]}]"} {
		path := []int{0}
		if strings.Contains(data, "items") {
			path = []int{0, 0}
		}
		result, err := editedConfig(editRequest{Path: path, Action: "delete", Data: []byte(data)}, editValues{})
		if err != nil {
			t.Fatal(err)
		}
		config, err := ParseConfig(result)
		if err != nil {
			t.Fatal(err)
		}
		if len(path) == 1 && len(config.Menu) != 0 {
			t.Fatal(config)
		}
		if len(path) == 2 && (config.Menu[0].Items == nil || len(config.Menu[0].Items) != 0) {
			t.Fatal(config)
		}
	}
}

func TestDeleteSaveBackupAndConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(path, editFixture, 0600); err != nil {
		t.Fatal(err)
	}
	request := editRequest{Path: []int{0}, Action: "delete", Data: editFixture}
	if err := saveEdit(path, request, editValues{}); err != nil {
		t.Fatal(err)
	}
	backup, _ := os.ReadFile(path + ".bak")
	if !bytes.Equal(backup, editFixture) {
		t.Fatal("backup differs")
	}
	saved, _ := os.ReadFile(path)
	if err := saveEdit(path, request, editValues{}); err == nil {
		t.Fatal("stale delete accepted")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(saved, after) {
		t.Fatal("stale delete changed file")
	}
}
