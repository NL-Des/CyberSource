package textes

import (
	"regexp"
	"strings"
)

// TitreAnnexeExigences est le titre de l'annexe générée par cyber rfc.
const TitreAnnexeExigences = "Annexe CyberSource — Exigences BCP 14"

// Exigence est une phrase normative de l'annexe BCP 14 d'une RFC.
type Exigence struct {
	ID      string   `json:"id"`      // « E12 », unique dans le texte
	Niveaux []string `json:"niveaux"` // « MUST », « SHOULD NOT »…
	Section string   `json:"section"` // « 3.1.1 », sans « § »
	Phrase  string   `json:"phrase"`  // mot pour mot ; un tableau suit sur les lignes suivantes
}

var exigenceRe = regexp.MustCompile(`^- \*\*(E\d+)\*\* · (.+?) · §(.+?) — (.*)$`)

// Exigences renvoie les exigences de l'annexe BCP 14 du texte, dans l'ordre ;
// nil si le texte n'a pas d'annexe. Les lignes indentées qui suivent une
// exigence (tableau) lui sont rattachées.
func (t Texte) Exigences() []Exigence {
	var annexe *Section
	for i := range t.Sections {
		if t.Sections[i].Titre == TitreAnnexeExigences {
			annexe = &t.Sections[i]
		}
	}
	if annexe == nil {
		return nil
	}
	var out []Exigence
	for _, l := range strings.Split(annexe.entier, "\n") {
		if m := exigenceRe.FindStringSubmatch(l); m != nil {
			var niveaux []string
			for _, n := range strings.Split(m[2], ",") {
				niveaux = append(niveaux, strings.TrimSpace(n))
			}
			out = append(out, Exigence{ID: m[1], Niveaux: niveaux, Section: strings.TrimSpace(m[3]), Phrase: m[4]})
			continue
		}
		if len(out) > 0 && strings.HasPrefix(l, "  ") {
			out[len(out)-1].Phrase += "\n" + strings.TrimPrefix(l, "  ")
		}
	}
	return out
}

// FiltreExigences sélectionne des exigences. Un champ vide ne filtre pas.
type FiltreExigences struct {
	Niveau  string  // un des niveaux de l'exigence, exactement (« MUST » ne prend pas « MUST NOT »)
	Section string  // la section ou l'une de ses sous-sections (« 3.1 » prend « 3.1.1 », pas « 3.10 »)
	Termes  []Terme // tous présents dans la phrase
}

// Garde indique si l'exigence passe le filtre.
func (f FiltreExigences) Garde(e Exigence) bool {
	if n := strings.ToUpper(strings.Join(strings.Fields(f.Niveau), " ")); n != "" {
		ok := false
		for _, x := range e.Niveaux {
			ok = ok || x == n
		}
		if !ok {
			return false
		}
	}
	if s := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(f.Section), "§"), "."); s != "" {
		sec := strings.ToLower(e.Section)
		s = strings.ToLower(s)
		if sec != s && !strings.HasPrefix(sec, s+".") && !strings.HasPrefix(sec, s+" ") {
			return false
		}
	}
	if len(f.Termes) > 0 {
		p := Fold(e.Phrase)
		for _, w := range f.Termes {
			if w.index(p) < 0 {
				return false
			}
		}
	}
	return true
}
