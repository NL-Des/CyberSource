package rfc

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Meta décrit une RFC d'après rfc-index.txt (ou, à défaut, son en-tête).
type Meta struct {
	Numero      int
	Statut      string // ex. PROPOSED STANDARD
	Serie       string // ex. BCP 195, STD 13 ; vide sinon
	Date        string // AAAA-MM
	ObsoletePar string // ex. RFC9846 ; vide si en vigueur
	// Relations déclarées par la RFC elle-même, figées à sa publication :
	// elles sont écrites dans le texte intégral (met_a_jour, remplace).
	MetAJour []int // « Updates »
	Remplace []int // « Obsoletes »
	// MiseAJourPar (« Updated by ») évolue avec les publications : il sert
	// seulement à `cyber rfc --statut`, jamais stocké.
	MiseAJourPar []int
}

// Historique indique si la RFC a le statut HISTORIC.
func (m Meta) Historique() bool { return m.Statut == "HISTORIC" }

// Refus renvoie la raison pour laquelle la RFC n'est pas en vigueur, ou "".
func (m Meta) Refus() string {
	switch {
	case m.ObsoletePar != "":
		return "Obsoleted by " + m.ObsoletePar
	case m.Historique():
		return "Historic"
	}
	return ""
}

// Categorie renvoie la série (BCP x, STD x) ou, à défaut, le statut en
// casse de titre (Proposed Standard, Informational…).
func (m Meta) Categorie() string {
	if m.Serie != "" {
		return m.Serie
	}
	words := strings.Fields(strings.ToLower(m.Statut))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

// VersionDocument renvoie la valeur du champ `version_document`, ex.
// "BCP 195 (2022-11), RFC 9325".
func (m Meta) VersionDocument() string {
	var b strings.Builder
	if c := m.Categorie(); c != "" {
		b.WriteString(c)
	}
	if m.Date != "" {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "(%s)", m.Date)
	}
	if b.Len() > 0 {
		b.WriteString(", ")
	}
	fmt.Fprintf(&b, "RFC %d", m.Numero)
	return b.String()
}

var (
	idxStartRe  = regexp.MustCompile(`^(\d{4,5}) `)
	idxStatusRe = regexp.MustCompile(`\(Status: ([A-Z ]+)\)`)
	idxAlsoRe   = regexp.MustCompile(`\(Also (BCP|STD)0*(\d+)`)
	idxObsRe    = regexp.MustCompile(`\(Obsoleted by ([^)]*)\)`)
	idxUpdRe    = regexp.MustCompile(`\(Updates ([^)]*)\)`)
	idxRempRe   = regexp.MustCompile(`\(Obsoletes ([^)]*)\)`)
	idxUpdByRe  = regexp.MustCompile(`\(Updated by ([^)]*)\)`)
	idxNumRe    = regexp.MustCompile(`RFC\s*0*(\d+)`)
	monthYearRe = regexp.MustCompile(`\b(January|February|March|April|May|June|July|August|September|October|November|December) (\d{4})\b`)
)

var months = map[string]int{
	"January": 1, "February": 2, "March": 3, "April": 4, "May": 5, "June": 6,
	"July": 7, "August": 8, "September": 9, "October": 10, "November": 11, "December": 12,
}

func monthYear(s string) string {
	m := monthYearRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%s-%02d", m[2], months[m[1]])
}

// numeros renvoie les numéros de RFC cités dans s (« RFC5288, RFC6066 »),
// sans les autres documents (BCP, STD, FYI).
func numeros(s string, re *regexp.Regexp) []int {
	var out []int
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// relation renvoie les numéros de la relation re (ex. « (Updates …) ») du
// bloc d'index text.
func relation(text string, re *regexp.Regexp) []int {
	if s := re.FindStringSubmatch(text); s != nil {
		return numeros(s[1], idxNumRe)
	}
	return nil
}

// ParseIndex analyse rfc-index.txt : une entrée par bloc qui commence par
// le numéro en colonne 0. Les entrées « Not Issued » sont ignorées.
func ParseIndex(content string) map[int]Meta {
	out := map[int]Meta{}
	flush := func(block []string) {
		if len(block) == 0 {
			return
		}
		text := strings.Join(strings.Fields(strings.Join(block, " ")), " ")
		m := idxStartRe.FindStringSubmatch(text)
		if m == nil || strings.Contains(text, "Not Issued") {
			return
		}
		n, _ := strconv.Atoi(m[1])
		meta := Meta{Numero: n, Date: monthYear(text)}
		if s := idxStatusRe.FindStringSubmatch(text); s != nil {
			meta.Statut = strings.TrimSpace(s[1])
		}
		if s := idxAlsoRe.FindStringSubmatch(text); s != nil {
			meta.Serie = s[1] + " " + s[2]
		}
		if s := idxObsRe.FindStringSubmatch(text); s != nil {
			meta.ObsoletePar = strings.ReplaceAll(strings.TrimSpace(s[1]), " ", "")
		}
		meta.MetAJour = relation(text, idxUpdRe)
		meta.Remplace = relation(text, idxRempRe)
		meta.MiseAJourPar = relation(text, idxUpdByRe)
		out[n] = meta
	}
	var block []string
	for _, l := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if idxStartRe.MatchString(l) {
			flush(block)
			block = []string{l}
			continue
		}
		if strings.TrimSpace(l) == "" {
			flush(block)
			block = nil
			continue
		}
		if block != nil {
			block = append(block, l)
		}
	}
	flush(block)
	return out
}

var (
	hdrCategoryRe = regexp.MustCompile(`^Category: (\S+(?: \S+)*?)(?:\s{2,}|$)`)
	hdrSerieRe    = regexp.MustCompile(`^(BCP|STD): (\d+)`)
	// « Updates: 5288, 6066 » et « Obsoletes: 7525 » dans la colonne de
	// gauche de l'en-tête (la colonne de droite porte les auteurs).
	hdrUpdRe  = regexp.MustCompile(`^Updates: (?:RFCs? )?([\d, ]+?)(?:\s{2,}|\(|$)`)
	hdrRempRe = regexp.MustCompile(`^Obsoletes: (?:RFCs? )?([\d, ]+?)(?:\s{2,}|\(|$)`)
	hdrNumRe  = regexp.MustCompile(`(\d+)`)
)

// metaFromHeader lit la catégorie, la série et la date dans le bloc
// d'en-tête d'une RFC, quand rfc-index.txt n'est pas disponible.
func metaFromHeader(n int, src string) Meta {
	m := Meta{Numero: n}
	lines := strings.Split(src, "\n")
	seen := false
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			if seen {
				break
			}
			continue
		}
		seen = true
		if s := hdrCategoryRe.FindStringSubmatch(l); s != nil {
			m.Statut = strings.ToUpper(s[1])
			if m.Statut == "STANDARDS TRACK" {
				m.Statut = "" // trop vague : on garde la série ou la date seule
			}
		}
		if s := hdrSerieRe.FindStringSubmatch(l); s != nil {
			m.Serie = s[1] + " " + s[2]
		}
		if d := monthYear(l); d != "" {
			m.Date = d
		}
		if s := hdrUpdRe.FindStringSubmatch(l); s != nil {
			m.MetAJour = numeros(s[1], hdrNumRe)
		}
		if s := hdrRempRe.FindStringSubmatch(l); s != nil {
			m.Remplace = numeros(s[1], hdrNumRe)
		}
	}
	return m
}
