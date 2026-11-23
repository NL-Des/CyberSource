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
	"slices"
	"sort"
	"strconv"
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
)

// KnownFields : champs autorisés dans le frontmatter d'un texte.
var KnownFields = []string{FieldEntree, FieldPDF, FieldTexteSource, FieldVersionDoc, FieldConvertiLe}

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

func split(body string) []Section {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	type mark struct {
		line, niveau int
		titre        string
	}
	var marks []mark
	inCode := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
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

// Section renvoie une section par son numéro (« 3 ») ou par son titre, sans
// casse ni accents. Le titre est cherché en quatre passes : titre exact, puis
// identifiant exact (partie avant « — », ex. « R12 », « Fiche 2 »), puis
// numéro de section en tête du titre (« 3.1.1 »), puis correspondance
// partielle. Si une passe trouve plusieurs sections, aucune
// n'est choisie au hasard : l'erreur liste leurs numéros et leur section
// parente, pour redemander la bonne par son numéro. Le contenu renvoyé
// comprend les sous-sections.
func (t Texte) Section(ref string) (Section, string, error) {
	ref = strings.TrimSpace(ref)
	if n, err := strconv.Atoi(ref); err == nil {
		if n < 1 || n > len(t.Sections) {
			return Section{}, "", fmt.Errorf("section %d inexistante : le texte en compte %d", n, len(t.Sections))
		}
		s := t.Sections[n-1]
		return s, s.entier, nil
	}
	want := Fold(ref)
	if want == "" {
		return Section{}, "", fmt.Errorf("section vide : donner un numéro ou un titre")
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
	return Section{}, "", fmt.Errorf("section %q introuvable : consulter le sommaire", ref)
}

// ambigu construit l'erreur qui liste les sections candidates d'un titre ambigu.
func (t Texte) ambigu(ref string, idx []int) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%d sections correspondent à %q : redemander la bonne par son numéro.", len(idx), ref)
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
// mots, classées par BM25 sur l'ensemble des sections de txs. bonus (nil
// accepté) multiplie le score d'un texte. Les mots doivent déjà être passés
// par Mots ou Fold. Les textes sont triés par score décroissant, puis par chemin.
func Chercher(txs []Texte, mots []string, bonus func(Texte) float64) []Resultat {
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
		r.Sections = sansDoublon(r.Sections)
		if len(r.Sections) > MaxMatches {
			r.Sections = r.Sections[:MaxMatches]
		}
		t := txs[ti]
		for k := range r.Sections {
			s := t.Sections[r.Sections[k].Numero-1]
			r.Sections[k].Extrait = extract([]rune(s.Titre+"\n"+s.propre), mots[0])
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
func (t Texte) Find(words []string) []Match {
	r := Chercher([]Texte{t}, words, nil)
	if len(r) == 0 {
		return nil
	}
	return r[0].Sections
}

// extract découpe environ extraitRunes caractères autour de la première
// occurrence de w (déjà normalisé) dans hay.
func extract(hay []rune, w string) string {
	f, pos := foldPos(hay)
	folded := string(f)
	at := 0
	if i := strings.Index(folded, w); i >= 0 {
		at = pos[utf8.RuneCountInString(folded[:i])]
	}
	start := max(0, at-extraitRunes/3)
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

// foldPos normalise rs (minuscules, sans accents, ligatures développées) et
// renvoie, pour chaque rune produite, l'indice de la rune d'origine : une
// ligature produit deux runes, les extraits restent alignés sur le texte.
func foldPos(rs []rune) ([]rune, []int) {
	out := make([]rune, 0, len(rs))
	pos := make([]int, 0, len(rs))
	for i, r := range rs {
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

// Fold met en minuscules, retire les accents et développe œ et æ, pour une
// recherche insensible à la casse et aux accents (« Hygiène » trouve
// « hygiene », « coeur » trouve « cœur »).
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = unicode.ToLower(r)
		if a, ok := accents[r]; ok {
			b.WriteString(a)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Mots découpe une requête en mots normalisés par Fold. Un identifiant collé
// est séparé entre lettres et chiffres quand la partie lettres a au moins deux
// lettres (« rfc9325 » → « rfc », « 9325 ») ; « x509 » reste entier. Comme
// la recherche se fait par sous-chaîne, la coupe ne fait qu'élargir.
func Mots(q string) []string {
	rs := []rune(Fold(q))
	var b strings.Builder
	lettres := 0
	for _, r := range rs {
		if unicode.IsDigit(r) && lettres >= 2 {
			b.WriteRune(' ')
		}
		if unicode.IsLetter(r) {
			lettres++
		} else {
			lettres = 0
		}
		b.WriteRune(r)
	}
	return strings.Fields(b.String())
}
