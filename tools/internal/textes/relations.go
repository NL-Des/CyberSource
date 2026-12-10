package textes

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"cybersource/tools/internal/frontmatter"
)

// LienRFC désigne une RFC liée, avec son entrée si elle est dans la base.
type LienRFC struct {
	RFC    string `json:"rfc"`              // « RFC 8996 »
	Entree string `json:"entree,omitempty"` // « 10-referentiels/rfc-8996.md »
}

// RelationsRFC regroupe les relations d'une RFC. MetAJour et Remplace sont
// déclarées par la RFC elle-même (figées) ; MiseAJourPar et RemplaceePar sont
// calculées à partir des RFC de la base qui la citent ainsi : elles ne
// listent donc que des RFC présentes dans la base.
type RelationsRFC struct {
	MetAJour     []LienRFC `json:"met_a_jour,omitempty"`
	Remplace     []LienRFC `json:"remplace,omitempty"`
	MiseAJourPar []LienRFC `json:"mise_a_jour_par,omitempty"`
	RemplaceePar []LienRFC `json:"remplacee_par,omitempty"`
}

// Vide indique l'absence de toute relation.
func (r RelationsRFC) Vide() bool {
	return len(r.MetAJour)+len(r.Remplace)+len(r.MiseAJourPar)+len(r.RemplaceePar) == 0
}

var (
	rfcNumRe   = regexp.MustCompile(`^RFC ?0*(\d+)$`)
	rfcEntreRe = regexp.MustCompile(`^10-referentiels/rfc-(\d+)\.md$`)
)

// EntreeRFC renvoie le chemin de l'entrée de la RFC n.
func EntreeRFC(n int) string { return fmt.Sprintf("10-referentiels/rfc-%d.md", n) }

// NumeroRFC renvoie le numéro de la RFC d'une entrée « 10-referentiels/rfc-N.md », ou 0.
func NumeroRFC(entree string) int {
	if m := rfcEntreRe.FindStringSubmatch(entree); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// listeRFC lit un champ liste de RFC (« [RFC 5288, RFC 6066] »).
func listeRFC(fm *frontmatter.Frontmatter, champ string) []int {
	n := fm.Get(champ)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	var out []int
	for _, v := range n.Content {
		if m := rfcNumRe.FindStringSubmatch(strings.TrimSpace(v.Value)); m != nil {
			k, _ := strconv.Atoi(m[1])
			out = append(out, k)
		}
	}
	return out
}

// enTete lit le bloc de frontmatter d'un fichier, sans lire le corps.
func enTete(chemin string) (*frontmatter.Frontmatter, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var b strings.Builder
	for i := 0; sc.Scan(); i++ {
		l := sc.Text()
		b.WriteString(l + "\n")
		if i > 0 && strings.TrimSpace(l) == "---" {
			break
		}
	}
	block, _, err := frontmatter.Split(b.String())
	if err != nil {
		return nil, err
	}
	return frontmatter.Parse(block)
}

// Relations renvoie les relations de chaque RFC de la base qui en a, par
// chemin d'entrée. Seuls les frontmatters des textes intégraux sont lus.
func Relations(root string) (map[string]RelationsRFC, error) {
	paths, err := Paths(root)
	if err != nil {
		return nil, err
	}
	base := map[int]bool{}
	declarees := map[int][2][]int{}
	for _, p := range paths {
		fm, err := enTete(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			continue // cyber lint le signale
		}
		e, _ := fm.Scalar(FieldEntree)
		n := NumeroRFC(strings.TrimSpace(e))
		if n == 0 {
			continue
		}
		base[n] = true
		declarees[n] = [2][]int{listeRFC(fm, FieldMetAJour), listeRFC(fm, FieldRemplace)}
	}
	lien := func(n int) LienRFC {
		l := LienRFC{RFC: fmt.Sprintf("RFC %d", n)}
		if base[n] {
			l.Entree = EntreeRFC(n)
		}
		return l
	}
	out := map[string]RelationsRFC{}
	ajoute := func(n int, f func(*RelationsRFC)) {
		r := out[EntreeRFC(n)]
		f(&r)
		out[EntreeRFC(n)] = r
	}
	nums := make([]int, 0, len(declarees))
	for n := range declarees {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums {
		d := declarees[n]
		for _, m := range d[0] {
			ajoute(n, func(r *RelationsRFC) { r.MetAJour = append(r.MetAJour, lien(m)) })
			if base[m] {
				ajoute(m, func(r *RelationsRFC) { r.MiseAJourPar = append(r.MiseAJourPar, lien(n)) })
			}
		}
		for _, m := range d[1] {
			ajoute(n, func(r *RelationsRFC) { r.Remplace = append(r.Remplace, lien(m)) })
			if base[m] {
				ajoute(m, func(r *RelationsRFC) { r.RemplaceePar = append(r.RemplaceePar, lien(n)) })
			}
		}
	}
	return out, nil
}
