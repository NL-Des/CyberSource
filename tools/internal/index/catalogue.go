package index

import (
	"fmt"
	"sort"
	"strings"

	"cybersource/tools/internal/schema"
	"cybersource/tools/internal/textes"
)

// CatalogueFile est le catalogue Markdown produit à la racine du dépôt,
// lisible dans n'importe quel lecteur Markdown (VS Code, GitHub).
const CatalogueFile = "catalogue.md"

// catalogueTypes : ordre et titres des sections, dans l'ordre des dossiers.
var catalogueTypes = []struct{ typ, titre string }{
	{"referentiel", "Référentiels"},
	{"guide", "Guides"},
	{"outil", "Outils"},
	{"depot", "Dépôts"},
	{"statut", "Statuts"},
}

// Catalogue produit catalogue.md à partir des entrées (digests compris : le
// plus récent est mis en lien, les autres sont ignorés). Le contenu ne dépend
// que des entrées, pour éviter les différences inutiles dans git.
func Catalogue(entries []Entry) []byte {
	var b strings.Builder
	b.WriteString("# Catalogue CyberSource\n\n")
	b.WriteString("<!-- Fichier généré par `cyber index` : ne pas modifier à la main. -->\n\n")
	b.WriteString("Toutes les entrées de la base, par type puis par domaine. ✅ = source officielle. ")
	b.WriteString("Conventions : [architecture.md](architecture.md) · Sources de veille : [60-veille/sources.md](60-veille/sources.md)")

	var lastDigest *Entry
	byType := map[string][]Entry{}
	for i, e := range entries {
		if IsDigest(e.Chemin) {
			lastDigest = &entries[i] // entrées triées par chemin, donc par semaine
			continue
		}
		byType[e.Type] = append(byType[e.Type], e)
	}
	if lastDigest != nil {
		fmt.Fprintf(&b, " · Dernier digest : %s", link(*lastDigest))
	}
	b.WriteString("\n\n")

	// Sommaire.
	for _, t := range catalogueTypes {
		if n := len(byType[t.typ]); n > 0 {
			fmt.Fprintf(&b, "- [%s](#%s) (%d)\n", t.titre, anchor(t.titre), n)
		}
	}
	b.WriteString("- [Par domaine](#par-domaine)\n")

	for _, t := range catalogueTypes {
		list := byType[t.typ]
		if len(list) == 0 {
			continue
		}
		sortByTitle(list)
		fmt.Fprintf(&b, "\n## %s\n\n", t.titre)
		b.WriteString("| Titre | Organisme | Domaines | Source | Langue |\n")
		b.WriteString("|---|---|---|---|---|\n")
		for _, e := range list {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
				link(e), cell(e.Organisme), cell(strings.Join(e.Domaines, ", ")),
				sourceCell(e.Source), cell(e.Langue))
		}
	}

	b.WriteString("\n## Par domaine\n")
	for _, d := range schema.Domains {
		var list []Entry
		for _, t := range catalogueTypes {
			for _, e := range byType[t.typ] {
				if schema.Contains(e.Domaines, d) {
					list = append(list, e)
				}
			}
		}
		if len(list) == 0 {
			continue
		}
		sortByTitle(list)
		fmt.Fprintf(&b, "\n### %s\n\n", d)
		for _, e := range list {
			fmt.Fprintf(&b, "- %s (%s)\n", link(e), e.Type)
		}
	}
	return []byte(b.String())
}

// sortByTitle trie par titre, sans casse ni accents : « État » se range
// avec les « E », pas après « Z ».
func sortByTitle(list []Entry) {
	sort.SliceStable(list, func(i, j int) bool {
		return textes.Fold(list[i].Titre) < textes.Fold(list[j].Titre)
	})
}

// link renvoie un lien Markdown relatif vers l'entrée.
func link(e Entry) string {
	t := e.Titre
	if t == "" {
		t = e.Chemin
	}
	t = strings.NewReplacer("[", "\\[", "]", "\\]", "|", "\\|").Replace(t)
	return fmt.Sprintf("[%s](%s)", t, e.Chemin)
}

func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "|", "\\|")
}

func sourceCell(s string) string {
	if s == "officielle" {
		return "✅ officielle"
	}
	return cell(s)
}

// anchor reproduit l'ancre générée par GitHub et VS Code pour un titre simple.
func anchor(titre string) string {
	return strings.ReplaceAll(strings.ToLower(titre), " ", "-")
}
