// Package index rassemble les entrées du dépôt dans un fichier JSON unique,
// destiné à une IA ou à un script.
package index

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/textes"
)

// File est le nom du fichier produit, à la racine du dépôt.
const File = "index.json"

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
	Periode   string   `json:"periode,omitempty"`
	Texte     string   `json:"texte"`
	// TexteIntegral est le chemin du texte intégral (`_textes/`), s'il existe.
	TexteIntegral string `json:"texte_integral,omitempty"`
}

// Index est le contenu de index.json.
type Index struct {
	GenereLe string  `json:"genere_le"`
	Entrees  []Entry `json:"entrees"`
}

// IsDigest indique si le chemin relatif est un digest de veille.
func IsDigest(p string) bool {
	return strings.HasPrefix(p, repo.DigestsDir+"/")
}

// Load lit toutes les entrées valides du dépôt, triées par chemin. Les
// fichiers sans frontmatter lisible sont ignorés (cyber lint les signale).
func Load(root string, withDigests bool) ([]Entry, error) {
	paths, err := repo.Entries(root)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, p := range paths {
		if !withDigests && IsDigest(p) {
			continue
		}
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
		Periode:   s("periode"),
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

// Build produit le JSON de l'index.
func Build(root string, withDigests bool, now time.Time) ([]byte, int, error) {
	entries, err := Load(root, withDigests)
	if err != nil {
		return nil, 0, err
	}
	data, err := json.MarshalIndent(Index{GenereLe: now.Format(time.RFC3339), Entrees: entries}, "", "  ")
	if err != nil {
		return nil, 0, err
	}
	return append(data, '\n'), len(entries), nil
}
