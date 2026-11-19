package rfc

import (
	"fmt"
	"regexp"
	"strings"
)

// TitreAnnexe est le titre de l'annexe générée.
const TitreAnnexe = "Annexe CyberSource — Exigences BCP 14"

// Mots-clés BCP 14 retenus (MAY et OPTIONAL sont exclus), du plus long au
// plus court pour que « MUST NOT » l'emporte sur « MUST ». Un mot-clé suivi
// d'un trait d'union (« MUST-level ») n'est pas normatif.
var keywordRe = regexp.MustCompile(`\b(MUST NOT|SHALL NOT|SHOULD NOT|NOT RECOMMENDED|MUST|REQUIRED|SHALL|SHOULD|RECOMMENDED)\b(?:[^-]|$)`)

var quotedRe = regexp.MustCompile(`"[^"]*"`)

// Dans un tableau, le niveau d'exigence est souvent une cellule seule, avec
// un suffixe « + » ou « - » (« SHOULD+ », « MUST- » : RFC 8221, 8247).
var (
	tableKwRe = regexp.MustCompile(`\b(MUST NOT|SHALL NOT|SHOULD NOT|NOT RECOMMENDED|MUST|REQUIRED|SHALL|SHOULD|RECOMMENDED)\b`)
	// Cellule d'un tableau en bloc de code : mot-clé entouré de « | », de
	// deux espaces ou d'une fin de ligne. Un commentaire ABNF (« ; … MUST be »)
	// n'en est pas une.
	cellKwRe = regexp.MustCompile(`(^|\||\s{2})\s*(MUST NOT|SHALL NOT|SHOULD NOT|NOT RECOMMENDED|MUST|REQUIRED|SHALL|SHOULD|RECOMMENDED)[+-]?\s*(\||\s{2}|$)`)
)

// tableKeywords indique si un tableau Markdown contient un mot-clé BCP 14.
func tableKeywords(lines []string) bool {
	for _, l := range lines {
		if tableKwRe.MatchString(quotedRe.ReplaceAllString(l, `""`)) {
			return true
		}
	}
	return false
}

// codeTableKeywords indique si un bloc de code est un tableau dont une
// cellule est un mot-clé BCP 14.
func codeTableKeywords(lines []string) bool {
	for _, l := range lines {
		if cellKwRe.MatchString(quotedRe.ReplaceAllString(l, `""`)) {
			return true
		}
	}
	return false
}

// tableLabels renvoie les mots-clés d'un tableau, dans l'ordre et sans doublon.
func tableLabels(lines []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, l := range lines {
		for _, m := range tableKwRe.FindAllStringSubmatch(quotedRe.ReplaceAllString(l, `""`), -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				out = append(out, m[1])
			}
		}
	}
	return out
}

// Fins de phrase : ponctuation, espace, puis majuscule, guillemet,
// parenthèse ou crochet.
var sentenceEndRe = regexp.MustCompile(`[.!?]["')\]]*\s+["(\[]?[A-Z]`)

// Abréviations après lesquelles un point ne termine pas la phrase.
var abbrev = map[string]bool{
	"e.g.": true, "i.e.": true, "al.": true, "vs.": true, "cf.": true,
	"etc.": true, "Fig.": true, "Sec.": true, "No.": true, "a.k.a.": true,
	"approx.": true, "resp.": true, "Ref.": true,
}

// sentences découpe un paragraphe en phrases.
func sentences(text string) []string {
	var out []string
	start := 0
	for _, loc := range sentenceEndRe.FindAllStringIndex(text, -1) {
		// Position de la ponctuation et dernier mot avant elle.
		p := loc[0]
		word := text[strings.LastIndexByte(text[:p], ' ')+1 : p+1]
		if abbrev[word] || len(word) == 2 && word[0] >= 'A' && word[0] <= 'Z' {
			continue
		}
		end := p + 1
		for end < len(text) && strings.ContainsRune(`"')]`, rune(text[end])) {
			end++
		}
		if s := strings.TrimSpace(text[start:end]); s != "" {
			out = append(out, s)
		}
		start = end
	}
	if s := strings.TrimSpace(text[start:]); s != "" {
		out = append(out, s)
	}
	return out
}

// keywords renvoie les mots-clés d'une phrase, dans l'ordre et sans doublon.
// Les mots-clés entre guillemets (citations, phrase type de la section
// Terminology) ne comptent pas.
func keywords(s string) []string {
	s = quotedRe.ReplaceAllString(s, `""`)
	var out []string
	seen := map[string]bool{}
	for _, m := range keywordRe.FindAllStringSubmatch(s, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// exigences construit l'annexe à partir des passages de prose. Elle renvoie
// le Markdown et le nombre d'exigences.
func exigences(units []unit) (string, int) {
	var b strings.Builder
	n := 0
	var last string
	heading := func(u unit) {
		if id := u.sec.id(); id != last {
			if u.sec.num != "" {
				fmt.Fprintf(&b, "\n### %s\n\n", strings.TrimSpace("§"+id+" "+u.sec.name))
			} else {
				fmt.Fprintf(&b, "\n### %s\n\n", u.sec.name)
			}
			last = id
		}
	}
	for _, u := range units {
		if u.table != nil {
			// Le tableau est recopié tel quel, sous un élément de liste.
			heading(u)
			n++
			fmt.Fprintf(&b, "- **E%d** · %s · §%s — Tableau :\n\n", n, strings.Join(tableLabels(u.table), ", "), u.sec.id())
			for _, l := range u.table {
				if l == "" {
					b.WriteString("\n")
				} else {
					b.WriteString("  " + l + "\n")
				}
			}
			b.WriteString("\n")
			continue
		}
		for _, s := range sentences(u.text) {
			kw := keywords(s)
			if len(kw) == 0 {
				continue
			}
			heading(u)
			n++
			fmt.Fprintf(&b, "- **E%d** · %s · §%s — %s\n", n, strings.Join(kw, ", "), u.sec.id(), s)
		}
	}
	if n == 0 {
		return "", 0
	}
	return "## " + TitreAnnexe + "\n" + b.String(), n
}
