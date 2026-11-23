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
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"cybersource/tools/internal/index"
	"cybersource/tools/internal/textes"
)

// Version du serveur annoncée aux clients.
const Version = "0.5.0"

// Pagination de `rechercher`.
const (
	LimiteDefaut = 20 // entrées par page
	LimiteMax    = 50
	TextesPage   = 10 // textes intégraux par page au plus
)

// Query regroupe les filtres de recherche ; un filtre vide est ignoré.
type Query struct {
	Texte    string   `json:"texte,omitempty" jsonschema:"mots à chercher (sans casse ni accents) dans le titre, l'organisme, le chemin et le texte ; tous doivent être présents ; une expression entre guillemets est cherchée telle quelle, en mots entiers, pluriel en « s » toléré (ex. \"mot de passe\" trouve aussi « mots de passe » ; \"tls\" ne trouve pas starttls) ; résultats classés par pertinence"`
	Domaines []string `json:"domaines,omitempty" jsonschema:"au moins un de ces domaines (ex. durcissement, detection, gouvernance, offensif)"`
	Type     string   `json:"type,omitempty" jsonschema:"guide, referentiel, outil, depot ou statut"`
	Source   string   `json:"source,omitempty" jsonschema:"officielle, communautaire ou commerciale"`
	Langue   string   `json:"langue,omitempty" jsonschema:"fr ou en"`
	// DansTextes étend la recherche aux textes intégraux (`_textes/`).
	DansTextes bool `json:"dans_textes,omitempty" jsonschema:"chercher aussi les mots dans les textes intégraux (PDF officiels et RFC convertis) ; renvoie les sections les plus pertinentes avec un extrait, à lire ensuite avec lire_texte"`
	Limite     int  `json:"limite,omitempty" jsonschema:"nombre de résultats par page (défaut 20, maximum 50 ; 10 au plus avec dans_textes, pour les entrées comme pour les textes)"`
	Decalage   int  `json:"decalage,omitempty" jsonschema:"nombre de résultats à sauter, pour lire la page suivante (valeur donnée par le champ suite)"`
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
	Chemin string `json:"chemin"`
	Entree string `json:"entree"`
	// SectionsTrouvees compte toutes les sections correspondantes ; seules
	// les plus pertinentes sont dans Sections.
	SectionsTrouvees int            `json:"sections_trouvees"`
	Sections         []textes.Match `json:"sections"`
}

// SearchResult est la sortie de l'outil `rechercher`.
type SearchResult struct {
	Total     int       `json:"total"`
	Resultats []Summary `json:"resultats"`
	// TotalTextes et Textes ne sont remplis qu'avec dans_textes et un texte à chercher.
	TotalTextes int           `json:"total_textes,omitempty"`
	Textes      []TexteResult `json:"textes,omitempty"`
	// Tronque signale d'autres résultats ; Suite dit comment les obtenir.
	Tronque bool   `json:"tronque,omitempty"`
	Suite   string `json:"suite,omitempty"`
}

// bonus favorise les sources officielles à pertinence égale.
func bonus(source string) float64 {
	if source == "officielle" {
		return 1.2
	}
	return 1
}

// Search renvoie une page des entrées qui correspondent à tous les filtres,
// classées par pertinence (par chemin sans texte à chercher).
func Search(root string, q Query) (SearchResult, error) {
	entries, err := index.Load(root)
	if err != nil {
		return SearchResult{}, err
	}
	words := textes.Termes(q.Texte)
	limite := q.Limite
	if limite <= 0 {
		limite = LimiteDefaut
	}
	limite = min(limite, LimiteMax)
	if q.DansTextes && len(words) > 0 {
		// Une seule taille de page pour les deux listes : le même décalage
		// fait avancer les entrées et les textes.
		limite = min(limite, TextesPage)
	}
	decalage := max(q.Decalage, 0)

	var eligibles []index.Entry
	parChemin := map[string]index.Entry{} // entrées qui passent les filtres hors texte
	for _, e := range entries {
		if q.Type != "" && e.Type != q.Type ||
			q.Source != "" && e.Source != q.Source ||
			q.Langue != "" && e.Langue != q.Langue {
			continue
		}
		if len(q.Domaines) > 0 && !slices.ContainsFunc(q.Domaines, func(d string) bool { return slices.Contains(e.Domaines, d) }) {
			continue
		}
		eligibles = append(eligibles, e)
		parChemin[e.Chemin] = e
	}

	docs := make([]textes.Doc, len(eligibles))
	for i, e := range eligibles {
		docs[i] = textes.Doc{Titre: textes.Fold(e.Titre), Meta: textes.Fold(e.Organisme + "\n" + e.Chemin), Corps: textes.Fold(e.Texte)}
	}
	c := textes.NewCorpus(words, docs)
	type note struct {
		e     index.Entry
		score float64
	}
	var trouvees []note
	for i, e := range eligibles {
		if c.Correspond(docs[i]) {
			trouvees = append(trouvees, note{e, c.Score(docs[i]) * bonus(e.Source)})
		}
	}
	sort.SliceStable(trouvees, func(i, j int) bool { return trouvees[i].score > trouvees[j].score })

	res := SearchResult{Total: len(trouvees), Resultats: []Summary{}}
	for _, n := range page(trouvees, decalage, limite) {
		e := n.e
		res.Resultats = append(res.Resultats, Summary{
			Chemin: e.Chemin, Titre: e.Titre, Type: e.Type, Organisme: e.Organisme,
			Lien: e.Lien, Domaines: e.Domaines, Source: e.Source, Langue: e.Langue,
			TexteIntegral: e.TexteIntegral,
		})
	}
	suite := decalage+limite < res.Total

	if q.DansTextes && len(words) > 0 {
		txs, err := textes.Load(root)
		if err != nil {
			return SearchResult{}, err
		}
		txs = slices.DeleteFunc(txs, func(t textes.Texte) bool { _, ok := parChemin[t.Entree]; return !ok })
		found := textes.Chercher(txs, words, func(t textes.Texte) float64 { return bonus(parChemin[t.Entree].Source) })
		res.TotalTextes = len(found)
		for _, r := range page(found, decalage, limite) {
			res.Textes = append(res.Textes, TexteResult{Chemin: r.Chemin, Entree: r.Entree, SectionsTrouvees: r.Total, Sections: r.Sections})
		}
		suite = suite || decalage+limite < res.TotalTextes
	}
	if suite {
		res.Tronque = true
		res.Suite = fmt.Sprintf("d'autres résultats suivent : relancer avec decalage: %d, ou affiner (mots plus précis, type, domaines, source)", decalage+limite)
	}
	return res, nil
}

// page renvoie la tranche [decalage, decalage+n) de list.
func page[T any](list []T, decalage, n int) []T {
	if decalage >= len(list) {
		return nil
	}
	return list[decalage:min(len(list), decalage+n)]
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
	entries, err := index.Load(root)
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
	Chemin   string `json:"chemin" jsonschema:"chemin du texte intégral (_textes/x.md) ou de son entrée (ex. 20-guides/recommandations-tls-anssi.md)"`
	Section  string `json:"section,omitempty" jsonschema:"numéro ou titre d'une section du sommaire ; vide pour obtenir le sommaire"`
	Sommaire bool   `json:"sommaire,omitempty" jsonschema:"avec section : renvoyer le sommaire des sous-sections de cette section au lieu de son contenu"`
	Decalage int    `json:"decalage,omitempty" jsonschema:"suite d'un sommaire ou d'un contenu tronqué (valeur donnée par le champ suite)"`
}

// TexteOutput est la sortie de l'outil `lire_texte` : le sommaire si aucune
// section n'est demandée, sinon la section et son contenu.
type TexteOutput struct {
	Chemin          string           `json:"chemin"`
	Entree          string           `json:"entree"`
	PDF             string           `json:"pdf,omitempty"`
	TexteSource     string           `json:"texte_source,omitempty"`
	VersionDocument string           `json:"version_document,omitempty"`
	ConvertiLe      string           `json:"converti_le,omitempty"`
	Sommaire        []textes.Section `json:"sommaire,omitempty"`
	// TotalSections compte les sections couvertes par le sommaire, avant
	// condensation et pagination.
	TotalSections    int             `json:"total_sections,omitempty"`
	SommaireCondense bool            `json:"sommaire_condense,omitempty"`
	Section          *textes.Section `json:"section,omitempty"`
	Contenu          string          `json:"contenu,omitempty"`
	// Tronque signale une suite ; Suite dit comment l'obtenir.
	Tronque bool   `json:"tronque,omitempty"`
	Suite   string `json:"suite,omitempty"`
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
	out := TexteOutput{Chemin: t.Chemin, Entree: t.Entree, PDF: t.PDF, TexteSource: t.TexteSource, VersionDocument: t.VersionDocument, ConvertiLe: t.ConvertiLe}
	decalage := max(in.Decalage, 0)
	sommaire := func(parent int) {
		som := t.Sommaire(parent, decalage)
		out.Sommaire, out.TotalSections, out.SommaireCondense = som.Sections, som.Total, som.Condense
		if out.Sommaire == nil {
			out.Sommaire = []textes.Section{}
		}
		var conseils []string
		if som.Tronque {
			out.Tronque = true
			conseils = append(conseils, fmt.Sprintf("sommaire tronqué : relancer avec decalage: %d", som.Suivant))
		}
		if som.Condense {
			conseils = append(conseils, "sommaire condensé : pour une section avec sous_sections, demander son sommaire avec section: <numéro> et sommaire: true")
		}
		if len(conseils) > 0 {
			out.Suite = strings.Join(conseils, " ; ")
		}
	}
	if strings.TrimSpace(in.Section) == "" {
		sommaire(-1)
		return out, nil
	}
	sec, contenu, err := t.Section(in.Section)
	if err != nil {
		return TexteOutput{}, err
	}
	out.Section = &sec
	if in.Sommaire {
		sommaire(sec.Numero - 1)
		return out, nil
	}
	page, suivant := textes.Page(contenu, decalage)
	out.Contenu = page
	if suivant > 0 {
		out.Tronque = true
		out.Suite = fmt.Sprintf("contenu tronqué : relancer avec decalage: %d, ou lire les sous-sections une à une (sommaire: true)", suivant)
	}
	return out, nil
}

// New construit le serveur MCP pour le dépôt situé à root.
func New(root string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "cybersource", Title: "CyberSource", Version: Version}, &mcp.ServerOptions{
		Instructions: "Base de connaissances privée sur la cybersécurité (référentiels, guides, outils, dépôts, pages de statut). " +
			"Chercher avec `rechercher`, puis lire une entrée avec `lire_entree`. Privilégier les entrées `source: officielle`. " +
			"Certaines entrées ont un `texte_integral` (PDF officiel ou RFC converti en Markdown) : `rechercher` avec `dans_textes` renvoie les sections qui contiennent les mots, " +
			"et `lire_texte` donne le sommaire puis une section à la fois. Ne pas lire un texte entier quand une section suffit. " +
			"Mettre une expression entre guillemets pour la chercher telle quelle, en mots entiers, pluriel en « s » toléré (\"mot de passe\" trouve aussi « mots de passe »). " +
			"Les résultats sont classés par pertinence et paginés : si `tronque` est vrai, `suite` indique le `decalage` de la page suivante ; mieux vaut souvent affiner la recherche. " +
			"Les RFC (organisme IETF, entrées `10-referentiels/rfc-N.md`) sont celles en vigueur à leur conversion ; leur texte se termine par l'annexe " +
			"« Annexe CyberSource — Exigences BCP 14 », qui reprend mot pour mot chaque phrase MUST, SHALL, SHOULD, REQUIRED ou RECOMMENDED (identifiants E1, E2…, avec sa section §N.N). " +
			"Citer une exigence par sa RFC et sa section (ex. RFC 9325 §3.1.1). Avant de recommander un protocole ou un algorithme, chercher aussi les RFC qui le déprécient " +
			"(ex. `rechercher` « deprecating » avec `dans_textes` : RFC 8996 pour TLS 1.0/1.1, RFC 9155 pour MD5/SHA-1 dans TLS 1.2).",
	})
	ferme := false // aucun accès réseau : seulement les fichiers du dépôt
	ro := func(titre string) *mcp.ToolAnnotations {
		return &mcp.ToolAnnotations{Title: titre, ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &ferme}
	}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "rechercher",
		Title:       "Rechercher dans CyberSource",
		Description: "Cherche des entrées de la base par texte (sans casse ni accents ; \"expression exacte\" entre guillemets, en mots entiers), domaines, type, source ou langue. Résultats classés par pertinence (sources officielles favorisées) et paginés : `limite` (défaut 20), `decalage`, `tronque` et `suite`. Sans filtre, liste toutes les entrées. Avec `dans_textes`, cherche aussi dans les textes intégraux et renvoie leurs sections les plus pertinentes.",
		Annotations: ro("Rechercher dans CyberSource"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, q Query) (*mcp.CallToolResult, SearchResult, error) {
		r, err := Search(root, q)
		return nil, r, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lire_entree",
		Title:       "Lire une entrée",
		Description: "Renvoie une entrée complète (frontmatter et texte) à partir de son chemin.",
		Annotations: ro("Lire une entrée"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in PathInput) (*mcp.CallToolResult, index.Entry, error) {
		e, err := Read(root, in.Chemin)
		return nil, e, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lire_texte",
		Title:       "Lire un texte intégral",
		Description: "Lit le texte intégral d'une entrée (PDF officiel ou RFC converti en Markdown). Sans `section`, renvoie le sommaire (numéro, niveau, titre, taille) ; avec `section` (numéro ou titre), renvoie cette section et ses sous-sections. Si plusieurs sections correspondent au titre, renvoie leur liste (numéro, titre, section parente) : redemander alors la bonne par son numéro. Un gros sommaire (plus de 150 sections) est condensé aux niveaux de titre les plus hauts, avec `sous_sections` : `section` + `sommaire: true` donne le sommaire d'une section. Un sommaire ou un contenu trop long est paginé : suivre `suite` (`decalage`).",
		Annotations: ro("Lire un texte intégral"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in TexteInput) (*mcp.CallToolResult, TexteOutput, error) {
		out, err := ReadTexte(root, in)
		return nil, out, err
	})

	return s
}

// Run sert le dépôt sur l'entrée et la sortie standard jusqu'à la
// déconnexion du client.
func Run(ctx context.Context, root string) error {
	return New(root).Run(ctx, &mcp.StdioTransport{})
}
