package main

import (
	"errors"
	"slices"

	"gopkg.in/yaml.v3"
)

type moveRequest struct {
	From   []int
	Parent []int
	Index  int
	Data   []byte
}

func childEntries(config *Config, parent []int) ([]Entry, error) {
	if len(parent) == 0 {
		return config.Menu, nil
	}
	entry, err := entryAt(config, parent)
	if err != nil {
		return nil, err
	}
	if entry.Items == nil {
		return nil, errors.New("La destination n'est pas un dossier.")
	}
	return entry.Items, nil
}

func validateMove(config *Config, request moveRequest) error {
	entry, err := entryAt(config, request.From)
	if err != nil {
		return err
	}
	if entry.Separator {
		return errors.New("Un séparateur ne peut pas être déplacé.")
	}
	if len(request.Parent) >= len(request.From) && slices.Equal(request.Parent[:len(request.From)], request.From) {
		return errors.New("Impossible de déplacer un dossier dans lui-même.")
	}
	entries, err := childEntries(config, request.Parent)
	if err != nil {
		return err
	}
	if request.Index < 0 || request.Index > len(entries) {
		return errors.New("Position de destination invalide.")
	}
	return nil
}

func yamlChildren(root *yaml.Node, parent []int) (*yaml.Node, error) {
	sequence := mappingValue(root, "menu")
	for depth := 0; ; depth++ {
		if sequence == nil || sequence.Kind != yaml.SequenceNode || sequence.Anchor != "" {
			return nil, errors.New("Les alias YAML doivent être édités dans le fichier.")
		}
		if depth == len(parent) {
			return sequence, nil
		}
		if parent[depth] < 0 || parent[depth] >= len(sequence.Content) {
			return nil, errors.New("Dossier introuvable.")
		}
		node := sequence.Content[parent[depth]]
		if node.Kind != yaml.MappingNode || node.Anchor != "" {
			return nil, errors.New("Les alias YAML doivent être édités dans le fichier.")
		}
		sequence = mappingValue(node, "items")
	}
}

func movedConfig(request moveRequest) ([]byte, error) {
	config, err := parseConfig(request.Data, true)
	if err != nil {
		return nil, err
	}
	if err := validateMove(config, request); err != nil {
		return nil, err
	}
	var document yaml.Node
	if err := yaml.Unmarshal(request.Data, &document); err != nil {
		return nil, err
	}
	fromParent := request.From[:len(request.From)-1]
	fromIndex := request.From[len(request.From)-1]
	if slices.Equal(fromParent, request.Parent) && (request.Index == fromIndex || request.Index == fromIndex+1) {
		return request.Data, nil
	}
	source, err := yamlChildren(document.Content[0], fromParent)
	if err != nil {
		return nil, err
	}
	destination, err := yamlChildren(document.Content[0], request.Parent)
	if err != nil {
		return nil, err
	}
	node := source.Content[fromIndex]
	if node.Kind != yaml.MappingNode || node.Anchor != "" {
		return nil, errors.New("Les alias YAML doivent être édités dans le fichier.")
	}
	// Resolve both sequences before removing the source: sibling indices may shift.
	source.Content = append(source.Content[:fromIndex], source.Content[fromIndex+1:]...)
	index := request.Index
	if source == destination && fromIndex < index {
		index--
	}
	insertYAMLChild(destination, index, node)
	return encodeDraft(&document)
}

func insertYAMLChild(sequence *yaml.Node, index int, node *yaml.Node) {
	if len(sequence.Content) == 0 {
		sequence.Style &^= yaml.FlowStyle
	}
	sequence.Content = slices.Insert(sequence.Content, index, node)
}
