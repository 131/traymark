package main

import (
	"slices"
	"testing"
)

func TestFolderFocusPreservesDraft(t *testing.T) {
	saved := []byte(`menu:
  - {label: Servers, items: [{label: Lab, items: []}]}
  - {label: Tools, items: []}
  - {label: Link, open: ./file.txt}
`)
	focus := focusForFolder(saved, []int{0, 0})
	if focus == nil || !slices.Equal(focus.resolve(saved), []int{0, 0}) {
		t.Fatal("saved nested folder not resolved")
	}
	editor := &BookmarkEditor{base: saved, draft: saved}
	if _, err := editor.Move([]int{0}, nil, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Edit("item", []int{0}, editValues{Label: "Unfinished"}); err != nil {
		t.Fatal(err)
	}
	editor.queueFolderFocus(focus)
	if result := editor.TakeFolderFocus(); result == nil || !slices.Equal(result.Path, []int{1, 0}) {
		t.Fatal(result)
	}
	snapshot, err := editor.snapshot()
	if err != nil || snapshot.Unfinished != 1 || editor.TakeFolderFocus() != nil {
		t.Fatal("request not consumed or draft overwritten", err)
	}
	if _, err := editor.Edit("rename", []int{1, 0}, editValues{Label: "Renamed"}); err != nil {
		t.Fatal(err)
	}
	if path := focus.resolve(editor.draft); path != nil {
		t.Fatal("selected a different folder", path)
	}
	if focusForFolder(saved, []int{2}) != nil {
		t.Fatal("leaf must not become a focus request")
	}
}

func TestFolderFocusDoesNotGuessDuplicateLabels(t *testing.T) {
	saved := []byte(`menu: [{label: Same, items: []}, {label: Same, items: []}]`)
	focus := focusForFolder(saved, []int{1})
	if focus == nil || !slices.Equal(focus.resolve(saved), []int{1}) {
		t.Fatal("the same snapshot must use the actual index")
	}
	changed := append([]byte("# altered\n"), saved...)
	if path := focus.resolve(changed); path != nil {
		t.Fatal("a changed snapshot must not guess between duplicate labels", path)
	}
}
