package textes

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Terme est un élément de requête, déjà normalisé par Fold. Un mot est
// cherché comme sous-chaîne (« tls » trouve « starttls ») ; une expression
// exacte (entre guillemets dans la requête, construite par Exacte) est
// cherchée en mots entiers (« "tls" » ne trouve ni « starttls » ni « tlsa »),
// en tolérant le pluriel en « s » de chaque mot.
//
// Un terme à Alternatives (groupe de synonymes, voir Synonymes) est présent
// si l'une de ses formes l'est ; ses occurrences sont la somme de celles des
// formes. Texte garde alors la forme écrite dans la requête.
type Terme struct {
	Texte        string
	Exact        bool
	Alternatives []Terme
	motif        *regexp.Regexp // expression exacte ; calculé par Exacte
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
	if len(t.Alternatives) > 0 {
		best := -1
		for _, a := range t.Alternatives {
			if i := a.index(s); i >= 0 && (best < 0 || i < best) {
				best = i
			}
		}
		return best
	}
	if !t.Exact {
		return strings.Index(s, t.Texte)
	}
	i, _ := t.trouve(s, 0)
	return i
}

// occurrences renvoie les positions (en octets) des n premières
// occurrences du terme dans s.
func (t Terme) occurrences(s string, n int) []int {
	if len(t.Alternatives) > 0 {
		var out []int
		for _, a := range t.Alternatives {
			out = append(out, a.occurrences(s, n)...)
		}
		slices.Sort(out)
		return out[:min(len(out), n)]
	}
	var out []int
	for off := 0; off <= len(s) && len(out) < n; {
		var i, j int
		if t.Exact {
			i, j = t.trouve(s, off)
		} else if k := strings.Index(s[off:], t.Texte); k >= 0 {
			i, j = off+k, off+k+len(t.Texte)
		} else {
			i = -1
		}
		if i < 0 {
			break
		}
		out = append(out, i)
		off = max(j, i+1)
	}
	return out
}

// count compte les occurrences du terme dans s.
func (t Terme) count(s string) int {
	if len(t.Alternatives) > 0 {
		n := 0
		for _, a := range t.Alternatives {
			n += a.count(s)
		}
		return n
	}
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

// motsVides : mots très fréquents en français, présents presque partout comme
// fragments (« de » dans « demande ») ; ils n'apportent rien à une recherche
// par mots seuls.
var motsVides = map[string]bool{
	"a": true, "au": true, "aux": true, "d": true, "de": true, "des": true, "du": true,
	"en": true, "et": true, "l": true, "la": true, "le": true, "les": true,
	"un": true, "une": true, "ou": true, "pour": true, "par": true, "sur": true,
}

// Requete est une requête analysée : les termes à chercher et ce qui a été
// retiré ou ajouté, à signaler à l'utilisateur.
type Requete struct {
	Termes []Terme
	// Ignores liste les mots vides retirés (mots seuls hors guillemets).
	Ignores []string
	// Synonymes liste les formes ajoutées (« mot de passe → password »).
	Synonymes []string
}

// Analyser découpe une requête (Termes). Si synonymes est vrai, les formes de
// la table Synonymes deviennent des groupes d'alternatives. Les mots vides
// qui ne sont pas entre guillemets sont ensuite retirés, tant qu'il reste au
// moins un autre terme.
func Analyser(q string, synonymes bool) Requete {
	var r Requete
	ts := Termes(q)
	if synonymes {
		ts, r.Synonymes = avecSynonymes(ts)
	}
	var garde []Terme
	for _, t := range ts {
		if !t.Exact && motsVides[t.Texte] {
			r.Ignores = append(r.Ignores, t.Texte)
			continue
		}
		garde = append(garde, t)
	}
	if len(garde) == 0 {
		return Requete{Termes: ts, Synonymes: r.Synonymes}
	}
	r.Termes = garde
	return r
}

// trouveDans indique si le terme est présent dans s (déjà normalisé).
func (t Terme) trouveDans(s string) bool { return t.index(s) >= 0 }
