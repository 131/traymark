package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

type editRequest struct {
	Path   []int
	Action string
	Data   []byte
}

type editValues struct {
	Label string
	Run   []string
	Open  string
	Dir   string
}

func entryAt(config *Config, path []int) (Entry, error) {
	entries := config.Menu
	for i, index := range path {
		if index < 0 || index >= len(entries) {
			return Entry{}, errors.New("Entrée introuvable ; rechargez la configuration.")
		}
		entry := entries[index]
		if i == len(path)-1 {
			return entry, nil
		}
		entries = entry.Items
	}
	return Entry{}, errors.New("Aucune entrée sélectionnée.")
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func setMappingValue(node *yaml.Node, key string, value any) {
	var encoded yaml.Node
	_ = encoded.Encode(value)
	if existing := mappingValue(node, key); existing != nil {
		encoded.HeadComment, encoded.LineComment, encoded.FootComment = existing.HeadComment, existing.LineComment, existing.FootComment
		*existing = encoded
		return
	}
	node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, &encoded)
}

func removeMappingValue(node *yaml.Node, key string) {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			node.Content = append(node.Content[:i], node.Content[i+2:]...)
			return
		}
	}
}

func editedConfig(request editRequest, values editValues) ([]byte, error) {
	config, err := parseConfig(request.Data, true)
	if err != nil {
		return nil, err
	}
	var entry Entry
	if len(request.Path) == 0 {
		if request.Action != "folder" && request.Action != "item" {
			return nil, errors.New("Aucune entrée sélectionnée.")
		}
	} else {
		entry, err = entryAt(config, request.Path)
		if err != nil {
			return nil, err
		}
		if entry.Separator && request.Action != "delete" && request.Action != "duplicate" {
			return nil, errors.New("Un séparateur ne peut pas être modifié.")
		}
	}
	var document yaml.Node
	if err := yaml.Unmarshal(request.Data, &document); err != nil {
		return nil, err
	}
	root := document.Content[0]
	parent := request.Path
	if len(parent) > 0 {
		parent = parent[:len(parent)-1]
	}
	sequence, err := yamlChildren(root, parent)
	if err != nil {
		return nil, err
	}
	var selected *yaml.Node
	if len(request.Path) > 0 {
		selected = sequence.Content[request.Path[len(request.Path)-1]]
		if selected.Kind != yaml.MappingNode || selected.Anchor != "" {
			return nil, errors.New("Les alias YAML doivent être édités dans le fichier.")
		}
	}
	switch request.Action {
	case "rename":
		setMappingValue(selected, "label", values.Label)
	case "duplicate":
		copy, err := duplicateNode(selected)
		if err != nil {
			return nil, err
		}
		if !entry.Separator {
			setMappingValue(copy, "label", entry.Label+" (copie)")
		}
		index := request.Path[len(request.Path)-1]
		insertYAMLChild(sequence, index+1, copy)
	case "delete":
		index := request.Path[len(request.Path)-1]
		sequence.Content = append(sequence.Content[:index], sequence.Content[index+1:]...)
	case "properties":
		setMappingValue(selected, "label", values.Label)
		if entry.Items == nil {
			setTarget(selected, values)
		}
	case "folder", "item":
		if entry.Items != nil {
			sequence, err = yamlChildren(root, request.Path)
			if err != nil {
				return nil, err
			}
		}
		created := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMappingValue(created, "label", values.Label)
		if request.Action == "folder" {
			setMappingValue(created, "items", []Entry{})
		} else {
			setTarget(created, values)
		}
		insertYAMLChild(sequence, len(sequence.Content), created)
	default:
		return nil, errors.New("Action inconnue.")
	}
	return encodeDraft(&document)
}

func encodeDraft(document *yaml.Node) ([]byte, error) {
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(2)
	if err := encoder.Encode(document); err != nil {
		return nil, err
	}
	if _, err := parseConfig(output.Bytes(), true); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

// Copying anchors could redirect aliases elsewhere in the document.
func duplicateNode(node *yaml.Node) (*yaml.Node, error) {
	if node.Anchor != "" || node.Kind == yaml.AliasNode {
		return nil, errors.New("Les ancres et alias YAML doivent être dupliqués dans le fichier.")
	}
	copy := *node
	copy.Content = slices.Clone(node.Content)
	for i, child := range node.Content {
		cloned, err := duplicateNode(child)
		if err != nil {
			return nil, err
		}
		copy.Content[i] = cloned
	}
	return &copy, nil
}

func setTarget(node *yaml.Node, values editValues) {
	if values.Run != nil {
		removeMappingValue(node, "open")
		setMappingValue(node, "run", values.Run)
		if values.Dir != "" {
			setMappingValue(node, "dir", values.Dir)
		} else {
			removeMappingValue(node, "dir")
		}
	} else {
		removeMappingValue(node, "run")
		removeMappingValue(node, "dir")
		setMappingValue(node, "open", values.Open)
	}
}

func writeConfig(path string, original, updated []byte) error {
	checkCurrent := func() error {
		current, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, original) {
			return errors.New("Le YAML a changé depuis l'ouverture du menu. Rechargez-le avant de modifier cette entrée.")
		}
		return nil
	}
	if err := checkCurrent(); err != nil {
		return err
	}
	if bytes.Equal(original, updated) {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".traymark-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if err := temporary.Chmod(info.Mode().Perm()); err != nil {
		temporary.Close()
		return err
	}
	_, writeErr := temporary.Write(updated)
	closeErr := temporary.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := checkCurrent(); err != nil {
		return err
	}
	if err := os.WriteFile(path+".bak", original, info.Mode().Perm()); err != nil {
		return fmt.Errorf("Sauvegarde : %w", err)
	}
	return os.Rename(temporary.Name(), path)
}
