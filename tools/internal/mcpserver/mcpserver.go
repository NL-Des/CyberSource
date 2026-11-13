// Package mcpserver expose la base CyberSource à une IA via le protocole MCP
// (lecture seule, sans accès réseau). Les entrées sont relues à chaque appel :
// le serveur reflète toujours l'état du dépôt.
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"cybersource/tools/internal/index"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/textes"
)

// Version du serveur annoncée aux clients.
const Version = "0.2.0"

// Query regroupe les filtres de recherche ; un filtre vide est ignoré.
type Query struct {
	Texte    string   `json:"texte,omitempty" jsonschema:"mots à chercher (sans casse) dans le titre, l'organisme, le chemin et le texte ; tous doivent être présents"`
	Domaines []string `json:"domaines,omitempty" jsonschema:"au moins un de ces domaines (ex. durcissement, detection, gouvernance, offensif)"`
	Type     string   `json:"type,omitempty" jsonschema:"guide, referentiel, outil, depot, statut ou digest"`
	Source   string   `json:"source,omitempty" jsonschema:"officielle, communautaire ou commerciale"`
	Langue   string   `json:"langue,omitempty" jsonschema:"fr ou en"`
	// DansTextes étend la recherche aux textes intégraux (`_textes/`).
	DansTextes bool `json:"dans_textes,omitempty" jsonschema:"chercher aussi les mots dans les textes intégraux des guides (PDF convertis) ; renvoie les sections concernées avec un extrait, à lire ensuite avec lire_texte"`
}

// Summary est le résumé d'une entrée renvoyé par la recherche.
type Summary struct {
	Chemin    string   `json:"chemin"`
	Titre     string   `json:"titre"`
	Type      string   `json:"type"`
	Organisme string   `json:"organisme,omitempty"`
	Lien      string   `json:"lien,omitempty"`
	Domaines  []string `json:"domaines"`
	Source    string   `json:"source,omitempty"`
	Langue    string   `json:"langue,omitempty"`
	// TexteIntegral est le chemin du texte intégral, s'il existe.
	TexteIntegral string `json:"texte_integral,omitempty"`
}

// TexteResult regroupe les sections d'un texte intégral qui correspondent
// à la recherche.
type TexteResult struct {
	Chemin   string         `json:"chemin"`
	Entree   string         `json:"entree"`
	Sections []textes.Match `json:"sections"`
}

// SearchResult est la sortie de l'outil `rechercher`.
type SearchResult struct {
	Total     int       `json:"total"`
	Resultats []Summary `json:"resultats"`
	// Textes n'est rempli qu'avec dans_textes et un texte à chercher.
	Textes []TexteResult `json:"textes,omitempty"`
}

// Search renvoie les entrées (hors digests, sauf si type=digest) qui
// correspondent à tous les filtres.
func Search(root string, q Query) (SearchResult, error) {
	entries, err := index.Load(root, q.Type == "digest")
	if err != nil {
		return SearchResult{}, err
	}
	words := strings.Fields(textes.Fold(q.Texte))
	res := SearchResult{Resultats: []Summary{}}
	eligible := map[string]bool{} // entrées qui passent les filtres hors texte
	for _, e := range entries {
		if q.Type == "" && e.Type == "digest" ||
			q.Type != "" && e.Type != q.Type ||
			q.Source != "" && e.Source != q.Source ||
			q.Langue != "" && e.Langue != q.Langue {
			continue
		}
		if len(q.Domaines) > 0 && !slices.ContainsFunc(q.Domaines, func(d string) bool { return slices.Contains(e.Domaines, d) }) {
			continue
		}
		eligible[e.Chemin] = true
		hay := textes.Fold(strings.Join([]string{e.Titre, e.Organisme, e.Chemin, e.Texte}, "\n"))
		if !allIn(words, hay) {
			continue
		}
		res.Resultats = append(res.Resultats, Summary{
			Chemin: e.Chemin, Titre: e.Titre, Type: e.Type, Organisme: e.Organisme,
			Lien: e.Lien, Domaines: e.Domaines, Source: e.Source, Langue: e.Langue,
			TexteIntegral: e.TexteIntegral,
		})
	}
	res.Total = len(res.Resultats)

	if q.DansTextes && len(words) > 0 {
		txs, err := textes.Load(root)
		if err != nil {
			return SearchResult{}, err
		}
		for _, t := range txs {
			if !eligible[t.Entree] {
				continue
			}
			if m := t.Find(words); len(m) > 0 {
				res.Textes = append(res.Textes, TexteResult{Chemin: t.Chemin, Entree: t.Entree, Sections: m})
			}
		}
	}
	return res, nil
}

func allIn(words []string, s string) bool {
	for _, w := range words {
		if !strings.Contains(s, w) {
			return false
		}
	}
	return true
}

// PathInput est l'entrée de l'outil `lire_entree`.
type PathInput struct {
	Chemin string `json:"chemin" jsonschema:"chemin relatif de l'entrée, tel que renvoyé par rechercher (ex. 20-guides/cis-benchmarks.md)"`
}

// ErrNotFound : le chemin ne désigne aucune entrée du dépôt.
var ErrNotFound = errors.New("entrée introuvable : utiliser un chemin renvoyé par `rechercher`")

// Read renvoie une entrée complète. Seuls les chemins listés par
// repo.Entries sont acceptés (aucun accès hors des dossiers numérotés).
func Read(root, chemin string) (index.Entry, error) {
	chemin = strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(chemin)), "./")
	entries, err := index.Load(root, true)
	if err != nil {
		return index.Entry{}, err
	}
	for _, e := range entries {
		if e.Chemin == chemin {
			return e, nil
		}
	}
	return index.Entry{}, ErrNotFound
}

// TexteInput est l'entrée de l'outil `lire_texte`.
type TexteInput struct {
	Chemin  string `json:"chemin" jsonschema:"chemin du texte intégral (_textes/x.md) ou de son entrée (ex. 20-guides/recommandations-tls-anssi.md)"`
	Section string `json:"section,omitempty" jsonschema:"numéro ou titre d'une section du sommaire ; vide pour obtenir le sommaire"`
}

// TexteOutput est la sortie de l'outil `lire_texte` : le sommaire si aucune
// section n'est demandée, sinon la section et son contenu.
type TexteOutput struct {
	Chemin          string           `json:"chemin"`
	Entree          string           `json:"entree"`
	PDF             string           `json:"pdf,omitempty"`
	VersionDocument string           `json:"version_document,omitempty"`
	ConvertiLe      string           `json:"converti_le,omitempty"`
	Sommaire        []textes.Section `json:"sommaire,omitempty"`
	Section         *textes.Section  `json:"section,omitempty"`
	Contenu         string           `json:"contenu,omitempty"`
}

// ReadTexte renvoie le sommaire d'un texte intégral, ou une section.
func ReadTexte(root string, in TexteInput) (TexteOutput, error) {
	chemin := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(in.Chemin)), "./")
	if !strings.HasPrefix(chemin, textes.Dir+"/") {
		p := textes.ForEntry(root, chemin)
		if p == "" {
			return TexteOutput{}, fmt.Errorf("aucun texte intégral pour %q : seules les entrées avec `texte_integral` en ont un", in.Chemin)
		}
		chemin = p
	}
	t, err := textes.Read(root, chemin)
	if err != nil {
		return TexteOutput{}, err
	}
	out := TexteOutput{Chemin: t.Chemin, Entree: t.Entree, PDF: t.PDF, VersionDocument: t.VersionDocument, ConvertiLe: t.ConvertiLe}
	if strings.TrimSpace(in.Section) == "" {
		out.Sommaire = t.Sections
		return out, nil
	}
	sec, contenu, err := t.Section(in.Section)
	if err != nil {
		return TexteOutput{}, err
	}
	out.Section, out.Contenu = &sec, contenu
	return out, nil
}

// LatestDigest renvoie le digest de veille le plus récent.
func LatestDigest(root string) (index.Entry, error) {
	entries, err := index.Load(root, true)
	if err != nil {
		return index.Entry{}, err
	}
	var last *index.Entry
	for i, e := range entries {
		if index.IsDigest(e.Chemin) {
			last = &entries[i] // entrées triées par chemin, donc par semaine
		}
	}
	if last == nil {
		return index.Entry{}, errors.New("aucun digest dans " + repo.DigestsDir)
	}
	return *last, nil
}

// New construit le serveur MCP pour le dépôt situé à root.
func New(root string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "cybersource", Title: "CyberSource", Version: Version}, &mcp.ServerOptions{
		Instructions: "Base de connaissances privée sur la cybersécurité (référentiels, guides, outils, dépôts, pages de statut, digests de veille). " +
			"Chercher avec `rechercher`, puis lire une entrée avec `lire_entree`. Privilégier les entrées `source: officielle`. " +
			"Certaines entrées ont un `texte_integral` (PDF officiel converti en Markdown) : `rechercher` avec `dans_textes` renvoie les sections qui contiennent les mots, " +
			"et `lire_texte` donne le sommaire puis une section à la fois. Ne pas lire un texte entier quand une section suffit.",
	})
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "rechercher",
		Description: "Cherche des entrées de la base par texte (sans casse ni accents), domaines, type, source ou langue. Sans filtre, liste toutes les entrées (hors digests). Avec `dans_textes`, cherche aussi dans les textes intégraux.",
		Annotations: ro,
	}, func(_ context.Context, _ *mcp.CallToolRequest, q Query) (*mcp.CallToolResult, SearchResult, error) {
		r, err := Search(root, q)
		return nil, r, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lire_entree",
		Description: "Renvoie une entrée complète (frontmatter et texte) à partir de son chemin.",
		Annotations: ro,
	}, func(_ context.Context, _ *mcp.CallToolRequest, in PathInput) (*mcp.CallToolResult, index.Entry, error) {
		e, err := Read(root, in.Chemin)
		return nil, e, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lire_texte",
		Description: "Lit le texte intégral d'une entrée (PDF officiel converti en Markdown). Sans `section`, renvoie le sommaire (numéro, niveau, titre, taille) ; avec `section` (numéro ou titre), renvoie cette section et ses sous-sections. Si plusieurs sections correspondent au titre, renvoie leur liste (numéro, titre, section parente) : redemander alors la bonne par son numéro.",
		Annotations: ro,
	}, func(_ context.Context, _ *mcp.CallToolRequest, in TexteInput) (*mcp.CallToolResult, TexteOutput, error) {
		out, err := ReadTexte(root, in)
		return nil, out, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "dernier_digest",
		Description: "Renvoie le digest de veille hebdomadaire le plus récent (alertes, vulnérabilités, actualités).",
		Annotations: ro,
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, index.Entry, error) {
		e, err := LatestDigest(root)
		return nil, e, err
	})
	return s
}

// Run sert le dépôt sur l'entrée et la sortie standard jusqu'à la
// déconnexion du client.
func Run(ctx context.Context, root string) error {
	return New(root).Run(ctx, &mcp.StdioTransport{})
}
