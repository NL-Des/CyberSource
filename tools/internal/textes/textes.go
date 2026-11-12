// Package textes lit les textes intégraux de `_textes/` : des PDF officiels
// convertis en Markdown, rattachés à une entrée. Il les découpe en sections
// (titres Markdown) pour qu'une IA puisse lire un sommaire, une section ou
// des extraits, plutôt qu'un document entier de plusieurs centaines de pages.
package textes

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"cybersource/tools/internal/frontmatter"
)

// Dir est le dossier des textes intégraux, relatif à la racine.
const Dir = "_textes"

// Champs du frontmatter d'un texte.
const (
	FieldEntree     = "entree"
	FieldPDF        = "pdf"
	FieldVersionDoc = "version_document"
	FieldConvertiLe = "converti_le"
)

// KnownFields : champs autorisés dans le frontmatter d'un texte.
var KnownFields = []string{FieldEntree, FieldPDF, FieldVersionDoc, FieldConvertiLe}

// Section est une partie du texte délimitée par un titre Markdown.
type Section struct {
	Numero int    `json:"numero"` // 1 pour la première section
	Niveau int    `json:"niveau"` // nombre de # ; 0 pour le texte avant le premier titre
	Titre  string `json:"titre"`
	Taille int    `json:"taille"` // caractères de la section, sous-sections comprises
	propre string // texte propre à la section (jusqu'au titre suivant)
	entier string // texte avec ses sous-sections (jusqu'au titre de même niveau)
}

// Texte est un texte intégral découpé en sections.
type Texte struct {
	Chemin          string    `json:"chemin"`
	Entree          string    `json:"entree"`
	PDF             string    `json:"pdf,omitempty"`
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

// Section renvoie une section par son numéro (« 3 ») ou par son titre
// (sans casse ni accents, correspondance exacte puis partielle). Le contenu
// renvoyé comprend les sous-sections.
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
	for _, s := range t.Sections {
		if Fold(s.Titre) == want {
			return s, s.entier, nil
		}
	}
	for _, s := range t.Sections {
		if want != "" && strings.Contains(Fold(s.Titre), want) {
			return s, s.entier, nil
		}
	}
	return Section{}, "", fmt.Errorf("section %q introuvable : consulter le sommaire", ref)
}

// Match est une section qui contient tous les mots cherchés.
type Match struct {
	Numero  int    `json:"numero"`
	Titre   string `json:"titre"`
	Extrait string `json:"extrait"`
}

// MaxMatches est le nombre maximal de sections renvoyées par texte.
const MaxMatches = 5

const extraitRunes = 240

// Find renvoie les sections (texte propre, sans les sous-sections, titre
// compris) qui contiennent tous les mots, avec un extrait autour du premier.
// Les mots doivent déjà être passés par Fold.
func (t Texte) Find(words []string) []Match {
	if len(words) == 0 {
		return nil
	}
	var out []Match
	for _, s := range t.Sections {
		hay := []rune(s.Titre + "\n" + s.propre)
		folded := string(foldRunes(hay))
		ok := true
		for _, w := range words {
			if !strings.Contains(folded, w) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		out = append(out, Match{Numero: s.Numero, Titre: s.Titre, Extrait: extract(hay, folded, words[0])})
		if len(out) == MaxMatches {
			break
		}
	}
	return out
}

// extract découpe environ extraitRunes caractères autour de la première
// occurrence de w. folded a le même nombre de runes que hay.
func extract(hay []rune, folded, w string) string {
	at := len([]rune(folded[:strings.Index(folded, w)]))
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

// accents associe une lettre accentuée à sa lettre de base (une rune pour
// une rune : les positions restent alignées).
var accents = map[rune]rune{
	'à': 'a', 'â': 'a', 'ä': 'a', 'á': 'a', 'ç': 'c',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'î': 'i', 'ï': 'i', 'í': 'i', 'ô': 'o', 'ö': 'o', 'ó': 'o',
	'ù': 'u', 'û': 'u', 'ü': 'u', 'ú': 'u', 'ÿ': 'y', 'ñ': 'n',
	'œ': 'o', 'æ': 'a', '’': '\'',
}

func foldRunes(rs []rune) []rune {
	out := make([]rune, len(rs))
	for i, r := range rs {
		r = unicode.ToLower(r)
		if b, ok := accents[r]; ok {
			r = b
		}
		out[i] = r
	}
	return out
}

// Fold met en minuscules et retire les accents, pour une recherche
// insensible à la casse et aux accents (« Hygiène » trouve « hygiene »).
func Fold(s string) string { return string(foldRunes([]rune(s))) }
