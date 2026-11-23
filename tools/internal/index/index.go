// Package index lit les entrées du dépôt (pour le serveur MCP) et produit
// catalogue.md (lecture humaine).
package index

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/textes"
)

// Entry est une entrée du dépôt.
type Entry struct {
	Chemin    string   `json:"chemin"`
	Titre     string   `json:"titre"`
	Type      string   `json:"type"`
	Organisme string   `json:"organisme,omitempty"`
	Lien      string   `json:"lien,omitempty"`
	Depot     string   `json:"depot,omitempty"`
	Domaines  []string `json:"domaines"`
	Langue    string   `json:"langue,omitempty"`
	Source    string   `json:"source,omitempty"`
	VerifieLe string   `json:"verifie_le,omitempty"`
	Texte     string   `json:"texte"`
	// TexteIntegral est le chemin du texte intégral (`_textes/`), s'il existe.
	TexteIntegral string `json:"texte_integral,omitempty"`
}

// Load lit toutes les entrées valides du dépôt, triées par chemin. Les
// fichiers sans frontmatter lisible sont ignorés (cyber lint les signale).
func Load(root string) ([]Entry, error) {
	paths, err := repo.Entries(root)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		e, ok := Parse(p, string(data))
		if ok {
			e.TexteIntegral = textes.ForEntry(root, p)
			out = append(out, e)
		}
	}
	return out, nil
}

// Parse construit une Entry à partir du chemin relatif et du contenu.
func Parse(p, content string) (Entry, bool) {
	block, body, err := frontmatter.Split(content)
	if err != nil {
		return Entry{}, false
	}
	fm, err := frontmatter.Parse(block)
	if err != nil {
		return Entry{}, false
	}
	s := func(k string) string { v, _ := fm.Scalar(k); return strings.TrimSpace(v) }
	e := Entry{
		Chemin:    p,
		Titre:     s("titre"),
		Type:      s("type"),
		Organisme: s("organisme"),
		Lien:      s("lien"),
		Depot:     s("depot"),
		Langue:    s("langue"),
		Source:    s("source"),
		VerifieLe: s("verifie_le"),
		Texte:     strings.TrimSpace(body),
		Domaines:  []string{},
	}
	if n := fm.Get("domaines"); n != nil && n.Kind == yaml.SequenceNode {
		for _, d := range n.Content {
			e.Domaines = append(e.Domaines, d.Value)
		}
	}
	return e, true
}
