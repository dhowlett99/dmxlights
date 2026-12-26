//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

func sanitizeFilename(name string) string {
	s := strings.TrimSpace(name)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.ReplaceAll(s, "\\", "-")
	s = strings.ReplaceAll(s, ":", "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return s
}

func getField(mapping *yaml.Node, key string) string {
	if mapping.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1].Value
		}
	}
	return ""
}

func hasField(mapping *yaml.Node, key string) bool {
	if mapping.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return true
		}
	}
	return false
}

func insertFieldAfter(mapping *yaml.Node, afterKey, newKey, newVal string) {
	if hasField(mapping, newKey) {
		return
	}
	kNode := &yaml.Node{Kind: yaml.ScalarNode, Value: newKey}
	vNode := &yaml.Node{Kind: yaml.ScalarNode, Value: newVal}

	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == afterKey {
			idx := i + 2
			mapping.Content = append(mapping.Content[:idx], append([]*yaml.Node{kNode, vNode}, mapping.Content[idx:]...)...)
			return
		}
	}
	mapping.Content = append(mapping.Content, kNode, vNode)
}

func defaultFixtureIcon(name, ftype string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "bar") || strings.Contains(lower, "tube") || strings.Contains(lower, "brick"):
		return "LED Bar (4 Dots)"
	case ftype == "scanner":
		return "Moving Head"
	case ftype == "projector":
		return "Laser"
	default:
		return "LED Par"
	}
}

func main() {
	inputFile := "fixtures.yaml"
	outDir := "fixturesLibrary"

	raw, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read %s: %v\n", inputFile, err)
		os.Exit(1)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse %s: %v\n", inputFile, err)
		os.Exit(1)
	}

	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		fmt.Fprintf(os.Stderr, "unexpected YAML structure in %s\n", inputFile)
		os.Exit(1)
	}

	root := doc.Content[0]
	var fixturesSeq *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == "fixtures" {
			fixturesSeq = root.Content[i+1]
			break
		}
	}

	if fixturesSeq == nil || fixturesSeq.Kind != yaml.SequenceNode {
		fmt.Fprintf(os.Stderr, "no 'fixtures' sequence found in %s\n", inputFile)
		os.Exit(1)
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create %s: %v\n", outDir, err)
		os.Exit(1)
	}

	for idx, item := range fixturesSeq.Content {
		name := getField(item, "name")
		if name == "" {
			name = fmt.Sprintf("fixture-%d", idx+1)
		}
		ftype := getField(item, "type")

		// Ensure description and icon exist to match single-fixture file format.
		insertFieldAfter(item, "number", "description", name)
		insertFieldAfter(item, "channels", "icon", defaultFixtureIcon(name, ftype))

		filename := sanitizeFilename(name) + ".yaml"
		outPath := filepath.Join(outDir, filename)

		// Write the fixture mapping directly at the top level (no "fixtures:" wrapper).
		singleDoc := &yaml.Node{
			Kind:    yaml.DocumentNode,
			Content: []*yaml.Node{item},
		}

		var sb strings.Builder
		enc := yaml.NewEncoder(&sb)
		enc.SetIndent(2)
		if err := enc.Encode(singleDoc); err != nil {
			fmt.Fprintf(os.Stderr, "failed to encode %s: %v\n", filename, err)
			os.Exit(1)
		}
		_ = enc.Close()

		if err := os.WriteFile(outPath, []byte(sb.String()), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write %s: %v\n", outPath, err)
			os.Exit(1)
		}
	}

	fmt.Printf("Split %d bare fixture files into %s/\n", len(fixturesSeq.Content), outDir)
}
