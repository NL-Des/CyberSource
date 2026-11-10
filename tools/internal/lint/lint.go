// Package lint valide les entrées selon les conventions d'architecture.md.
package lint

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/schema"
)

// Severity est la gravité d'un problème.
type Severity string

const (
	Error   Severity = "erreur"
	Warning Severity = "avertissement"
)

// Issue est un problème détecté dans une entrée.
type Issue struct {
	Path     string // chemin relatif, séparateur `/`
	Severity Severity
	Message  string
}

func (i Issue) String() string {
	return fmt.Sprintf("%s: %s: %s", i.Path, i.Severity, i.Message)
}

// Result est le résultat d'une analyse complète.
type Result struct {
	Entries int
	Issues  []Issue
}

// Count renvoie le nombre de problèmes de la gravité donnée.
func (r Result) Count(s Severity) int {
	n := 0
	for _, i := range r.Issues {
		if i.Severity == s {
			n++
		}
	}
	return n
}

// Print écrit une ligne par problème puis le résumé.
func (r Result) Print(w io.Writer) {
	for _, i := range r.Issues {
		fmt.Fprintln(w, i)
	}
	fmt.Fprintf(w, "%d entrées, %d erreurs, %d avertissements\n", r.Entries, r.Count(Error), r.Count(Warning))
}

var (
	entryNameRe  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*\.md$`)
	digestNameRe = regexp.MustCompile(`^\d{4}-S\d{2}\.md$`)
	depotRe      = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
)

// Paris est le fuseau de référence pour la date du jour.
var Paris = mustLoadLocation("Europe/Paris")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("fuseau %s introuvable : %v", name, err))
	}
	return loc
}

// Check analyse toutes les entrées du dépôt situé à root. now sert à
// déterminer la date du jour (heure de Paris).
func Check(root string, now time.Time) (Result, error) {
	paths, err := repo.Entries(root)
	if err != nil {
		return Result{}, err
	}
	res := Result{Entries: len(paths)}
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return Result{}, err
		}
		res.Issues = append(res.Issues, CheckFile(p, string(data), now)...)
	}
	return res, nil
}

// CheckFile valide une entrée à partir de son chemin relatif et de son contenu.
func CheckFile(relPath, content string, now time.Time) []Issue {
	var issues []Issue
	errf := func(format string, a ...any) {
		issues = append(issues, Issue{relPath, Error, fmt.Sprintf(format, a...)})
	}
	warnf := func(format string, a ...any) {
		issues = append(issues, Issue{relPath, Warning, fmt.Sprintf(format, a...)})
	}

	// Nom de fichier : ne dépend que du dossier.
	folderType, folderOK := schema.FolderType(relPath)
	name := path.Base(relPath)
	if folderType == "digest" {
		if !digestNameRe.MatchString(name) {
			errf("nom de fichier invalide %q : attendu AAAA-Sxx.md", name)
		}
	} else if !entryNameRe.MatchString(name) {
		errf("nom de fichier invalide %q : attendu en kebab-case, sans accents (ex. mon-entree.md)", name)
	}

	fm, err := frontmatter.Read(content)
	if err != nil {
		errf("frontmatter : %v", err)
		return issues
	}

	// Champs obligatoires.
	typ, _ := fm.Scalar("type")
	required := schema.RequiredFields
	if typ != "digest" {
		required = append(required[:len(required):len(required)], "lien")
	}
	for _, f := range required {
		if fm.IsEmpty(f) {
			errf("champ obligatoire manquant : `%s`", f)
		}
	}

	// Champs inconnus.
	for _, f := range fm.Fields {
		if !schema.Contains(schema.KnownFields, f.Key) {
			warnf("champ inconnu : `%s`", f.Key)
		}
	}

	// type et cohérence avec le dossier.
	if !fm.IsEmpty("type") {
		switch {
		case !schema.Contains(schema.Types, typ):
			errf("type inconnu %q : valeurs autorisées %s", typ, schema.Join(schema.Types))
		case !folderOK:
			errf("le dossier %q ne correspond à aucun type", path.Dir(relPath))
		case folderType != typ:
			errf("type `%s` incohérent avec le dossier %q (attendu `%s`)", typ, path.Dir(relPath), folderType)
		}
	}

	// domaines.
	if n := fm.Get("domaines"); n != nil && !fm.IsEmpty("domaines") {
		if n.Kind != yaml.SequenceNode {
			errf("`domaines` doit être une liste, ex. [gouvernance, hygiene]")
		} else {
			var unknown []string
			for _, d := range n.Content {
				if d.Kind != yaml.ScalarNode || !schema.Contains(schema.Domains, d.Value) {
					unknown = append(unknown, d.Value)
				}
			}
			if len(unknown) > 0 {
				errf("domaine(s) inconnu(s) %q : à déclarer d'abord dans architecture.md", unknown)
			}
		}
	}

	checkEnum := func(field string, allowed []string) {
		if fm.IsEmpty(field) {
			return
		}
		v, ok := fm.Scalar(field)
		if !ok || !schema.Contains(allowed, v) {
			errf("`%s` invalide %q : valeurs autorisées %s", field, v, schema.Join(allowed))
		}
	}
	checkEnum("langue", schema.Languages)
	checkEnum("source", schema.Sources)

	// verifie_le : date valide, pas dans le futur.
	if !fm.IsEmpty("verifie_le") {
		v, _ := fm.Scalar("verifie_le")
		d, err := time.Parse(time.DateOnly, v)
		today := now.In(Paris).Format(time.DateOnly)
		switch {
		case err != nil || d.Format(time.DateOnly) != v:
			errf("`verifie_le` invalide %q : attendu une date AAAA-MM-JJ", v)
		case v > today:
			errf("`verifie_le` %s est dans le futur (aujourd'hui : %s)", v, today)
		}
	}

	// lien : URL absolue http/https.
	if !fm.IsEmpty("lien") {
		v, _ := fm.Scalar("lien")
		u, err := url.Parse(strings.TrimSpace(v))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errf("`lien` invalide %q : attendu une URL absolue http(s)", v)
		}
	}

	// depot : proprietaire/nom.
	if !fm.IsEmpty("depot") {
		v, _ := fm.Scalar("depot")
		if !depotRe.MatchString(v) {
			errf("`depot` invalide %q : attendu proprietaire/nom", v)
		}
	}

	return issues
}
