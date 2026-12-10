package maj

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cybersource/tools/internal/rfc"
)

// githubTreeRe reconnaît un `texte_source` qui pointe un tag d'un dépôt :
// https://github.com/<proprietaire>/<depot>/tree/<tag>/…
var githubTreeRe = regexp.MustCompile(`^https://github\.com/([^/]+)/([^/]+)/tree/([^/]+)`)

func verifierGitHub(o Options, srcs []source, b *Bilan, w io.Writer) {
	for _, s := range srcs {
		m := githubTreeRe.FindStringSubmatch(s.texteSource)
		if m == nil {
			continue
		}
		depot, ref := m[1]+"/"+m[2], m[3]
		actuelle, ok := version(ref)
		if !ok {
			fmt.Fprintf(w, "github  %s : erreur : %q n'a pas de numéro de version\n", s.nom, ref)
			b.Erreurs++
			continue
		}
		tag, recente, err := derniereVersion(o.Client, o.GitHubBase+"/"+depot+".git/info/refs?service=git-upload-pack")
		switch {
		case err != nil:
			fmt.Fprintf(w, "github  %s : erreur : %v (%s)\n", s.nom, err, depot)
			b.Erreurs++
		case slices.Compare(recente, actuelle) > 0:
			fmt.Fprintf(w, "github  %s : nouvelle version publiée, tag %s (texte converti depuis %s)\n", s.nom, tag, ref)
			b.Modifies++
		default:
			if o.Verbeux {
				fmt.Fprintf(w, "github  %s : à jour (%s)\n", s.nom, ref)
			}
			b.AJour++
		}
	}
}

// versionRe : numéro de version en tête d'un tag ou d'une branche
// (v5.0.0, v5.0.0_release, 4.0.3).
var versionRe = regexp.MustCompile(`^v?(\d+(?:\.\d+)*)`)

// version renvoie les composantes numériques du numéro de version de ref.
func version(ref string) ([]int, bool) {
	m := versionRe.FindStringSubmatch(ref)
	if m == nil {
		return nil, false
	}
	var v []int
	for _, p := range strings.Split(m[1], ".") {
		n, _ := strconv.Atoi(p)
		v = append(v, n)
	}
	return v, true
}

// tagRe : tags annoncés par le protocole HTTP de Git (info/refs).
var tagRe = regexp.MustCompile(`refs/tags/([^\s^{}\x00]+)`)

// derniereVersion lit les tags d'un dépôt dans la réponse de
// info/refs (protocole Git, pas l'API GitHub) et renvoie celui qui porte le
// plus grand numéro de version ; les tags sans numéro (« latest ») sont
// ignorés.
func derniereVersion(c *http.Client, url string) (string, []int, error) {
	data, err := telecharger(c, url)
	if err != nil {
		return "", nil, err
	}
	var tag string
	var max []int
	for _, m := range tagRe.FindAllSubmatch(data, -1) {
		t := string(m[1])
		if v, ok := version(t); ok && (max == nil || slices.Compare(v, max) > 0) {
			tag, max = t, v
		}
	}
	if max == nil {
		return "", nil, errors.New("aucun tag numéroté dans le dépôt")
	}
	return tag, max, nil
}

func verifierRFC(o Options, b *Bilan, w io.Writer) {
	entrees, err := rfc.Entrees(o.Root)
	if err != nil || len(entrees) == 0 {
		if err != nil {
			fmt.Fprintf(w, "rfc     : erreur : %v\n", err)
			b.Erreurs++
		}
		return
	}
	data, err := telecharger(o.Client, o.RFCIndexURL)
	if err == nil && len(rfc.ParseIndex(string(data))) == 0 {
		err = errors.New("contenu inattendu")
	}
	if err == nil {
		err = ecrire(o.Root, RFCCacheDir+"/"+rfc.IndexFile, data)
	}
	if err != nil {
		fmt.Fprintf(w, "rfc     : erreur : %s : %v\n", rfc.IndexFile, err)
		b.Erreurs++
		return
	}
	// rfc.Statut écrit son propre détail ; il renvoie une erreur si des RFC
	// de la base ne sont plus en vigueur.
	var out bytes.Buffer
	err = rfc.Statut(o.Root, filepath.Join(o.Root, filepath.FromSlash(RFCCacheDir)), &out)
	for _, l := range strings.SplitAfter(out.String(), "\n") {
		// Les RFC mises à jour par des RFC hors de la base sont des pistes
		// d'ajout, pas des mises à jour : seulement en mode verbeux.
		if l != "" && (o.Verbeux || !strings.Contains(l, "absente(s) de la base")) {
			fmt.Fprint(w, "rfc     "+l)
		}
	}
	if err != nil {
		b.Modifies += compterPerimees(out.String())
	} else {
		b.AJour++
	}
}

// compterPerimees compte les lignes « n'est plus en vigueur » de rfc.Statut.
func compterPerimees(s string) int {
	n := strings.Count(s, "n'est plus en vigueur")
	return max(n, 1)
}
