// Package textes lit les textes intégraux de `_textes/` : des PDF officiels
// ou des RFC convertis en Markdown, rattachés à une entrée. Il les découpe en sections
// (titres Markdown) pour qu'une IA puisse lire un sommaire, une section ou
// des extraits, plutôt qu'un document entier de plusieurs centaines de pages.
package textes

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"cybersource/tools/internal/frontmatter"
)

// Dir est le dossier des textes intégraux, relatif à la racine.
const Dir = "_textes"

// Champs du frontmatter d'un texte.
const (
	FieldEntree = "entree"
	FieldPDF    = "pdf"
	// FieldTexteSource est l'URL du texte officiel quand ce n'est pas un PDF (RFC).
	FieldTexteSource = "texte_source"
	FieldVersionDoc  = "version_document"
	FieldConvertiLe  = "converti_le"
	// FieldEmpreintePDF est l'empreinte SHA-256 du PDF converti
	// (« sha256:<hex> ») : cyber maj la compare au PDF en ligne.
	FieldEmpreintePDF = "empreinte_pdf"
	// Relations figées d'une RFC (déclarées dans son en-tête) : RFC qu'elle
	// met à jour (« Updates ») et qu'elle remplace (« Obsoletes »).
	FieldMetAJour = "met_a_jour"
	FieldRemplace = "remplace"
)

// KnownFields : champs autorisés dans le frontmatter d'un texte.
var KnownFields = []string{FieldEntree, FieldPDF, FieldTexteSource, FieldVersionDoc, FieldMetAJour, FieldRemplace, FieldConvertiLe, FieldEmpreintePDF}

// Section est une partie du texte délimitée par un titre Markdown.
type Section struct {
	Numero int    `json:"numero"` // 1 pour la première section
	Niveau int    `json:"niveau"` // nombre de # ; 0 pour le texte avant le premier titre
	Titre  string `json:"titre"`
	Taille int    `json:"taille"` // caractères de la section, sous-sections comprises
	// SousSections n'est rempli que dans un sommaire condensé : nombre de
	// sous-sections masquées ou non, à demander avec Sommaire(numéro).
	SousSections int    `json:"sous_sections,omitempty"`
	propre       string // texte propre à la section (jusqu'au titre suivant)
	entier       string // texte avec ses sous-sections (jusqu'au titre de même niveau)
}

// Texte est un texte intégral découpé en sections.
type Texte struct {
	Chemin          string    `json:"chemin"`
	Entree          string    `json:"entree"`
	PDF             string    `json:"pdf,omitempty"`
	TexteSource     string    `json:"texte_source,omitempty"`
	VersionDocument string    `json:"version_document,omitempty"`
	ConvertiLe      string    `json:"converti_le,omitempty"`
	Sections        []Section `json:"sommaire"`
}

// Paths renvoie les chemins relatifs (séparateur `/`, triés) des fichiers
// `.md` de Dir. Un dossier absent n'est pas une erreur.
func Paths(root string) ([]string, error) {
	des, err := os.ReadDir(filepath.Join(root, Dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, d := range des {
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			out = append(out, Dir+"/"+d.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// ForEntry renvoie le chemin du texte intégral d'une entrée (même nom de
// fichier dans Dir), ou "" s'il n'existe pas.
func ForEntry(root, entree string) string {
	p := Dir + "/" + path.Base(entree)
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
		return ""
	}
	return p
}

// Read lit et découpe un texte à partir de son chemin relatif.
func Read(root, chemin string) (Texte, error) {
	clean := path.Clean(strings.TrimPrefix(filepath.ToSlash(chemin), "./"))
	if path.Dir(clean) != Dir || !strings.HasSuffix(clean, ".md") {
		return Texte{}, fmt.Errorf("chemin %q invalide : attendu %s/<nom>.md", chemin, Dir)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(clean)))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Texte{}, fmt.Errorf("texte introuvable : %s", clean)
		}
		return Texte{}, err
	}
	return Parse(clean, string(data))
}

// Load lit tous les textes de Dir. Un fichier illisible est ignoré
// (cyber lint le signale).
func Load(root string) ([]Texte, error) {
	paths, err := Paths(root)
	if err != nil {
		return nil, err
	}
	var out []Texte
	for _, p := range paths {
		t, err := Read(root, p)
		if err == nil {
			out = append(out, t)
		}
	}
	return out, nil
}

// Parse découpe le contenu d'un texte. Les titres dans un bloc de code
// délimité par ``` ne comptent pas.
func Parse(chemin, content string) (Texte, error) {
	block, body, err := frontmatter.Split(content)
	if err != nil {
		return Texte{}, err
	}
	fm, err := frontmatter.Parse(block)
	if err != nil {
		return Texte{}, err
	}
	s := func(k string) string { v, _ := fm.Scalar(k); return strings.TrimSpace(v) }
	t := Texte{
		Chemin:          chemin,
		Entree:          s(FieldEntree),
		PDF:             s(FieldPDF),
		TexteSource:     s(FieldTexteSource),
		VersionDocument: s(FieldVersionDoc),
		ConvertiLe:      s(FieldConvertiLe),
	}
	t.Sections = split(body)
	return t, nil
}

// heading renvoie le niveau et le titre d'une ligne de titre Markdown.
func heading(line string) (int, string, bool) {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n >= len(line) || line[n] != ' ' {
		return 0, "", false
	}
	return n, strings.TrimSpace(strings.TrimRight(line[n:], "# ")), true
}

// marqueurListe reconnaît un marqueur d'élément de liste en tête de ligne
// (« - », « * », « 2. », « a. »), éventuellement répété (liste imbriquée).
var marqueurListe = regexp.MustCompile(`^\s*(?:(?:[-*+]|[0-9]+[.)]|[a-z][.)])\s+)+`)

// fenceCode indique si la ligne ouvre ou ferme un bloc de code délimité par
// « ``` », y compris en tête d'un élément de liste (« 2. ``` », du
// CommonMark valide, produit par cyber rfc quand une définition commence par
// du texte préformaté).
func fenceCode(l string) bool {
	return strings.HasPrefix(strings.TrimSpace(marqueurListe.ReplaceAllString(l, "")), "```")
}

func split(body string) []Section {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	type mark struct {
		line, niveau int
		titre        string
	}
	var marks []mark
	inCode := false
	for i, l := range lines {
		if fenceCode(l) {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if n, titre, ok := heading(l); ok {
			marks = append(marks, mark{i, n, titre})
		}
	}
	// Texte avant le premier titre.
	first := len(lines)
	if len(marks) > 0 {
		first = marks[0].line
	}
	if intro := strings.TrimSpace(strings.Join(lines[:first], "\n")); intro != "" {
		marks = append([]mark{{-1, 0, "Préambule"}}, marks...)
	}

	join := func(from, to int) string { return strings.TrimSpace(strings.Join(lines[from:to], "\n")) }
	var out []Section
	for i, m := range marks {
		start := m.line + 1
		nextAny := len(lines)
		if i+1 < len(marks) {
			nextAny = marks[i+1].line
		}
		nextSame := len(lines)
		if m.niveau > 0 {
			for _, o := range marks[i+1:] {
				if o.niveau <= m.niveau {
					nextSame = o.line
					break
				}
			}
		} else {
			nextSame = nextAny
		}
		entier := join(start, nextSame)
		out = append(out, Section{
			Numero: i + 1,
			Niveau: m.niveau,
			Titre:  m.titre,
			Taille: len([]rune(entier)),
			propre: join(start, nextAny),
			entier: entier,
		})
	}
	return out
}

// SeuilGeant est la taille (en caractères), hors blocs de code, au-delà de
// laquelle le texte propre d'une section signale probablement un découpage
// manqué (titres avalés). Les vecteurs de test et le code n'y comptent pas.
const SeuilGeant = 50000

// horsCode compte les caractères de s situés hors des blocs de code.
func horsCode(s string) int {
	n, code := 0, false
	for _, l := range strings.Split(s, "\n") {
		if fenceCode(l) {
			code = !code
			continue
		}
		if !code {
			n += utf8.RuneCountInString(l) + 1
		}
	}
	return n
}

// Geante est une section dont le texte propre dépasse SeuilGeant hors code.
type Geante struct {
	Section
	HorsCode int
}

// SectionsGeantes renvoie les sections dont le texte propre (sans les
// sous-sections), hors blocs de code, dépasse seuil caractères.
func (t Texte) SectionsGeantes(seuil int) []Geante {
	var out []Geante
	for _, s := range t.Sections {
		if n := horsCode(s.propre); n > seuil {
			out = append(out, Geante{s, n})
		}
	}
	return out
}

// SeuilSommaire est le nombre de sections au-delà duquel un sommaire est
// condensé, puis paginé.
const SeuilSommaire = 150

// MaxContenu est la taille maximale (en caractères) du contenu renvoyé en
// une fois ; au-delà, le contenu est paginé.
const MaxContenu = 30000

// Sommaire est une page de sommaire.
type Sommaire struct {
	Sections []Section
	Total    int  // sections couvertes (texte entier ou descendants d'une section)
	Condense bool // seuls les niveaux de titre les plus hauts sont listés
	Tronque  bool // d'autres sections suivent, à partir de Suivant
	Suivant  int
}

// fin renvoie l'indice qui suit le dernier descendant de la section i.
func (t Texte) fin(i int) int {
	n := t.Sections[i].Niveau
	j := i + 1
	if n == 0 {
		return j
	}
	for j < len(t.Sections) && t.Sections[j].Niveau > n {
		j++
	}
	return j
}

// Sommaire renvoie le sommaire du texte (parent < 0) ou des descendants de
// la section d'indice parent, à partir de decalage. Au-delà de SeuilSommaire
// sections, seuls les deux niveaux de titre les plus hauts sont gardés (un
// seul si cela ne suffit pas), chacun avec son nombre de sous-sections. Si la
// liste dépasse encore le seuil (glossaire plat), elle est paginée.
func (t Texte) Sommaire(parent, decalage int) Sommaire {
	from, to := 0, len(t.Sections)
	if parent >= 0 {
		from, to = parent+1, t.fin(parent)
	}
	res := Sommaire{Total: to - from}
	var items []Section
	if to-from <= SeuilSommaire {
		items = append(items, t.Sections[from:to]...)
	} else {
		var niveaux []int
		for _, s := range t.Sections[from:to] {
			if s.Niveau > 0 && !slices.Contains(niveaux, s.Niveau) {
				niveaux = append(niveaux, s.Niveau)
			}
		}
		slices.Sort(niveaux)
		for n := min(2, len(niveaux)); n >= 1; n-- {
			items = items[:0]
			for i := from; i < to; i++ {
				s := t.Sections[i]
				if s.Niveau == 0 || s.Niveau <= niveaux[n-1] {
					s.SousSections = t.fin(i) - i - 1
					items = append(items, s)
				}
			}
			if len(items) <= SeuilSommaire {
				break
			}
		}
		res.Condense = len(items) < to-from
	}
	if decalage >= len(items) {
		items = nil
	} else if decalage > 0 {
		items = items[decalage:]
	}
	if len(items) > SeuilSommaire {
		items = items[:SeuilSommaire]
		res.Tronque, res.Suivant = true, decalage+SeuilSommaire
	}
	res.Sections = items
	return res
}

// Page renvoie au plus MaxContenu caractères de contenu à partir de decalage,
// coupés de préférence à une fin de ligne, et le décalage de la page suivante
// (0 s'il n'y en a pas).
func Page(contenu string, decalage int) (string, int) {
	rs := []rune(contenu)
	if decalage >= len(rs) {
		return "", 0
	}
	decalage = max(0, decalage)
	end := decalage + MaxContenu
	if end >= len(rs) {
		return string(rs[decalage:]), 0
	}
	for j := end - 1; j > decalage+MaxContenu/2; j-- {
		if rs[j] == '\n' {
			end = j + 1
			break
		}
	}
	return strings.TrimRight(string(rs[decalage:end]), "\n"), end
}

// maxCandidats borne la liste des sections proposées quand un titre est ambigu.
const maxCandidats = 30

// SectionNumero renvoie la section de numéro n (position dans le sommaire,
// à partir de 1) et son contenu, sous-sections comprises.
func (t Texte) SectionNumero(n int) (Section, string, error) {
	if n < 1 || n > len(t.Sections) {
		return Section{}, "", fmt.Errorf("numero %d inexistant : le sommaire compte %d sections", n, len(t.Sections))
	}
	s := t.Sections[n-1]
	return s, s.entier, nil
}

// Section renvoie une section par son titre, son identifiant ou son numéro
// de chapitre, sans casse ni accents (la position dans le sommaire se
// demande avec SectionNumero). La référence est cherchée en quatre passes :
// titre exact, puis identifiant exact (partie avant « — », ex. « R12 »,
// « Fiche 2 »), puis numéro de chapitre en tête du titre (« 4 » trouve
// « 4. Definitions », « 3.1.1 » trouve « 3.1.1. Titre »), puis
// correspondance partielle. Si une passe trouve plusieurs sections, aucune
// n'est choisie au hasard : l'erreur liste leurs numéros et leur section
// parente, pour redemander la bonne par son numero. Le contenu renvoyé
// comprend les sous-sections.
func (t Texte) Section(ref string) (Section, string, error) {
	ref = strings.TrimSpace(ref)
	want := Fold(ref)
	if want == "" {
		return Section{}, "", fmt.Errorf("section vide : donner un titre, un identifiant ou un numéro de chapitre")
	}
	num := strings.TrimSuffix(want, ".")
	passes := []func(titre string) bool{
		func(titre string) bool { return titre == want },
		func(titre string) bool { id, _, ok := strings.Cut(titre, " — "); return ok && id == want },
		// Numéro de section : « 3.1 » trouve « 3.1. Titre » ou « 3.1 Titre »,
		// mais pas « 3.1.1. Titre ».
		func(titre string) bool {
			return strings.HasPrefix(titre, num+". ") || strings.HasPrefix(titre, num+" ")
		},
		func(titre string) bool { return strings.Contains(titre, want) },
	}
	for _, match := range passes {
		var found []int
		for i, s := range t.Sections {
			if match(Fold(s.Titre)) {
				found = append(found, i)
			}
		}
		switch {
		case len(found) == 1:
			s := t.Sections[found[0]]
			return s, s.entier, nil
		case len(found) > 1:
			return Section{}, "", t.ambigu(ref, found)
		}
	}
	return Section{}, "", fmt.Errorf("section %q introuvable : consulter le sommaire, puis demander la section par son titre ou par son numero (position dans le sommaire)", ref)
}

// ambigu construit l'erreur qui liste les sections candidates d'un titre ambigu.
func (t Texte) ambigu(ref string, idx []int) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%d sections correspondent à %q : redemander la bonne avec numero: <n°>.", len(idx), ref)
	for k, i := range idx {
		if k == maxCandidats {
			fmt.Fprintf(&b, "\n- … et %d autres : préciser le titre ou consulter le sommaire", len(idx)-k)
			break
		}
		s := t.Sections[i]
		fmt.Fprintf(&b, "\n- n° %d « %s »", s.Numero, s.Titre)
		if p := t.parent(i); p != "" {
			fmt.Fprintf(&b, " (dans « %s »)", p)
		}
	}
	return errors.New(b.String())
}

// parent renvoie le titre de la section qui contient la section d'indice i.
func (t Texte) parent(i int) string {
	niveau := t.Sections[i].Niveau
	for j := i - 1; j >= 0; j-- {
		if s := t.Sections[j]; s.Niveau > 0 && s.Niveau < niveau {
			return s.Titre
		}
	}
	return ""
}

// Match est une section qui contient tous les mots cherchés.
type Match struct {
	Numero  int     `json:"numero"`
	Titre   string  `json:"titre"`
	Extrait string  `json:"extrait"`
	Score   float64 `json:"-"`
}

// MaxMatches est le nombre maximal de sections renvoyées par texte.
const MaxMatches = 3

const extraitRunes = 240

// Resultat regroupe les sections d'un texte qui contiennent tous les mots,
// les mieux classées d'abord.
type Resultat struct {
	Chemin   string
	Entree   string
	Score    float64 // meilleur score de section, bonus compris
	Total    int     // sections correspondantes, avant la limite MaxMatches
	Sections []Match
}

// Chercher renvoie, pour chaque texte qui en contient, les sections (texte
// propre, sans les sous-sections, titre compris) qui contiennent tous les
// termes, classées par BM25 sur l'ensemble des sections de txs. bonus (nil
// accepté) multiplie le score d'un texte. Les termes viennent de Termes. Les textes sont triés par score décroissant, puis par chemin.
func Chercher(txs []Texte, mots []Terme, bonus func(Texte) float64) []Resultat {
	if len(mots) == 0 {
		return nil
	}
	type ref struct{ t, s int }
	var refs []ref
	var docs []Doc
	for ti, t := range txs {
		for si, s := range t.Sections {
			refs = append(refs, ref{ti, si})
			docs = append(docs, Doc{Titre: Fold(s.Titre), Corps: Fold(s.propre)})
		}
	}
	c := NewCorpus(mots, docs)
	parTexte := map[int]*Resultat{}
	var ordre []int
	for i, d := range docs {
		if !c.Correspond(d) {
			continue
		}
		t := txs[refs[i].t]
		r, ok := parTexte[refs[i].t]
		if !ok {
			r = &Resultat{Chemin: t.Chemin, Entree: t.Entree}
			parTexte[refs[i].t] = r
			ordre = append(ordre, refs[i].t)
		}
		s := t.Sections[refs[i].s]
		score := c.Score(d)
		if bibliographie(d.Titre) {
			score *= poidsBibliographie
		}
		r.Sections = append(r.Sections, Match{Numero: s.Numero, Titre: s.Titre, Score: score})
	}
	out := make([]Resultat, 0, len(ordre))
	for _, ti := range ordre {
		r := parTexte[ti]
		sort.SliceStable(r.Sections, func(i, j int) bool { return r.Sections[i].Score > r.Sections[j].Score })
		r.Total = len(r.Sections)
		r.Sections = sansDoublon(sansBibliographie(r.Sections))
		if len(r.Sections) > MaxMatches {
			r.Sections = r.Sections[:MaxMatches]
		}
		t := txs[ti]
		for k := range r.Sections {
			s := t.Sections[r.Sections[k].Numero-1]
			r.Sections[k].Extrait = extract([]rune(s.Titre+"\n"+s.propre), mots)
		}
		// Un texte qui traite le sujet en plusieurs endroits passe devant une
		// section isolée : somme des meilleures sections.
		for _, m := range r.Sections {
			r.Score += m.Score
		}
		if bonus != nil {
			r.Score *= bonus(t)
		}
		out = append(out, *r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Chemin < out[j].Chemin
	})
	return out
}

// poidsBibliographie réduit le score des listes de références, qui citent
// des titres d'autres documents sans traiter le sujet.
const poidsBibliographie = 0.2

// bibliographie indique si un titre (normalisé) est celui d'une liste de
// références.
func bibliographie(titre string) bool {
	return strings.Contains(titre, "references") || strings.Contains(titre, "bibliograph")
}

// sansBibliographie retire les listes de références quand le texte
// correspond aussi ailleurs : elles citent le sujet sans le traiter. Un texte
// qui ne correspond que dans ses références les garde (score pénalisé).
func sansBibliographie(ms []Match) []Match {
	out := ms[:0:0]
	for _, m := range ms {
		if !bibliographie(Fold(m.Titre)) {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return ms
	}
	return out
}

// cle ramène « 3.1.1. Titre » et sa reprise « §3.1.1 Titre » de l'annexe
// d'exigences à la même clé.
func cle(titre string) string {
	t := strings.TrimPrefix(Fold(titre), "§")
	if num, reste, ok := strings.Cut(t, " "); ok {
		return strings.TrimSuffix(num, ".") + " " + reste
	}
	return t
}

// sansDoublon garde, parmi les sections classées, la première de chaque clé.
func sansDoublon(ms []Match) []Match {
	vu := map[string]bool{}
	out := ms[:0:0]
	for _, m := range ms {
		k := cle(m.Titre)
		if vu[k] {
			continue
		}
		vu[k] = true
		out = append(out, m)
	}
	return out
}

// Find renvoie les sections d'un seul texte qui contiennent tous les mots,
// classées par pertinence (au plus MaxMatches).
func (t Texte) Find(words []Terme) []Match {
	r := Chercher([]Texte{t}, words, nil)
	if len(r) == 0 {
		return nil
	}
	return r[0].Sections
}

// maxOccurrences borne le nombre d'occurrences de chaque terme examinées
// pour placer un extrait.
const maxOccurrences = 500

// extract découpe environ extraitRunes caractères de hay autour du passage
// le plus dense en termes cherchés : la fenêtre qui contient le plus de
// termes distincts, puis le plus d'occurrences ; à défaut, le début.
func extract(hay []rune, mots []Terme) string {
	f, pos := foldPos(hay)
	folded := string(f)
	// Positions en runes du texte normalisé, pour chaque terme.
	type occ struct{ at, terme int }
	var occs []occ
	for k, w := range mots {
		prev, prevRune := 0, 0
		for _, b := range w.occurrences(folded, maxOccurrences) {
			prevRune += utf8.RuneCountInString(folded[prev:b])
			prev = b
			occs = append(occs, occ{prevRune, k})
		}
	}
	sort.Slice(occs, func(i, j int) bool { return occs[i].at < occs[j].at })
	// Fenêtre glissante de largeur fenetre sur les occurrences.
	const fenetre = extraitRunes * 2 / 3
	at, best, bestN := 0, -1, -1
	compte := make([]int, len(mots))
	distincts, j := 0, 0
	for i := range occs {
		for j < len(occs) && occs[j].at < occs[i].at+fenetre {
			if compte[occs[j].terme] == 0 {
				distincts++
			}
			compte[occs[j].terme]++
			j++
		}
		if n := j - i; distincts > best || distincts == best && n > bestN {
			best, bestN, at = distincts, n, occs[i].at
		}
		compte[occs[i].terme]--
		if compte[occs[i].terme] == 0 {
			distincts--
		}
	}
	if len(pos) > 0 && at < len(pos) {
		at = pos[at]
	}
	start := max(0, at-extraitRunes/6)
	end := min(len(hay), start+extraitRunes)
	ex := strings.Join(strings.Fields(string(hay[start:end])), " ")
	if start > 0 {
		ex = "… " + ex
	}
	if end < len(hay) {
		ex += " …"
	}
	return ex
}

// accents associe une lettre accentuée ou une ligature (déjà en minuscule)
// à son équivalent sans accent.
var accents = map[rune]string{
	'à': "a", 'â': "a", 'ä': "a", 'á': "a", 'ç': "c",
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e",
	'î': "i", 'ï': "i", 'í': "i", 'ô': "o", 'ö': "o", 'ó': "o",
	'ù': "u", 'û': "u", 'ü': "u", 'ú': "u", 'ÿ': "y", 'ñ': "n",
	'œ': "oe", 'æ': "ae", '’': "'",
}

// foldPos normalise rs comme Fold et
// renvoie, pour chaque rune produite, l'indice de la rune d'origine : une
// ligature produit deux runes, les extraits restent alignés sur le texte.
func foldPos(rs []rune) ([]rune, []int) {
	out := make([]rune, 0, len(rs))
	pos := make([]int, 0, len(rs))
	for i, r := range rs {
		if unicode.IsSpace(r) {
			if len(out) > 0 && out[len(out)-1] == ' ' {
				continue
			}
			r = ' '
		}
		r = unicode.ToLower(r)
		if b, ok := accents[r]; ok {
			for _, x := range b {
				out = append(out, x)
				pos = append(pos, i)
			}
			continue
		}
		out = append(out, r)
		pos = append(pos, i)
	}
	return out, pos
}

// Fold met en minuscules, retire les accents, développe œ et æ et réduit
// toute suite d'espaces (retours à la ligne compris) à une espace, pour une
// recherche insensible à la casse et aux accents (« Hygiène » trouve
// « hygiene », « coeur » trouve « cœur ») et pour qu'une expression exacte
// soit trouvée même coupée par un retour à la ligne.
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	espace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !espace {
				b.WriteByte(' ')
			}
			espace = true
			continue
		}
		espace = false
		r = unicode.ToLower(r)
		if a, ok := accents[r]; ok {
			b.WriteString(a)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
