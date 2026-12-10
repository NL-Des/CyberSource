package rfc

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"cybersource/tools/internal/textes"
)

// Result est le résultat d'une conversion.
type Result struct {
	Markdown  string
	Sections  int // titres du corps (hors annexe générée)
	Exigences int // éléments de l'annexe BCP 14
}

// Options de conversion.
type ConvertOptions struct {
	Meta       Meta
	ConvertiLe string       // AAAA-MM-JJ
	Entrees    map[int]bool // RFC qui ont une entrée dans la base
}

// pageSep remplace la séparation entre deux pages quand le texte ne se
// poursuit pas : une ligne vide « douce », qui ne coupe pas un bloc de code.
const pageSep = "\x00"

var (
	footerRe  = regexp.MustCompile(`^\S.*\[Page [0-9ivxlc]+\]\s*$`)
	headerRe  = regexp.MustCompile(`^RFC ?\d+\s.*\s((January|February|March|April|May|June|July|August|September|October|November|December) \d{4}|\d{4})\s*$`)
	numHeadRe = regexp.MustCompile(`^((?:\d+|[A-Z])(?:\.\d+)*)(\.?)\s+(\S.*)$`)
	appHeadRe = regexp.MustCompile(`^(Appendix|Annex) ([A-Z](?:\.\d+)*)(\.?)(?:\s+(\S.*))?$`)
	// Titre d'une section de références (« References », « Normative
	// References »…). Il commence par ce mot, pour ne pas prendre
	// « Key Server Preferences » ou « URI References » pour une bibliographie.
	// Le singulier n'est admis qu'avec son qualificatif (« Normative
	// Reference », RFC 4949), pas seul (« Reference Architecture »).
	refsTitleRe = regexp.MustCompile(`(?i)^((normative|informative|informational) references?|references)\b`)
	tocNumRe    = regexp.MustCompile(`^\s*((?:Appendix\s+)?(?:\d+|[A-Z])(?:\.\d+)*)\.?\s`)
	bulletRe    = regexp.MustCompile(`^(\s*)([*o\-+•])(\s+)\S`)
	orderedRe   = regexp.MustCompile(`^(\s*)(\d+[.)]|\(\d+\)|[a-z][.)]|\([a-z]\)|\([ivx]+\)|[ivx]+\.)(\s+)\S`)
	refRe       = regexp.MustCompile(`^(\s*)\[([^\]]+)\](\s+|$)`)
	frameRe     = regexp.MustCompile(`\+[-=+]{2,}|[-=]{2,}\+|-->|<--|\+-\+|^\s*\||\|\s*$`)
	abnfRe      = regexp.MustCompile(`^\s*[A-Za-z][A-Za-z0-9_-]*\s+=/?\s+\S`)
	codeEndRe   = regexp.MustCompile(`[{}]\s*$|^\s*[}\]]|/\*|\*/`)
	declRe      = regexp.MustCompile(`\}\s*[A-Za-z_][\w<>\[\].]*\s*;\s*$`)
	semiEndRe   = regexp.MustCompile(`;\s*(/\*.*\*/)?\s*$`)
	alignRe     = regexp.MustCompile(`\S {3,}\S`)
	captionRe   = regexp.MustCompile(`^(Figure|Table) \d+(:|\.|$)`)
	borderRe    = regexp.MustCompile(`^\s*\+([-=]+\+)+\s*$`)
	refRFCRe    = regexp.MustCompile(`^RFC ?0*(\d+)$`)
	spacesRe    = regexp.MustCompile(`\s+`)
	terminalRe  = regexp.MustCompile(`[.:?!]["')\]]*$`)
	leadNumRe   = regexp.MustCompile(`^(\d+)([.)]) `)
	digitsRe    = regexp.MustCompile(`^\(?(\d+)[.)]?\)?$`)
)

// Sections supprimées (titre non numéroté, en minuscules).
// addressTitle reconnaît les adresses des auteurs ou des éditeurs, retirées
// même quand la section est numérotée (« 10. Authors' Addresses ») : ce sont
// des données personnelles.
func addressTitle(name string) bool {
	return addressRe.MatchString(strings.TrimSpace(name))
}

// personalTitle reconnaît les sections qui nomment des personnes
// (remerciements, contributeurs, présidents du groupe de travail) : elles
// sont retirées, numérotées ou non. Le titre doit correspondre exactement,
// pour garder les sections de protocole (« Generating Acknowledgments »).
func personalTitle(name string) bool {
	return personalRe.MatchString(strings.TrimSpace(name))
}

var personalRe = regexp.MustCompile(`(?i)^(acknowledge?ments?|contributors?( and acknowledge?ments?)?|contributing authors|working group|authors?|editors?|(iab|iesg) members at the time of .*)$`)

// firstText renvoie la première ligne non vide d'une section, sans espaces :
// certaines annexes n'ont pas de titre (« Appendix A. » puis « IAB Members
// at the time of this writing »).
func firstText(lines []string) string {
	for _, l := range lines {
		if !blank(l) {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

// Auteurs d'une référence : ce qui précède le titre entre guillemets, quand
// il contient une initiale (« Bradner, S., », « P. Mockapetris, »). Un
// organisme (« IANA, », « National Institute of Standards… ») est gardé.
var initialRe = regexp.MustCompile(`(^|[\s,(])[A-Z]\.|\bet al\.|\bEd\.`)

// stripAuthors retire les noms des auteurs en tête d'une référence.
// Les auteurs des documents suivants d'une référence de série (BCP, STD)
// sont retirés de la même façon.
func stripAuthors(ref string) string {
	if i := strings.Index(ref, `"`); i > 0 && initialRe.MatchString(ref[:i]) {
		ref = ref[i:]
	} else {
		ref = refAuthorsRe.ReplaceAllString(ref, "")
	}
	return innerAuthorsRe.ReplaceAllString(ref, `$1 "`)
}

var addressRe = regexp.MustCompile(`(?i)^(authors?|editors?)'?s?'? address(es)?$`)

var removed = map[string]bool{
	"status of this memo":      true,
	"copyright notice":         true,
	"table of contents":        true,
	"authors' addresses":       true,
	"author's address":         true,
	"authors' address":         true,
	"author's addresses":       true,
	"editors' addresses":       true,
	"editor's address":         true,
	"editors' address":         true,
	"index":                    true,
	"full copyright statement": true,
	"intellectual property":    true,
}

// Titres non numérotés reconnus en colonne 0 dans les RFC sans
// indentation de base (anciennes RFC).
var knownTitles = map[string]bool{
	"abstract": true, "acknowledgments": true, "acknowledgements": true,
	"acknowledgment": true, "acknowledgement": true, "contributors": true,
}

func indent(s string) int { return len(s) - len(strings.TrimLeft(s, " ")) }

func blank(s string) bool { return strings.TrimSpace(s) == "" || s == pageSep }

// normalize : fins de ligne, tabulations, apostrophes, espaces finales.
func normalize(src string) []string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.NewReplacer("’", "'", "ʼ", "'", "\t", "        ").Replace(src)
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return lines
}

// baseIndent est l'indentation des paragraphes. On compte les lignes de
// prose (longues, faites de mots, sans guillemets ni signes de code), pour
// ne pas retenir celle d'un long tableau ou d'un vidage hexadécimal, et on
// prend la plus petite indentation fréquente : dans un glossaire, le terme
// est au niveau du paragraphe et sa définition plus indentée. Sans ligne de
// prose, on prend l'indentation la plus fréquente.
func baseIndent(lines []string) int {
	count, prose := map[int]int{}, map[int]int{}
	for _, l := range lines {
		if blank(l) || strings.Contains(l, "\f") || footerRe.MatchString(l) || headerRe.MatchString(l) {
			continue
		}
		count[indent(l)]++
		if proseLine(l) {
			prose[indent(l)]++
		}
	}
	if len(prose) > 0 {
		top := 0
		for _, v := range prose {
			top = max(top, v)
		}
		best := -1
		for k, v := range prose {
			if v*4 >= top && (best < 0 || k < best) {
				best = k
			}
		}
		// Un glossaire (RFC 4949) a plus de lignes de définition, indentées,
		// que de prose au niveau du paragraphe : l'Abstract donne alors le
		// bon niveau.
		if a := abstractIndent(lines); a > 0 && a < best && prose[a] > 0 {
			return a
		}
		return best
	}
	best, n := 0, -1
	for k, v := range count {
		if v > n || v == n && k < best {
			best, n = k, v
		}
	}
	return best
}

// abstractIndent renvoie l'indentation de la première ligne qui suit le
// titre « Abstract » en colonne 0, ou -1.
func abstractIndent(lines []string) int {
	for i, l := range lines {
		if strings.TrimSpace(l) != "Abstract" || indent(l) > 0 {
			continue
		}
		for _, n := range lines[i+1:] {
			if !blank(n) {
				return indent(n)
			}
		}
	}
	return -1
}

var (
	proseWordRe   = regexp.MustCompile(`^[A-Za-z][a-z]+[,.;:)]?$`)
	proseRejectRe = regexp.MustCompile(`[|+]-|--|[{};="]`)
)

// proseLine : ligne d'au moins 40 caractères et 6 mots, dont 60 % de mots
// alphabétiques.
func proseLine(l string) bool {
	t := strings.TrimSpace(l)
	w := strings.Fields(t)
	if len(t) < 40 || len(w) < 6 || proseRejectRe.MatchString(t) {
		return false
	}
	words := 0
	for _, x := range w {
		if proseWordRe.MatchString(x) {
			words++
		}
	}
	return words*10 >= len(w)*6
}

// codeLine : ligne qui ressemble à une figure ou à du code.
func codeLine(l string) bool {
	return frameRe.MatchString(l) || strings.Contains(l, "::=") || strings.HasPrefix(strings.TrimSpace(l), "--")
}

// depaginate retire en-têtes, pieds de page et sauts de page. Un paragraphe
// coupé par un saut de page est recollé.
func depaginate(lines []string, base int) []string {
	var pages [][]string
	cur := []string{}
	for _, l := range lines {
		if strings.Contains(l, "\f") {
			parts := strings.Split(l, "\f")
			cur = append(cur, parts[0])
			for _, p := range parts[1:] {
				pages = append(pages, cur)
				cur = []string{p}
			}
			continue
		}
		cur = append(cur, l)
	}
	pages = append(pages, cur)

	trim := func(p []string) []string {
		for len(p) > 0 && blank(p[0]) {
			p = p[1:]
		}
		for len(p) > 0 && blank(p[len(p)-1]) {
			p = p[:len(p)-1]
		}
		return p
	}
	var out []string
	for i, p := range pages {
		p = trim(p)
		if i > 0 && len(p) > 0 && headerRe.MatchString(p[0]) {
			p = trim(p[1:])
		}
		if len(p) > 0 && footerRe.MatchString(p[len(p)-1]) {
			p = trim(p[:len(p)-1])
		}
		if len(p) == 0 {
			continue
		}
		if len(out) > 0 {
			l1, l2 := out[len(out)-1], p[0]
			if !continues(l1, l2, base) {
				out = append(out, pageSep)
			}
		}
		out = append(out, p...)
	}
	return out
}

// continues indique si la première ligne d'une page poursuit le paragraphe
// de la dernière ligne de la page précédente.
func continues(l1, l2 string, base int) bool {
	// Bloc ouvert en bas de page (« func f() { ») : il continue.
	if strings.HasSuffix(strings.TrimSpace(l1), "{") {
		return true
	}
	if codeLine(l1) || codeLine(l2) || codeEndRe.MatchString(l1) || codeEndRe.MatchString(l2) || indent(l2) == 0 && base > 0 {
		return false
	}
	if abnfRe.MatchString(l2) && indent(l2) > textIndent(l1) {
		return false
	}
	if bulletRe.MatchString(l2) || orderedRe.MatchString(l2) || refRe.MatchString(l2) {
		return false
	}
	t := strings.TrimSpace(l2)
	if base == 0 && numHeadRe.MatchString(l2) {
		return false
	}
	lower := t != "" && t[0] >= 'a' && t[0] <= 'z'
	// Une ligne moins indentée que le texte de la précédente (texte d'une
	// puce, ou paragraphe) commence un nouveau paragraphe.
	if !lower && indent(l2) < textIndent(l1) {
		return false
	}
	return lower || !terminalRe.MatchString(strings.TrimSpace(l1))
}

// textIndent renvoie la colonne du texte d'une ligne : après la puce ou le
// numéro pour un élément de liste, sinon son indentation.
func textIndent(l string) int {
	for _, re := range []*regexp.Regexp{bulletRe, orderedRe} {
		if m := re.FindStringSubmatch(l); m != nil {
			return len(m[1]) + len(m[2]) + len(m[3])
		}
	}
	return indent(l)
}

// stripHeader retire le bloc d'en-tête (auteurs, catégorie) et le titre
// centré : on saute jusqu'à la première ligne vide, puis jusqu'à la
// première ligne en colonne 0.
func stripHeader(lines []string) []string {
	i := 0
	for i < len(lines) && blank(lines[i]) {
		i++
	}
	for i < len(lines) && !blank(lines[i]) {
		i++
	}
	for i < len(lines) && (blank(lines[i]) || indent(lines[i]) > 0) {
		i++
	}
	return lines[i:]
}

// toc résume la table des matières : numéros et titres non numérotés.
type toc struct {
	nums   map[string]bool // « 3.1 », « A.2 », « Appendix A »
	titles map[string]bool // titres non numérotés, en minuscules
}

func (t toc) present() bool { return len(t.nums)+len(t.titles) > 0 }

var tocTailRe = regexp.MustCompile(`[\s.]*\d*$`)

// extractTOC retire la table des matières et renvoie son contenu.
func extractTOC(lines []string) ([]string, toc) {
	t := toc{nums: map[string]bool{}, titles: map[string]bool{}}
	for i, l := range lines {
		if !strings.EqualFold(strings.TrimSpace(l), "Table of Contents") {
			continue
		}
		j := i + 1
		for j < len(lines) && (blank(lines[j]) || indent(lines[j]) > 0) {
			if m := tocNumRe.FindStringSubmatch(lines[j]); m != nil {
				t.nums[strings.Join(strings.Fields(m[1]), " ")] = true
			} else if title := tocTailRe.ReplaceAllString(strings.TrimSpace(lines[j]), ""); title != "" {
				t.titles[strings.ToLower(spacesRe.ReplaceAllString(title, " "))] = true
			}
			j++
		}
		out := append(append([]string{}, lines[:i]...), lines[j:]...)
		return out, t
	}
	return lines, t
}

// heading décrit un titre de section.
type heading struct {
	level int
	num   string // « 3.1.1 », « A », « A.1 » ; vide si non numéroté
	title string // titre affiché, ponctuation conservée
	name  string // titre sans numéro
}

// id renvoie l'identifiant de section utilisé par l'annexe (§3.1.1).
func (h heading) id() string {
	if h.num != "" {
		return h.num
	}
	return h.name
}

// parseHeading reconnaît un titre en colonne 0. Quand la RFC a une table
// des matières, un titre doit y figurer (ou être une sous-section d'un
// numéro qui y figure) : les modules ASN.1 ou les tableaux en colonne 0 ne
// sont pas pris pour des titres.
func parseHeading(l string, base int, t toc, nextBlank bool) (heading, bool) {
	if blank(l) || indent(l) > 0 {
		return heading{}, false
	}
	s := spacesRe.ReplaceAllString(strings.TrimSpace(l), " ")
	short := len(s) < 80 && !codeLine(s)
	titleLike := short && !strings.ContainsAny(s, "{}=")
	// Un numéro présent tel quel dans la table des matières suffit, même si
	// le titre contient « = » ou des accolades (« A.1. p = 1 mod 4 »).
	inTOC := func(num string) bool { return short && t.present() && t.nums[num] }
	if m := appHeadRe.FindStringSubmatch(s); m != nil && (titleLike || inTOC("Appendix "+m[2]) || inTOC(m[2])) {
		listed := t.nums["Appendix "+m[2]] || t.nums[m[2]]
		// Sans table des matières, un titre d'annexe doit avoir un texte.
		if listed || !t.present() && m[4] != "" {
			level := min(strings.Count(m[2], ".")+2, 6)
			return heading{level: level, num: m[2], title: s, name: m[4]}, true
		}
	}
	if m := numHeadRe.FindStringSubmatch(s); m != nil && (titleLike || inTOC(m[1])) {
		num := m[1]
		single := !strings.Contains(num, ".")
		letter := num[0] >= 'A' && num[0] <= 'Z'
		var ok bool
		switch {
		case letter && single && m[2] == "":
			ok = false // « A  texte » : terme d'un tableau, pas un titre
		case t.present():
			ok = t.nums[num]
			if !ok && !single {
				ok = titleLike && t.nums[num[:strings.LastIndex(num, ".")]] && !strings.HasSuffix(s, ".")
			}
		default:
			ok = titleLike && (base > 0 || !strings.HasSuffix(s, ".")) && nextBlank
		}
		if ok {
			level := min(strings.Count(num, ".")+2, 6)
			return heading{level: level, num: num, title: s, name: m[3]}, true
		}
	}
	low := strings.ToLower(s)
	if knownTitles[low] || removed[low] || t.titles[low] || !t.present() && base > 0 && titleLike && nextBlank {
		return heading{level: 2, title: s, name: s}, true
	}
	return heading{}, false
}

// section du corps : son titre et ses lignes.
type section struct {
	h     heading
	lines []string
}

func splitSections(lines []string, base int, t toc) []section {
	var out []section
	var cur *section
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		prevBlank := i == 0 || blank(lines[i-1])
		nextBlank := i+1 == len(lines) || blank(lines[i+1]) || indent(lines[i+1]) > 0
		if h, ok := parseHeading(l, base, t, nextBlank); ok && prevBlank {
			// Titre sur plusieurs lignes : suite indentée sans ligne vide.
			for base > 0 && i+1 < len(lines) && !blank(lines[i+1]) && indent(lines[i+1]) > 0 {
				i++
				more := strings.TrimSpace(lines[i])
				h.title += " " + more
				h.name += " " + more
			}
			out = append(out, section{h: h})
			cur = &out[len(out)-1]
			continue
		}
		if cur == nil {
			out = append(out, section{h: heading{level: 0}})
			cur = &out[len(out)-1]
		}
		cur.lines = append(cur.lines, l)
	}
	return out
}

// group est un bloc de lignes non vides consécutives.
type group struct {
	lines []string
	soft  bool // séparé du groupe précédent par un saut de page seulement
}

func groups(lines []string) []group {
	var out []group
	var cur []string
	soft, onlyPage := false, true
	flush := func() {
		if len(cur) > 0 {
			out = append(out, group{lines: cur, soft: soft})
			cur = nil
		}
	}
	sepSeen := false
	for _, l := range lines {
		if blank(l) {
			if !sepSeen {
				flush()
				sepSeen, onlyPage = true, true
			}
			if l != pageSep {
				onlyPage = false
			}
			continue
		}
		if sepSeen {
			soft = onlyPage
			sepSeen = false
		}
		cur = append(cur, l)
	}
	flush()
	return out
}

func minIndent(lines []string) int {
	m := -1
	for _, l := range lines {
		if blank(l) {
			continue
		}
		if i := indent(l); m < 0 || i < m {
			m = i
		}
	}
	return max(m, 0)
}

// joinLines recolle les lignes d'un paragraphe : une espace entre deux
// lignes, sauf après « - » ou « / » en fin de ligne.
func joinLines(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if i > 0 {
			prev := strings.TrimSpace(lines[i-1])
			if !(strings.HasSuffix(prev, "/") || strings.HasSuffix(prev, "-") && !strings.HasSuffix(prev, " -") && !strings.HasSuffix(prev, "--")) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(t)
	}
	return spacesRe.ReplaceAllString(b.String(), " ")
}

// escapeStart évite qu'un paragraphe soit lu comme un titre, une citation
// ou une liste Markdown.
func escapeStart(s string) string {
	switch {
	case strings.HasPrefix(s, "#"), strings.HasPrefix(s, ">"),
		strings.HasPrefix(s, "- "), strings.HasPrefix(s, "+ "), strings.HasPrefix(s, "* "):
		return `\` + s
	}
	if m := leadNumRe.FindStringSubmatchIndex(s); m != nil {
		return s[:m[3]] + `\` + s[m[3]:]
	}
	return s
}

// unit est un passage de prose rattaché à une section, pour l'annexe.
type unit struct {
	sec   heading
	text  string
	table []string // tableau recopié tel quel dans l'annexe (Markdown ou bloc de code)
}

type converter struct {
	opts  ConvertOptions
	units []unit
	sec   heading
	refs  bool   // section de références
	subs  int    // titres ajoutés dans le corps des sections (glossaire)
	last  string // dernier paragraphe de prose (« NEW: » annonce un texte normatif)
}

func (c *converter) prose(text string) {
	c.last = text
	if !c.refs {
		c.units = append(c.units, unit{sec: c.sec, text: text})
	}
}

// newTextRe : paragraphe qui annonce le nouveau texte d'une RFC mise à jour
// (« NEW: »). La citation qui suit est normative, contrairement à « OLD: ».
var newTextRe = regexp.MustCompile(`^(?i:new)( text)?:?$`)

// quoted ajoute à l'annexe une citation annoncée par « NEW: ».
func (c *converter) quoted(q string) {
	if !c.refs && newTextRe.MatchString(strings.TrimSpace(c.last)) {
		c.units = append(c.units, unit{sec: c.sec, text: strings.TrimPrefix(q, "> ")})
	}
	c.last = ""
}

// tableau ajoute à l'annexe un tableau qui contient des mots-clés BCP 14.
func (c *converter) tableau(lines []string, kw func([]string) bool) {
	c.last = ""
	if !c.refs && kw(lines) {
		c.units = append(c.units, unit{sec: c.sec, table: lines})
	}
}

// strongCode : figure, ASN.1, ABNF ou code indiscutable.
func strongCode(g group, base int) bool {
	// Les « ; » de fin de ligne ne comptent que dans une structure (accolade
	// ou commentaire) : une liste de définitions en finit aussi par « ; ».
	braces := false
	for _, l := range g.lines {
		if indent(l) > base && codeEndRe.MatchString(l) {
			braces = true
		}
	}
	n := 0
	for _, l := range g.lines {
		if codeLine(l) {
			return true
		}
		if indent(l) > base && (abnfRe.MatchString(l) || codeEndRe.MatchString(l) || declRe.MatchString(l) || braces && semiEndRe.MatchString(l)) {
			n++
		}
	}
	return n > 0 && n*3 >= len(g.lines) || abnfGroup(g.lines) || braceGroup(g.lines) || cLikeGroup(g.lines)
}

var cLikeRe = regexp.MustCompile(`[;{}]\s*$|^\s*(/\*|\*/|\*(\s|$)|//)`)

// cLikeGroup reconnaît du code de style C au niveau du paragraphe : au
// moins deux lignes, dont les deux tiers finissent par « ; », « { » ou « } »
// ou sont des commentaires. Une liste à puces n'en est pas.
func cLikeGroup(lines []string) bool {
	if len(lines) < 2 || bulletRe.MatchString(lines[0]) || orderedRe.MatchString(lines[0]) {
		return false
	}
	n := 0
	for _, l := range lines {
		if cLikeRe.MatchString(l) {
			n++
		}
	}
	return n*3 >= len(lines)*2
}

// braceGroup reconnaît un bloc de code au niveau du paragraphe : une ligne
// finit par « { » et les accolades du groupe s'équilibrent.
func braceGroup(lines []string) bool {
	if len(lines) < 2 {
		return false
	}
	opens, closes, ends := 0, 0, false
	for _, l := range lines {
		opens += strings.Count(l, "{")
		closes += strings.Count(l, "}")
		if strings.HasSuffix(strings.TrimSpace(l), "{") {
			ends = true
		}
	}
	return ends && opens == closes
}

// abnfGroup reconnaît des règles ABNF écrites au niveau du paragraphe :
// la première ligne est une règle, et chaque ligne est une règle, une
// continuation plus indentée que la première ou un commentaire « ; ».
func abnfGroup(lines []string) bool {
	if len(lines) == 0 || !abnfRe.MatchString(lines[0]) {
		return false
	}
	first := indent(lines[0])
	for _, l := range lines[1:] {
		t := strings.TrimSpace(l)
		if t == "" || l == pageSep || abnfRe.MatchString(l) && indent(l) == first ||
			indent(l) > first || strings.HasPrefix(t, ";") {
			continue
		}
		return false
	}
	return true
}

// weakCode : bloc plus indenté que le texte, aligné en colonnes ou fait de
// lignes courtes (exemples, messages).
func weakCode(g group, base int) bool {
	if minIndent(g.lines) < base {
		return true // colonne 0 dans une RFC indentée : module ASN.1, tableau
	}
	if minIndent(g.lines) == base {
		return false
	}
	aligned := 0
	for _, l := range g.lines {
		if alignRe.MatchString(strings.TrimSpace(l)) {
			aligned++
		}
	}
	if aligned*2 >= len(g.lines) {
		return true
	}
	if len(g.lines) < 2 {
		return false
	}
	for _, l := range g.lines[:len(g.lines)-1] {
		if len(strings.TrimSpace(l)) >= 45 {
			return false
		}
	}
	return true
}

// definition : « TERME   texte » avec une suite alignée sur le texte.
// Renvoie le terme et la colonne du texte.
var defRe = regexp.MustCompile(`^(\s*)(\S+(?: \S+)?)( {2,})(\S.*)$`)

func definition(g group) (term string, col int, ok bool) {
	first := g.lines[0]
	ind := indent(first)
	if len(g.lines) > 1 {
		// Indentation suspendue : toutes les lignes suivantes commencent à la
		// même colonne, qui est aussi le début d'un mot de la première ligne.
		col = indent(g.lines[1])
		for _, l := range g.lines[2:] {
			if indent(l) != col {
				return "", 0, false
			}
		}
		if col <= ind || col-ind > 26 || col >= len(first) || first[col-1] != ' ' || first[col] == ' ' {
			return "", 0, false
		}
		term = strings.TrimSpace(first[ind:col])
		if len(strings.Fields(term)) > 3 || strings.HasSuffix(term, ".") || strings.HasSuffix(term, ",") {
			return "", 0, false
		}
		return term, col, true
	}
	m := defRe.FindStringSubmatch(first)
	if m == nil || strings.HasSuffix(m[2], ".") || strings.HasSuffix(m[2], ",") || len(m[2]) > 24 || len(m[3]) < 3 {
		return "", 0, false
	}
	return m[2], len(m[1]) + len(m[2]) + len(m[3]), true
}

// markerLine : ligne qui commence un élément de liste, avec l'espacement
// des RFC (deux espaces après « o », un numéro ou une lettre).
func markerLine(l string) bool {
	if m := bulletRe.FindStringSubmatch(l); m != nil {
		return m[2] != "o" && m[2] != "+" || len(m[3]) >= 2
	}
	m := orderedRe.FindStringSubmatch(l)
	return m != nil && len(m[3]) >= 2
}

// splitItems découpe les listes « serrées » (éléments sans ligne vide entre
// eux) en un groupe par élément. Une liste qui suit directement une ligne
// terminée par « : » est découpée de la même façon.
func splitItems(gs []group, base int) []group {
	var out []group
	for _, g := range gs {
		if strongCode(g, base) {
			out = append(out, g)
			continue
		}
		start, tight := 0, markerLine(g.lines[0])
		shape := markerShape(g.lines[0])
		for k := 1; k < len(g.lines); k++ {
			// Marqueur à un seul espace (« b. Texte », « (2) Texte ») : un
			// nouvel élément s'il a la forme et l'indentation du premier.
			if shape != "" && markerShape(g.lines[k]) == shape && indent(g.lines[k]) == indent(g.lines[0]) {
				out = append(out, group{lines: g.lines[start:k], soft: start == 0 && g.soft})
				start = k
				continue
			}
			if !markerLine(g.lines[k]) {
				continue
			}
			if tight || strings.HasSuffix(strings.TrimSpace(g.lines[k-1]), ":") {
				out = append(out, group{lines: g.lines[start:k], soft: start == 0 && g.soft})
				start, tight = k, true
			}
		}
		out = append(out, group{lines: g.lines[start:], soft: start == 0 && g.soft})
	}
	return out
}

var (
	shapeRe = regexp.MustCompile(`[0-9]+|[a-z]`)
	// Sous-numéro (« 2.1  texte ») : pas la suite du paragraphe précédent.
	subNumRe = regexp.MustCompile(`^\s*\d+(\.\d+)+\.?\s`)
)

// markerShape renvoie la forme du marqueur d'une liste numérotée
// (« 9. », « a. », « (9) »…), ou "" si la ligne n'en commence pas une.
func markerShape(l string) string {
	if m := bulletRe.FindStringSubmatch(l); m != nil {
		return m[2]
	}
	m := orderedRe.FindStringSubmatch(l)
	if m == nil {
		return ""
	}
	return shapeRe.ReplaceAllStringFunc(m[2], func(s string) string {
		if s[0] >= '0' && s[0] <= '9' {
			return "9"
		}
		return "a"
	})
}

// quote convertit une citation v3 (lignes qui commencent par « | ») en
// citation Markdown.
func quote(g group) (string, bool) {
	var body []string
	for _, l := range g.lines {
		t := strings.TrimSpace(l)
		if !strings.HasPrefix(t, "|") || strings.HasSuffix(t, "|") && len(t) > 1 || strings.Contains(t, "+-") {
			return "", false
		}
		body = append(body, strings.TrimPrefix(t, "|"))
	}
	return "> " + joinLines(body), true
}

// table convertit un tableau v3 (+===+) en tableau Markdown.
func table(g group) ([]string, bool) {
	if !borderRe.MatchString(g.lines[0]) || !borderRe.MatchString(g.lines[len(g.lines)-1]) {
		return nil, false
	}
	// Un tableau v3 a une bordure d'en-tête « +===+ » ; sans elle, c'est un
	// schéma en boîtes, gardé en bloc de code.
	hasHeader := false
	for _, l := range g.lines {
		if borderRe.MatchString(l) && strings.Contains(l, "=") {
			hasHeader = true
		}
	}
	if !hasHeader {
		return nil, false
	}
	first := g.lines[0]
	var cols []int
	for i, r := range first {
		if r == '+' {
			cols = append(cols, i)
		}
	}
	if len(cols) < 2 {
		return nil, false
	}
	var rows [][]string
	var header int // nombre de lignes d'en-tête
	var cur []string
	for i, l := range g.lines {
		if borderRe.MatchString(l) {
			if cur != nil {
				rows = append(rows, cur)
				cur = nil
			}
			if i > 0 && strings.Contains(l, "=") && header == 0 {
				header = len(rows)
			}
			continue
		}
		if len(l) <= cols[len(cols)-1] {
			l += strings.Repeat(" ", cols[len(cols)-1]-len(l)+1)
		}
		for _, c := range cols {
			if l[c] != '|' {
				return nil, false
			}
		}
		if cur == nil {
			cur = make([]string, len(cols)-1)
		}
		for k := 0; k+1 < len(cols); k++ {
			cell := strings.TrimSpace(l[cols[k]+1 : cols[k+1]])
			if cell != "" {
				if cur[k] != "" && !strings.HasSuffix(cur[k], "-") && !strings.HasSuffix(cur[k], "/") {
					cur[k] += " "
				}
				cur[k] += cell
			}
		}
	}
	if len(rows) == 0 {
		return nil, false
	}
	if header == 0 {
		header = 1
	}
	line := func(r []string) string {
		cells := make([]string, len(r))
		for i, c := range r {
			cells[i] = strings.ReplaceAll(c, "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |"
	}
	var out []string
	out = append(out, line(rows[0]))
	sep := make([]string, len(cols)-1)
	for i := range sep {
		sep[i] = "---"
	}
	out = append(out, "| "+strings.Join(sep, " | ")+" |")
	for _, r := range rows[1:] {
		out = append(out, line(r))
	}
	return out, true
}

var (
	glossTermRe = regexp.MustCompile(`^\$ (\S.*)$`)
	// Début d'une définition : type (I), (N), (O) ou (D), éventuellement
	// numéroté (« 1. (I) », « 1a. (I) »), ou renvoi « See: ».
	glossBodyRe   = regexp.MustCompile(`^(\d+[a-z]?\. )?\([INOD]\)|^See:`)
	glossInlineRe = regexp.MustCompile(`^(.+?):  +(\S.*)$`) // « Attacker:  An entity… »
)

// glossEntry reconnaît une entrée de glossaire : une ou plusieurs lignes
// « $ terme » (synonymes) au niveau base, puis la définition, plus indentée,
// sur les lignes suivantes, dans les groupes suivants (next est la première
// ligne du groupe suivant plus indenté) ou sur la même ligne. Renvoie les
// termes et les lignes de définition du groupe.
func glossEntry(g group, base int, next string) (terms, rest []string, ok bool) {
	k := 0
	for k < len(g.lines) && indent(g.lines[k]) == base {
		m := glossTermRe.FindStringSubmatch(strings.TrimSpace(g.lines[k]))
		if m == nil {
			return nil, nil, false
		}
		terms = append(terms, m[1])
		k++
	}
	if len(terms) == 0 || len(terms[len(terms)-1]) > 80 {
		return nil, nil, false
	}
	rest = g.lines[k:]
	col := base + 3
	if len(rest) > 0 {
		col = indent(rest[0])
	}
	// Définition sur la ligne du terme : « Terme:  texte » ou « terme See: … ».
	last := terms[len(terms)-1]
	inline := ""
	if m := glossInlineRe.FindStringSubmatch(last); m != nil {
		terms[len(terms)-1], inline = m[1], m[2]
	} else if j := strings.Index(last, " See: "); j > 0 {
		terms[len(terms)-1], inline = last[:j], last[j+1:]
	}
	if inline != "" {
		rest = append([]string{strings.Repeat(" ", col) + inline}, rest...)
	}
	switch {
	case inline != "":
	case len(rest) > 0:
		if !glossBodyRe.MatchString(strings.TrimSpace(rest[0])) {
			return nil, nil, false
		}
	case next != "" && glossBodyRe.MatchString(strings.TrimSpace(next)):
	default:
		return nil, nil, false
	}
	for _, l := range rest {
		if indent(l) <= base {
			return nil, nil, false
		}
	}
	return terms, rest, true
}

// refTypoRe : étiquette de référence sans crochet ouvrant (« KERBEROS]  »,
// RFC 3552).
var (
	refTypoRe   = regexp.MustCompile(`^(\s*)([A-Z][A-Za-z0-9.-]*)\](\s+)`)
	refSeriesRe = regexp.MustCompile(`^(BCP|STD) ?\d+$`)
	refCitedRe  = regexp.MustCompile(`\bRFC ?0*(\d+)\b`)
)

// splitRefs sépare les références écrites sans ligne vide entre elles : une
// ligne « [TAG] » à l'indentation de la première commence une référence.
func splitRefs(gs []group) []group {
	var out []group
	for _, g := range gs {
		start := 0
		for k := 1; k < len(g.lines); k++ {
			if refRe.MatchString(g.lines[k]) && indent(g.lines[k]) == indent(g.lines[0]) && refRe.MatchString(g.lines[0]) {
				out = append(out, group{lines: g.lines[start:k], soft: start == 0 && g.soft})
				start = k
			}
		}
		out = append(out, group{lines: g.lines[start:], soft: start == 0 && g.soft})
	}
	return out
}

// refLinks renvoie le renvoi vers les entrées de la base : la RFC de
// l'étiquette (« [RFC2119] »), ou chaque RFC de la base citée dans une
// référence de série (« [BCP195] » : RFC 8996 et RFC 9325).
func (c *converter) refLinks(tag, text string) string {
	link := func(n int) string { return fmt.Sprintf("[RFC %d](../10-referentiels/rfc-%d.md)", n, n) }
	if r := refRFCRe.FindStringSubmatch(tag); r != nil {
		if n, _ := strconv.Atoi(r[1]); c.opts.Entrees[n] {
			return " Entrée de la base : " + link(n) + "."
		}
		return ""
	}
	if !refSeriesRe.MatchString(tag) {
		return ""
	}
	var links []string
	seen := map[int]bool{}
	for _, r := range refCitedRe.FindAllStringSubmatch(text, -1) {
		if n, _ := strconv.Atoi(r[1]); c.opts.Entrees[n] && !seen[n] {
			seen[n] = true
			links = append(links, link(n))
		}
	}
	switch len(links) {
	case 0:
		return ""
	case 1:
		return " Entrée de la base : " + links[0] + "."
	}
	return " Entrées de la base : " + strings.Join(links, ", ") + "."
}

func fence(lines []string) []string {
	d := minIndent(lines)
	out := []string{"```"}
	for _, l := range lines {
		if blank(l) {
			out = append(out, "")
			continue
		}
		out = append(out, l[d:])
	}
	return append(out, "```")
}

// blocks convertit une suite de groupes dont le texte est à l'indentation
// base. Les éléments de liste reprennent les groupes plus indentés qui les
// suivent.
func (c *converter) blocks(gs []group, base int) []string {
	gs = splitItems(gs, base)
	if c.refs {
		gs = splitRefs(gs)
	}
	var out []string
	add := func(lines ...string) {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, lines...)
	}
	for i := 0; i < len(gs); i++ {
		g := gs[i]
		first := g.lines[0]
		ind := indent(first)

		// children renvoie les groupes suivants plus indentés que ind.
		children := func() []group {
			j := i + 1
			for j < len(gs) && indent(gs[j].lines[0]) > ind {
				j++
			}
			ch := gs[i+1 : j]
			i = j - 1
			return ch
		}
		// item écrit un élément de liste : marqueur, puis contenu indenté.
		item := func(marker string, col int, lead string) {
			body := append([]string{}, g.lines...)
			body[0] = strings.Repeat(" ", col) + strings.TrimSpace(first[col:])
			// Suite revenue à la colonne du marqueur (« 2. (O) … » de la
			// RFC 4949) : c'est le même paragraphe, pas du code.
			for k := 1; k < len(body); k++ {
				if t := indent(body[k]); t == ind && !markerLine(body[k]) && !subNumRe.MatchString(body[k]) {
					body[k] = strings.Repeat(" ", col) + strings.TrimSpace(body[k])
				}
			}
			sub := append([]group{{lines: body}}, children()...)
			inner := c.blocks(sub, col)
			if lead != "" && len(inner) > 0 {
				inner[0] = lead + inner[0]
			}
			pad := strings.Repeat(" ", len(marker))
			for k, l := range inner {
				switch {
				case k == 0:
					inner[k] = marker + l
				case l != "":
					inner[k] = pad + l
				}
			}
			add(inner...)
		}

		// Références : « [TAG]  texte ».
		if c.refs {
			m := refRe.FindStringSubmatch(first)
			tag := ""
			if m != nil {
				tag = "[" + m[2] + "]"
			} else if m = refTypoRe.FindStringSubmatch(first); m != nil {
				tag = m[2] + "]" // crochet ouvrant manquant dans la RFC, gardé tel quel
			}
			if m != nil {
				lines := append([]string{first[len(m[0]):]}, g.lines[1:]...)
				for _, ch := range children() {
					lines = append(lines, ch.lines...)
				}
				text := "- " + tag + " " + stripAuthors(strings.TrimSpace(joinLines(lines)))
				text = strings.TrimRight(text, " ")
				add(text + c.refLinks(m[2], text))
				continue
			}
		}
		if q, ok := quote(g); ok {
			c.quoted(q)
			add(q)
			continue
		}
		if t, ok := table(g); ok {
			c.tableau(t, tableKeywords)
			add(t...)
			continue
		}
		if len(g.lines) == 1 && captionRe.MatchString(strings.TrimSpace(first)) && ind > base {
			add("*" + strings.TrimSpace(first) + "*")
			continue
		}
		if strongCode(g, base) || (!bulletRe.MatchString(first) && !orderedRe.MatchString(first) && func() bool { _, _, ok := definition(g); return !ok }() && weakCode(g, base)) {
			// Les groupes de code consécutifs forment un seul bloc.
			code := append([]string{}, g.lines...)
			for i+1 < len(gs) {
				n := gs[i+1]
				if !(strongCode(n, base) || weakCode(n, base) && !captionRe.MatchString(strings.TrimSpace(n.lines[0]))) {
					break
				}
				if !n.soft {
					code = append(code, "")
				}
				code = append(code, n.lines...)
				i++
			}
			c.tableau(fence(code), codeTableKeywords)
			add(fence(code)...)
			continue
		}
		// Glossaire : « $ terme » au niveau du texte (RFC 4949, 6973) devient
		// un titre sous la section, suivi de sa définition.
		hasChildren := i+1 < len(gs) && indent(gs[i+1].lines[0]) > ind
		if ind == base {
			var next string
			if hasChildren {
				next = gs[i+1].lines[0]
			}
			if terms, rest, ok := glossEntry(g, base, next); ok {
				level := min(max(c.sec.level, 1)+1, 6)
				add(strings.Repeat("#", level) + " " + strings.Join(terms, " / "))
				c.subs++
				var sub []group
				if len(rest) > 0 {
					sub = append(sub, group{lines: rest})
				}
				sub = append(sub, children()...)
				if len(sub) > 0 {
					if inner := c.blocks(sub, indent(sub[0].lines[0])); len(inner) > 0 {
						add(inner...)
					}
				}
				continue
			}
		}
		if m := bulletRe.FindStringSubmatch(first); m != nil {
			item("- ", len(m[1])+len(m[2])+len(m[3]), "")
			continue
		}
		if m := orderedRe.FindStringSubmatch(first); m != nil {
			col := len(m[1]) + len(m[2]) + len(m[3])
			if d := digitsRe.FindStringSubmatch(m[2]); d != nil {
				item(d[1]+". ", col, "")
			} else {
				item("- ", col, m[2]+" ")
			}
			continue
		}
		if term, col, ok := definition(g); ok {
			item("- ", col, "**"+strings.ReplaceAll(term, "*", `\*`)+"** ")
			continue
		}
		text := joinLines(g.lines)
		c.prose(text)
		add(escapeStart(text))
	}
	return out
}

// listeRFC écrit « RFC 5288, RFC 6066 ».
func listeRFC(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = fmt.Sprintf("RFC %d", n)
	}
	return strings.Join(parts, ", ")
}

// Convert transforme le texte d'une RFC en Markdown.
func Convert(src string, o ConvertOptions) Result {
	lines := normalize(src)
	base := baseIndent(lines)
	lines = depaginate(lines, base)
	// Pieds et en-têtes isolés (RFC sans saut de page explicite).
	kept := lines[:0]
	for _, l := range lines {
		if footerRe.MatchString(l) || base > 0 && headerRe.MatchString(l) && indent(l) == 0 {
			continue
		}
		kept = append(kept, l)
	}
	lines = stripHeader(kept)
	lines, tc := extractTOC(lines)
	secs := splitSections(lines, base, tc)

	c := &converter{opts: o}
	var body []string
	nsec := 0
	removedLevel := 0
	refsLevel := 0
	for _, s := range secs {
		if s.h.level > 0 {
			if removedLevel > 0 && s.h.level > removedLevel {
				continue
			}
			removedLevel = 0
			if s.h.num == "" && removed[strings.ToLower(s.h.name)] || addressTitle(s.h.name) || personalTitle(s.h.name) || personalTitle(firstText(s.lines)) {
				removedLevel = s.h.level
				continue
			}
			if refsLevel > 0 && s.h.level <= refsLevel {
				refsLevel = 0
			}
			if refsLevel == 0 && refsTitleRe.MatchString(s.h.name) {
				refsLevel = s.h.level
			}
			c.refs = refsLevel > 0
			c.sec = s.h
			nsec++
			body = append(body, strings.Repeat("#", s.h.level)+" "+s.h.title, "")
		}
		if bl := c.blocks(groups(s.lines), base); len(bl) > 0 {
			body = append(body, bl...)
			body = append(body, "")
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "---\nentree: 10-referentiels/rfc-%d.md\ntexte_source: https://www.rfc-editor.org/rfc/rfc%d.txt\nversion_document: %q\n",
		o.Meta.Numero, o.Meta.Numero, o.Meta.VersionDocument())
	for _, rel := range []struct {
		champ string
		nums  []int
	}{{textes.FieldMetAJour, o.Meta.MetAJour}, {textes.FieldRemplace, o.Meta.Remplace}} {
		if len(rel.nums) > 0 {
			fmt.Fprintf(&b, "%s: [%s]\n", rel.champ, listeRFC(rel.nums))
		}
	}
	fmt.Fprintf(&b, "converti_le: %s\n---\n", o.ConvertiLe)
	b.WriteString(scrubPersonal(strings.TrimRight(strings.Join(body, "\n"), "\n")))
	b.WriteString("\n")
	n := 0
	if citesBCP14(src) {
		var annexe string
		annexe, n = exigences(c.units)
		if n > 0 {
			b.WriteString("\n" + scrubPersonal(annexe))
		}
	}
	return Result{Markdown: b.String(), Sections: nsec + c.subs, Exigences: n}
}

func citesBCP14(src string) bool {
	flat := spacesRe.ReplaceAllString(src, " ")
	for _, k := range []string{"BCP 14", "RFC 2119", "RFC2119", "RFC 8174", "RFC8174"} {
		if strings.Contains(flat, k) {
			return true
		}
	}
	return false
}
