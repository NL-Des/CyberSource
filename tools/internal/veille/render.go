package veille

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"cybersource/tools/internal/repo"
)

// section est une section thématique du digest.
type section struct {
	Title   string
	Domains []string // vide = toutes les sources restantes
}

// sections, dans l'ordre : une source va dans la première dont un de ses
// domaines correspond.
var sections = []section{
	{"Alertes et vulnérabilités", []string{"vulnerabilites"}},
	{"Réglementation et gouvernance", []string{"conformite", "gouvernance"}},
	{"Défensif", []string{"detection", "reponse-incident", "durcissement"}},
	{"Actualités", nil},
}

const (
	sectionToDeepen = "À approfondir"
	sectionFailed   = "Sources en échec"
	emptySection    = "_Rien cette semaine._"

	// newsCap limite le nombre d'articles par source dans la section
	// Actualités (sans domaines), pour que les flux de presse très actifs ne
	// noient pas les alertes. Les autres sections restent exhaustives.
	newsCap = 10
)

// sectionIndex renvoie l'indice de la section où classer une source.
func sectionIndex(domains []string) int {
	for i, s := range sections {
		if s.Domains == nil {
			return i
		}
		for _, d := range domains {
			if slices.Contains(s.Domains, d) {
				return i
			}
		}
	}
	return len(sections) - 1
}

// Render produit le digest Markdown complet. today donne `verifie_le`.
func Render(w Week, results []Result, today time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\n")
	fmt.Fprintf(&b, "titre: Digest %s\n", w)
	fmt.Fprintf(&b, "type: digest\n")
	fmt.Fprintf(&b, "domaines: [veille]\n")
	fmt.Fprintf(&b, "langue: fr\n")
	fmt.Fprintf(&b, "source: communautaire\n")
	fmt.Fprintf(&b, "verifie_le: %s\n", today.In(Paris).Format(time.DateOnly))
	fmt.Fprintf(&b, "periode: %s\n", w.Period())
	fmt.Fprintf(&b, "---\n")

	bySection := make([][]Result, len(sections))
	var failed []Result
	for _, r := range results {
		if r.Err != nil {
			failed = append(failed, r)
			continue
		}
		if len(r.Items) == 0 {
			continue
		}
		i := sectionIndex(r.Source.Domains)
		bySection[i] = append(bySection[i], r)
	}

	for i, s := range sections {
		fmt.Fprintf(&b, "\n## %s\n", s.Title)
		if len(bySection[i]) == 0 {
			fmt.Fprintf(&b, "\n%s\n", emptySection)
			continue
		}
		for _, r := range bySection[i] {
			fmt.Fprintf(&b, "\n### %s\n\n", r.Source.Name)
			items := slices.Clone(r.Items)
			slices.SortStableFunc(items, func(a, c Item) int { return c.Date.Compare(a.Date) })
			hidden := 0
			if s.Domains == nil && len(items) > newsCap {
				hidden = len(items) - newsCap
				items = items[:newsCap]
			}
			for _, it := range items {
				fmt.Fprintf(&b, "- [%s](%s) — %s\n", escapeText(it.Title, it.Link), escapeURL(it.Link), it.Date.In(Paris).Format("02/01"))
			}
			if hidden > 0 {
				fmt.Fprintf(&b, "- _… et %d autres articles._\n", hidden)
			}
		}
	}

	fmt.Fprintf(&b, "\n## %s\n", sectionToDeepen)

	if len(failed) > 0 {
		fmt.Fprintf(&b, "\n## %s\n\n", sectionFailed)
		for _, r := range failed {
			fmt.Fprintf(&b, "- %s (%s) : %s\n", r.Source.Name, r.Source.URL, cleanTitle(r.Err.Error()))
		}
	}
	return b.String()
}

// escapeText prépare un titre pour le texte d'un lien Markdown. Les crochets
// deviennent des parenthèses, plus lisibles que `\[` dans le source
// Markdown. `<` est échappé pour ne jamais produire de
// HTML. Un titre vide est remplacé par le lien.
func escapeText(title, link string) string {
	if title == "" {
		title = link
	}
	return strings.NewReplacer("[", "(", "]", ")", "<", "&lt;").Replace(title)
}

// escapeURL encode les caractères qui casseraient la cible d'un lien Markdown.
func escapeURL(link string) string {
	return strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29", "<", "%3C", ">", "%3E").Replace(link)
}

// ErrExists est renvoyée quand le digest existe déjà et que force est faux.
var ErrExists = errors.New("le digest existe déjà")

// DigestPath renvoie le chemin du digest de la semaine w.
func DigestPath(root string, w Week) string {
	return filepath.Join(root, filepath.FromSlash(repo.DigestsDir), w.String()+".md")
}

// Write écrit le digest. Sans force, un fichier existant n'est jamais
// écrasé, car il a pu être annoté à la main.
func Write(root string, w Week, content string, force bool) (string, error) {
	p := DigestPath(root, w)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	f, err := os.OpenFile(p, flags, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return p, fmt.Errorf("%w : %s (il a pu être annoté à la main ; utiliser --force pour l'écraser)", ErrExists, p)
		}
		return p, err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return p, err
	}
	return p, f.Close()
}
