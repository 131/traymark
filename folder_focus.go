package main

import "crypto/sha256"

const revealFolderEvent = "traymark:reveal-folder"

type folderFocus struct {
	path   []int
	labels []string
	menu   [32]byte
}

type FolderSelection struct {
	Path []int `json:"path"`
}

func focusForFolder(data []byte, path []int) *folderFocus {
	config, err := ParseConfig(data)
	if err != nil || len(path) == 0 {
		return nil
	}
	focus := &folderFocus{path: path, menu: sha256.Sum256(data)}
	entries := config.Menu
	for _, index := range path {
		if index < 0 || index >= len(entries) || entries[index].Items == nil {
			return nil
		}
		entry := entries[index]
		focus.labels = append(focus.labels, entry.Label)
		entries = entry.Items
	}
	return focus
}

func (f *folderFocus) resolve(draft []byte) []int {
	if sha256.Sum256(draft) == f.menu {
		return f.path
	}
	config, err := parseConfig(draft, true)
	if err != nil {
		return nil
	}
	// A changed draft can have moved rows. Only use labels when unambiguous.
	entries := config.Menu
	var path []int
	for _, label := range f.labels {
		match := -1
		for i, entry := range entries {
			if entry.Items != nil && entry.Label == label {
				if match >= 0 {
					return nil
				}
				match = i
			}
		}
		if match < 0 {
			return nil
		}
		path = append(path, match)
		entries = entries[match].Items
	}
	return path
}

func (e *BookmarkEditor) queueFolderFocus(focus *folderFocus) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.focus = focus
}

func (e *BookmarkEditor) TakeFolderFocus() *FolderSelection {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.focus == nil {
		return nil
	}
	focus := e.focus
	e.focus = nil
	return &FolderSelection{Path: focus.resolve(e.draft)}
}
