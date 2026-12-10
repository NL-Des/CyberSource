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
const Version = "0.6.0"

// Pagination de `rechercher`.
const (
	LimiteDefaut = 20 // entrées par page
	LimiteMax    = 50
	TextesPage   = 10 // textes intégraux par page au plus
)

// Query regroupe les filtres de recherche ; un filtre vide est ignoré.
type Query struct {
	Texte    string   `json:"texte,omitempty" jsonschema:"mots à chercher (sans casse ni accents) dans le titre, l'organisme, le chemin et le texte ; tous doivent être présents, sauf les mots vides (de, la, les…) hors guillemets, ignorés et signalés dans ignores ; une expression entre guillemets est cherchée telle quelle, en mots entiers, pluriel en « s » toléré (ex. \"mot de passe\" trouve aussi « mots de passe » ; \"tls\" ne trouve pas starttls) ; résultats classés par pertinence"`
	Domaines []string `json:"domaines,omitempty" jsonschema:"au moins un de ces domaines (ex. durcissement, detection, gouvernance, offensif)"`
	Type     string   `json:"type,omitempty" jsonschema:"guide, referentiel, outil, depot ou statut"`
	Source   string   `json:"source,omitempty" jsonschema:"officielle, communautaire ou commerciale"`
	Langue   string   `json:"langue,omitempty" jsonschema:"fr ou en"`
	// DansTextes étend la recherche aux textes intégraux (`_textes/`).
	DansTextes bool `json:"dans_textes,omitempty" jsonschema:"chercher aussi les mots dans les textes intégraux (PDF officiels et RFC convertis) ; renvoie les sections les plus pertinentes avec un extrait, à lire ensuite avec lire_texte"`
	Limite     int  `json:"limite,omitempty" jsonschema:"nombre de résultats par page (défaut 20, maximum 50 ; 10 au plus avec dans_textes, pour les entrées comme pour les textes)"`
	Decalage   int  `json:"decalage,omitempty" jsonschema:"nombre de résultats à sauter, pour lire la page suivante (valeur donnée par le champ suite)"`
	// SansSynonymes désactive l'extension de la requête par synonymes.
	SansSynonymes bool `json:"sans_synonymes,omitempty" jsonschema:"ne pas chercher les synonymes français-anglais (par défaut, « mot de passe » cherche aussi « password », « pare-feu » aussi « firewall »… ; les formes ajoutées sont listées dans synonymes)"`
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
	// Relations d'une RFC avec les autres (met à jour, remplace, et l'inverse
	// calculé sur la base).
	Relations *textes.RelationsRFC `json:"relations,omitempty"`
}

// relationsDe renvoie les relations de l'entrée, ou nil.
func relationsDe(rels map[string]textes.RelationsRFC, chemin string) *textes.RelationsRFC {
	if r, ok := rels[chemin]; ok && !r.Vide() {
		return &r
	}
	return nil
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
	// Ignores liste les mots vides retirés de la requête (hors guillemets).
	Ignores []string `json:"ignores,omitempty"`
	// Synonymes liste les formes ajoutées à la requête.
	Synonymes []string `json:"synonymes,omitempty"`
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
	req := textes.Analyser(q.Texte, !q.SansSynonymes)
	words := req.Termes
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

	res := SearchResult{Total: len(trouvees), Resultats: []Summary{}, Ignores: req.Ignores, Synonymes: req.Synonymes}
	rels, err := textes.Relations(root)
	if err != nil {
		return SearchResult{}, err
	}
	for _, n := range page(trouvees, decalage, limite) {
		e := n.e
		res.Resultats = append(res.Resultats, Summary{
			Chemin: e.Chemin, Titre: e.Titre, Type: e.Type, Organisme: e.Organisme,
			Lien: e.Lien, Domaines: e.Domaines, Source: e.Source, Langue: e.Langue,
			TexteIntegral: e.TexteIntegral, Relations: relationsDe(rels, e.Chemin),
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

// EntreeLue est la sortie de l'outil `lire_entree` : l'entrée complète et,
// pour une RFC, ses relations avec les autres RFC.
type EntreeLue struct {
	index.Entry
	Relations *textes.RelationsRFC `json:"relations,omitempty"`
}

// Read renvoie une entrée complète. Seuls les chemins listés par
// repo.Entries sont acceptés (aucun accès hors des dossiers numérotés).
func Read(root, chemin string) (EntreeLue, error) {
	chemin = strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(chemin)), "./")
	entries, err := index.Load(root)
	if err != nil {
		return EntreeLue{}, err
	}
	for _, e := range entries {
		if e.Chemin == chemin {
			out := EntreeLue{Entry: e}
			if textes.NumeroRFC(chemin) > 0 {
				rels, err := textes.Relations(root)
				if err != nil {
					return EntreeLue{}, err
				}
				out.Relations = relationsDe(rels, chemin)
			}
			return out, nil
		}
	}
	return EntreeLue{}, ErrNotFound
}

// TexteInput est l'entrée de l'outil `lire_texte`.
type TexteInput struct {
	Chemin   string `json:"chemin" jsonschema:"chemin du texte intégral (_textes/x.md) ou de son entrée (ex. 20-guides/recommandations-tls-anssi.md)"`
	Numero   int    `json:"numero,omitempty" jsonschema:"position de la section dans le sommaire (champ numero du sommaire ou de rechercher) ; exclusif avec section"`
	Section  string `json:"section,omitempty" jsonschema:"titre, identifiant (ex. R12) ou numéro de chapitre de la section (ex. 4 pour « 4. Definitions », 3.1.1) ; exclusif avec numero ; ni l'un ni l'autre pour obtenir le sommaire"`
	Sommaire bool   `json:"sommaire,omitempty" jsonschema:"avec numero ou section : renvoyer le sommaire des sous-sections de cette section au lieu de son contenu"`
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
	chemin, err := cheminTexte(root, in.Chemin)
	if err != nil {
		return TexteOutput{}, err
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
			conseils = append(conseils, "sommaire condensé : pour une section avec sous_sections, demander son sommaire avec numero: <n°> et sommaire: true")
		}
		if len(conseils) > 0 {
			out.Suite = strings.Join(conseils, " ; ")
		}
	}
	parTitre := strings.TrimSpace(in.Section) != ""
	switch {
	case parTitre && in.Numero != 0:
		return TexteOutput{}, errors.New("numero et section sont exclusifs : numero désigne une position dans le sommaire, section un titre ou un numéro de chapitre")
	case !parTitre && in.Numero == 0:
		sommaire(-1)
		return out, nil
	}
	var (
		sec     textes.Section
		contenu string
	)
	if parTitre {
		sec, contenu, err = t.Section(in.Section)
	} else {
		sec, contenu, err = t.SectionNumero(in.Numero)
	}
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
		out.Suite = fmt.Sprintf("contenu tronqué : relancer avec decalage: %d, ou lire les sous-sections une à une (numero: %d, sommaire: true)", suivant, sec.Numero)
	}
	return out, nil
}

// ExigencesPage est le nombre d'exigences renvoyées par page.
const ExigencesPage = 100

// ExigencesInput est l'entrée de l'outil `exigences`.
type ExigencesInput struct {
	Chemin   string `json:"chemin" jsonschema:"chemin du texte intégral d'une RFC (_textes/rfc-N.md) ou de son entrée (10-referentiels/rfc-N.md)"`
	Niveau   string `json:"niveau,omitempty" jsonschema:"MUST, MUST NOT, SHOULD, SHOULD NOT, SHALL, SHALL NOT, REQUIRED, RECOMMENDED ou NOT RECOMMENDED ; exact (MUST ne renvoie pas MUST NOT)"`
	Section  string `json:"section,omitempty" jsonschema:"numéro de section, sous-sections comprises (ex. 3.1 couvre 3.1.1, pas 3.10)"`
	Texte    string `json:"texte,omitempty" jsonschema:"mots que la phrase doit contenir, comme dans rechercher (guillemets, synonymes)"`
	Decalage int    `json:"decalage,omitempty" jsonschema:"suite d'une liste tronquée (valeur donnée par le champ suite)"`
}

// ExigencesOutput est la sortie de l'outil `exigences`.
type ExigencesOutput struct {
	Chemin    string            `json:"chemin"`
	Entree    string            `json:"entree"`
	Total     int               `json:"total"` // exigences qui passent le filtre
	Exigences []textes.Exigence `json:"exigences"`
	Synonymes []string          `json:"synonymes,omitempty"`
	Tronque   bool              `json:"tronque,omitempty"`
	Suite     string            `json:"suite,omitempty"`
}

// cheminTexte résout le chemin d'un texte intégral ou de son entrée.
func cheminTexte(root, chemin string) (string, error) {
	c := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(chemin)), "./")
	if strings.HasPrefix(c, textes.Dir+"/") {
		return c, nil
	}
	if p := textes.ForEntry(root, c); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("aucun texte intégral pour %q : seules les entrées avec `texte_integral` en ont un", chemin)
}

// Exigences liste les exigences BCP 14 d'une RFC, filtrées.
func Exigences(root string, in ExigencesInput) (ExigencesOutput, error) {
	chemin, err := cheminTexte(root, in.Chemin)
	if err != nil {
		return ExigencesOutput{}, err
	}
	t, err := textes.Read(root, chemin)
	if err != nil {
		return ExigencesOutput{}, err
	}
	toutes := t.Exigences()
	if toutes == nil {
		return ExigencesOutput{}, fmt.Errorf("%s n'a pas d'annexe « %s » : seules les RFC qui citent BCP 14 en ont une", chemin, textes.TitreAnnexeExigences)
	}
	req := textes.Analyser(in.Texte, true)
	f := textes.FiltreExigences{Niveau: in.Niveau, Section: in.Section, Termes: req.Termes}
	var gardees []textes.Exigence
	for _, e := range toutes {
		if f.Garde(e) {
			gardees = append(gardees, e)
		}
	}
	decalage := max(in.Decalage, 0)
	out := ExigencesOutput{Chemin: t.Chemin, Entree: t.Entree, Total: len(gardees), Exigences: page(gardees, decalage, ExigencesPage), Synonymes: req.Synonymes}
	if out.Exigences == nil {
		out.Exigences = []textes.Exigence{}
	}
	if decalage+ExigencesPage < len(gardees) {
		out.Tronque = true
		out.Suite = fmt.Sprintf("liste tronquée : relancer avec decalage: %d, ou filtrer (niveau, section, texte)", decalage+ExigencesPage)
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
			"L'outil `exigences` filtre ces phrases par niveau, section ou mots. Citer une exigence par sa RFC et sa section (ex. RFC 9325 §3.1.1). Avant de citer une RFC, regarder ses `relations` (dans `rechercher` et `lire_entree`) : " +
			"`mise_a_jour_par` et `remplacee_par` listent les RFC de la base qui la modifient. Avant de recommander un protocole ou un algorithme, chercher aussi les RFC qui le déprécient " +
			"(ex. `rechercher` « deprecating » avec `dans_textes` : RFC 8996 pour TLS 1.0/1.1, RFC 9155 pour MD5/SHA-1 dans TLS 1.2).",
	})
	ferme := false // aucun accès réseau : seulement les fichiers du dépôt
	ro := func(titre string) *mcp.ToolAnnotations {
		return &mcp.ToolAnnotations{Title: titre, ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &ferme}
	}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "rechercher",
		Title:       "Rechercher dans CyberSource",
		Description: "Cherche des entrées de la base par texte (sans casse ni accents ; \"expression exacte\" entre guillemets, en mots entiers), domaines, type, source ou langue. Résultats classés par pertinence (sources officielles favorisées) et paginés : `limite` (défaut 20), `decalage`, `tronque` et `suite`. Sans filtre, liste toutes les entrées. Avec `dans_textes`, cherche aussi dans les textes intégraux et renvoie leurs sections les plus pertinentes. Les termes courants ont leurs synonymes français-anglais ajoutés (« mot de passe » ⇄ « password »), listés dans `synonymes` ; `sans_synonymes` les désactive.",
		Annotations: ro("Rechercher dans CyberSource"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, q Query) (*mcp.CallToolResult, SearchResult, error) {
		r, err := Search(root, q)
		return nil, r, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lire_entree",
		Title:       "Lire une entrée",
		Description: "Renvoie une entrée complète (frontmatter et texte) à partir de son chemin. Pour une RFC, `relations` liste les RFC qu'elle met à jour ou remplace (déclarées par la RFC) et celles de la base qui la mettent à jour ou la remplacent.",
		Annotations: ro("Lire une entrée"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in PathInput) (*mcp.CallToolResult, EntreeLue, error) {
		e, err := Read(root, in.Chemin)
		return nil, e, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lire_texte",
		Title:       "Lire un texte intégral",
		Description: "Lit le texte intégral d'une entrée (PDF officiel ou RFC converti en Markdown). Sans `numero` ni `section`, renvoie le sommaire (numero, niveau, titre, taille). Une section se demande soit par `numero`, sa position dans le sommaire, soit par `section` : titre, identifiant (R12) ou numéro de chapitre (`4` pour « 4. Definitions », `3.1.1`) ; elle est renvoyée avec ses sous-sections. Si plusieurs sections correspondent, renvoie leur liste (numero, titre, section parente) : redemander alors la bonne par `numero`. Un gros sommaire (plus de 150 sections) est condensé aux niveaux de titre les plus hauts, avec `sous_sections` : `numero` + `sommaire: true` donne le sommaire d'une section. Un sommaire ou un contenu trop long est paginé : suivre `suite` (`decalage`).",
		Annotations: ro("Lire un texte intégral"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in TexteInput) (*mcp.CallToolResult, TexteOutput, error) {
		out, err := ReadTexte(root, in)
		return nil, out, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "exigences",
		Title:       "Exigences BCP 14 d'une RFC",
		Description: "Liste les exigences normatives d'une RFC (annexe « Exigences BCP 14 » : phrases MUST, SHOULD… mot pour mot), sous forme compacte {id, niveaux, section, phrase}. Filtres facultatifs : `niveau` (exact : MUST ne renvoie pas MUST NOT), `section` (sous-sections comprises), `texte` (mots de la phrase). Paginé par 100 (`decalage`, `suite`). Utile pour relire une implémentation : « tous les MUST NOT de la RFC 9325 », « les SHOULD qui parlent de cipher ». Citer ensuite l'exigence par sa RFC et sa section.",
		Annotations: ro("Exigences BCP 14 d'une RFC"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in ExigencesInput) (*mcp.CallToolResult, ExigencesOutput, error) {
		out, err := Exigences(root, in)
		return nil, out, err
	})

	return s
}

// Run sert le dépôt sur l'entrée et la sortie standard jusqu'à la
// déconnexion du client.
func Run(ctx context.Context, root string) error {
	return New(root).Run(ctx, &mcp.StdioTransport{})
}
