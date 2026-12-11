package main

import (
	"bytes"
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed editorui/*
var editorFiles embed.FS

var editorAssets, _ = fs.Sub(editorFiles, "editorui")

// BookmarkEditor keeps a validated YAML draft until the user explicitly saves.
type BookmarkEditor struct {
	mu        sync.Mutex
	path      string
	onSave    func()
	base      []byte
	draft     []byte
	clipboard *yaml.Node
	focus     *folderFocus
}

type EditorSnapshot struct {
	Version    string  `json:"version"`
	Entries    []Entry `json:"entries"`
	Dirty      bool    `json:"dirty"`
	Unfinished int     `json:"unfinished"`
	CanPaste   bool    `json:"canPaste"`
}

func (e *BookmarkEditor) snapshot() (EditorSnapshot, error) {
	cfg, err := parseConfig(e.draft, true)
	if err != nil {
		return EditorSnapshot{}, err
	}
	return EditorSnapshot{
		Version: version, Entries: cfg.Menu, Dirty: !bytes.Equal(e.base, e.draft),
		CanPaste: e.clipboard != nil, Unfinished: unfinishedEntries(cfg.Menu),
	}, nil
}

func unfinishedEntries(entries []Entry) int {
	count := 0
	for _, entry := range entries {
		if entry.Items != nil {
			count += unfinishedEntries(entry.Items)
		} else if !entry.Separator && entry.Run == nil && entry.Open == "" {
			count++
		}
	}
	return count
}

func (e *BookmarkEditor) Open() error {
	return openTarget(e.path)
}

// Run launches a shortcut from the applied draft, without saving it.
func (e *BookmarkEditor) Run(path []int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	cfg, err := parseConfig(e.draft, true)
	if err != nil {
		return err
	}
	entry, err := entryAt(cfg, path)
	if err != nil {
		return err
	}
	if entry.Open == "" && len(entry.Run) == 0 {
		return errors.New("Sélectionnez un raccourci avec une cible.")
	}
	return launch(entry, filepath.Dir(e.path))
}

func (e *BookmarkEditor) Reload() (EditorSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := os.ReadFile(e.path)
	if err != nil {
		return EditorSnapshot{}, err
	}
	if _, err := ParseConfig(data); err != nil {
		return EditorSnapshot{}, err
	}
	e.base, e.draft = data, data
	return e.snapshot()
}

func (e *BookmarkEditor) Edit(action string, path []int, values editValues) (EditorSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	next, err := editedConfig(editRequest{Action: action, Path: path, Data: e.draft}, values)
	if err != nil {
		return EditorSnapshot{}, err
	}
	e.draft = next
	return e.snapshot()
}

func (e *BookmarkEditor) Move(from, parent []int, index int) (EditorSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	next, err := movedConfig(moveRequest{From: from, Parent: parent, Index: index, Data: e.draft})
	if err != nil {
		return EditorSnapshot{}, err
	}
	e.draft = next
	return e.snapshot()
}

// The clipboard stays in the editor, not in the system clipboard.
func (e *BookmarkEditor) Copy(path []int) (EditorSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(path) == 0 || len(e.draft) == 0 {
		return EditorSnapshot{}, errors.New("Aucune entrée sélectionnée.")
	}
	var document yaml.Node
	if err := yaml.Unmarshal(e.draft, &document); err != nil {
		return EditorSnapshot{}, err
	}
	sequence, err := yamlChildren(document.Content[0], path[:len(path)-1])
	if err != nil {
		return EditorSnapshot{}, err
	}
	index := path[len(path)-1]
	if index < 0 || index >= len(sequence.Content) {
		return EditorSnapshot{}, errors.New("Entrée introuvable.")
	}
	node, err := duplicateNode(sequence.Content[index])
	if err != nil {
		return EditorSnapshot{}, err
	}
	e.clipboard = node
	return e.snapshot()
}

func (e *BookmarkEditor) Paste(parent []int, index int) (EditorSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.clipboard == nil || len(e.draft) == 0 {
		return EditorSnapshot{}, errors.New("Aucun raccourci copié.")
	}
	var document yaml.Node
	if err := yaml.Unmarshal(e.draft, &document); err != nil {
		return EditorSnapshot{}, err
	}
	sequence, err := yamlChildren(document.Content[0], parent)
	if err != nil {
		return EditorSnapshot{}, err
	}
	if index < 0 || index > len(sequence.Content) {
		return EditorSnapshot{}, errors.New("Position de destination invalide.")
	}
	node, err := duplicateNode(e.clipboard)
	if err != nil {
		return EditorSnapshot{}, err
	}
	insertYAMLChild(sequence, index, node)
	next, err := encodeDraft(&document)
	if err != nil {
		return EditorSnapshot{}, err
	}
	e.draft = next
	return e.snapshot()
}

func (e *BookmarkEditor) Save() (EditorSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !bytes.Equal(e.base, e.draft) {
		if _, err := ParseConfig(e.draft); err != nil {
			return EditorSnapshot{}, errors.New("Renseignez la cible des raccourcis incomplets avant d’enregistrer.")
		}
		if err := writeConfig(e.path, e.base, e.draft); err != nil {
			return EditorSnapshot{}, err
		}
		e.base = e.draft
		if e.onSave != nil {
			e.onSave()
		}
	}
	return e.snapshot()
}
