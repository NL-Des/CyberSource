package textes

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Terme est un élément de requête, déjà normalisé par Fold. Un mot est
// cherché comme sous-chaîne (« tls » trouve « starttls ») ; une expression
// exacte (entre guillemets dans la requête, construite par Exacte) est
// cherchée en mots entiers (« "tls" » ne trouve ni « starttls » ni « tlsa »),
// en tolérant le pluriel en « s » de chaque mot.
type Terme struct {
	Texte string
	Exact bool
	motif *regexp.Regexp // expression exacte ; calculé par Exacte
}

// Exacte construit le terme exact d'une expression : chaque mot peut être
// suivi d'un « s » dans le texte, et un mot de la requête au pluriel est
// ramené au singulier (voir singulier).
func Exacte(expr string) Terme {
	e := strings.TrimSpace(Fold(expr))
	return Terme{Texte: e, Exact: true, motif: motif(e)}
}

// motif compile l'expression normalisée e : mots séparés par une espace
// (Fold a réduit les blancs), chacun suivi d'un « s » facultatif s'il finit
// par une lettre.
func motif(e string) *regexp.Regexp {
	var parts []string
	for _, w := range strings.Fields(e) {
		parts = append(parts, singulier(w))
	}
	return regexp.MustCompile(strings.Join(parts, " "))
}

// singulier renvoie le motif d'un mot. Un mot qui finit par une lettre
// accepte un « s » final. Un mot d'au moins quatre caractères en « s », mais
// pas en « ss », est d'abord ramené au singulier (« mots » → « mot »,
// « process » et « dns » restent entiers).
func singulier(w string) string {
	rs := []rune(w)
	n := len(rs)
	if !unicode.IsLetter(rs[n-1]) {
		return regexp.QuoteMeta(w)
	}
	if n >= 4 && rs[n-1] == 's' && rs[n-2] != 's' {
		w = string(rs[:n-1])
	}
	return regexp.QuoteMeta(w) + "s?"
}

// motEntier indique si s[i:i+n] n'est ni précédé ni suivi d'une lettre ou
// d'un chiffre.
func motEntier(s string, i, n int) bool {
	if r, _ := utf8.DecodeLastRuneInString(s[:i]); i > 0 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
		return false
	}
	if r, _ := utf8.DecodeRuneInString(s[i+n:]); i+n < len(s) && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
		return false
	}
	return true
}

// trouve renvoie le début et la fin (en octets) de la première occurrence
// en mots entiers de l'expression exacte dans s, à partir de off, ou -1, -1.
func (t Terme) trouve(s string, off int) (int, int) {
	re := t.motif
	if re == nil {
		re = motif(t.Texte)
	}
	for off <= len(s) {
		loc := re.FindStringIndex(s[off:])
		if loc == nil {
			break
		}
		i, j := off+loc[0], off+loc[1]
		if motEntier(s, i, j-i) {
			return i, j
		}
		_, n := utf8.DecodeRuneInString(s[i:])
		off = i + max(n, 1)
	}
	return -1, -1
}

// index renvoie la position (en octets) de la première occurrence du terme
// dans s, ou -1.
func (t Terme) index(s string) int {
	if !t.Exact {
		return strings.Index(s, t.Texte)
	}
	i, _ := t.trouve(s, 0)
	return i
}

// count compte les occurrences du terme dans s.
func (t Terme) count(s string) int {
	if !t.Exact {
		return strings.Count(s, t.Texte)
	}
	n := 0
	for off := 0; ; n++ {
		_, j := t.trouve(s, off)
		if j < 0 {
			return n
		}
		off = j
	}
}

// guillemets reconnus autour d'une expression exacte.
var guillemets = strings.NewReplacer("«", `"`, "»", `"`, "“", `"`, "”", `"`)

// Termes découpe une requête. Une expression entre guillemets ("…", « … »
// ou “…”) devient un terme exact (Exacte) ; un guillemet non
// fermé court jusqu'à la fin. Le reste est découpé en mots par Mots.
func Termes(q string) []Terme {
	var out []Terme
	parts := strings.Split(guillemets.Replace(q), `"`)
	for i, p := range parts {
		if i%2 == 1 {
			if strings.TrimSpace(p) != "" {
				out = append(out, Exacte(p))
			}
			continue
		}
		for _, m := range Mots(p) {
			out = append(out, Terme{Texte: m})
		}
	}
	return out
}

// Mots découpe un texte en mots normalisés par Fold. Un identifiant collé
// est séparé entre lettres et chiffres quand la partie lettres a au moins deux
// lettres (« rfc9325 » → « rfc », « 9325 ») ; « x509 » reste entier. Comme
// la recherche d'un mot se fait par sous-chaîne, la coupe ne fait qu'élargir.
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
