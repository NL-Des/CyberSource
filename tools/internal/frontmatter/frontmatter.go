// Package frontmatter extrait et analyse le bloc YAML en tête des entrées.
package frontmatter

import (
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Field est un champ du frontmatter, dans l'ordre du fichier.
type Field struct {
	Key   string
	Value *yaml.Node
}

// Frontmatter est le résultat de l'analyse d'un bloc YAML.
type Frontmatter struct {
	Fields []Field
}

// Get renvoie le nœud associé à key, ou nil s'il est absent.
func (f *Frontmatter) Get(key string) *yaml.Node {
	for _, fl := range f.Fields {
		if fl.Key == key {
			return fl.Value
		}
	}
	return nil
}

// Scalar renvoie la valeur brute d'un champ scalaire (sans conversion de
// type par yaml.v3, utile pour les dates). Le second résultat vaut false si
// le champ est absent ou n'est pas un scalaire.
func (f *Frontmatter) Scalar(key string) (string, bool) {
	n := f.Get(key)
	if n == nil || n.Kind != yaml.ScalarNode {
		return "", false
	}
	return n.Value, true
}

// IsEmpty indique si un champ est absent, nul ou vide.
func (f *Frontmatter) IsEmpty(key string) bool {
	n := f.Get(key)
	if n == nil {
		return true
	}
	switch n.Kind {
	case yaml.ScalarNode:
		return n.Tag == "!!null" || strings.TrimSpace(n.Value) == ""
	case yaml.SequenceNode, yaml.MappingNode:
		return len(n.Content) == 0
	}
	return false
}

// Erreurs de structure renvoyées par Split.
var (
	ErrMissing  = errors.New("le fichier ne commence pas par `---`")
	ErrUnclosed = errors.New("le bloc de frontmatter n'est pas fermé par `---`")
)

// Split sépare le bloc YAML (sans les délimiteurs) du corps du document.
func Split(content string) (yamlBlock, body string, err error) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return "", "", ErrMissing
	}
	rest := content[len("---\n"):]
	pos := 0
	for {
		end := strings.IndexByte(rest[pos:], '\n')
		var line string
		if end < 0 {
			line = rest[pos:]
		} else {
			line = rest[pos : pos+end]
		}
		if strings.TrimRight(line, " \t") == "---" {
			body := ""
			if end >= 0 {
				body = rest[pos+end+1:]
			}
			return rest[:pos], body, nil
		}
		if end < 0 {
			return "", "", ErrUnclosed
		}
		pos += end + 1
	}
}

// Parse analyse un bloc YAML qui doit être un dictionnaire.
func Parse(yamlBlock string) (*Frontmatter, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(yamlBlock), &doc); err != nil {
		return nil, fmt.Errorf("YAML invalide : %v", err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return &Frontmatter{}, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, errors.New("YAML invalide : le frontmatter doit être un dictionnaire")
	}
	fm := &Frontmatter{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		fm.Fields = append(fm.Fields, Field{Key: root.Content[i].Value, Value: root.Content[i+1]})
	}
	return fm, nil
}

// Read combine Split et Parse.
func Read(content string) (*Frontmatter, error) {
	block, _, err := Split(content)
	if err != nil {
		return nil, err
	}
	return Parse(block)
}
