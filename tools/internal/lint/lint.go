// Package lint valide les entrées selon les conventions de _conventions/.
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
	"cybersource/tools/internal/textes"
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
	Textes  int // fichiers de `_textes/`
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
	textes := ""
	if r.Textes > 0 {
		textes = fmt.Sprintf(", %d textes intégraux", r.Textes)
	}
	fmt.Fprintf(w, "%d entrées%s, %d erreurs, %d avertissements\n", r.Entries, textes, r.Count(Error), r.Count(Warning))
}

var (
	entryNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*\.md$`)
	depotRe     = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	rfcRefRe    = regexp.MustCompile(`^RFC [1-9][0-9]*$`)
)

// MoisReverification est l'ancienneté (en mois) de `verifie_le` au-delà de
// laquelle une entrée est signalée comme à revérifier.
const MoisReverification = 12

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
	entries := map[string]bool{}
	for _, p := range paths {
		entries[p] = true
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return Result{}, err
		}
		res.Issues = append(res.Issues, CheckFile(p, string(data), now)...)
	}

	// Textes intégraux : `_textes/` est trié après les dossiers numérotés,
	// l'ordre des problèmes par chemin est donc conservé.
	tpaths, err := textes.Paths(root)
	if err != nil {
		return Result{}, err
	}
	res.Textes = len(tpaths)
	for _, p := range tpaths {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return Result{}, err
		}
		res.Issues = append(res.Issues, CheckTexte(p, string(data), entries, now)...)
	}
	return res, nil
}

// CheckTexte valide un texte intégral de `_textes/`. entries contient les
// chemins relatifs des entrées existantes.
func CheckTexte(relPath, content string, entries map[string]bool, now time.Time) []Issue {
	var issues []Issue
	errf := func(format string, a ...any) {
		issues = append(issues, Issue{relPath, Error, fmt.Sprintf(format, a...)})
	}
	warnf := func(format string, a ...any) {
		issues = append(issues, Issue{relPath, Warning, fmt.Sprintf(format, a...)})
	}

	name := path.Base(relPath)
	if !entryNameRe.MatchString(name) {
		errf("nom de fichier invalide %q : attendu le nom de l'entrée, en kebab-case", name)
	}
	fm, err := frontmatter.Read(content)
	if err != nil {
		errf("frontmatter : %v", err)
		return issues
	}
	for _, f := range []string{textes.FieldEntree, textes.FieldConvertiLe} {
		if fm.IsEmpty(f) {
			errf("champ obligatoire manquant : `%s`", f)
		}
	}
	// Source officielle : exactement un des deux champs.
	hasPDF, hasSrc := !fm.IsEmpty(textes.FieldPDF), !fm.IsEmpty(textes.FieldTexteSource)
	switch {
	case !hasPDF && !hasSrc:
		errf("champ obligatoire manquant : `%s` ou `%s`", textes.FieldPDF, textes.FieldTexteSource)
	case hasPDF && hasSrc:
		errf("`%s` et `%s` sont exclusifs : n'en garder qu'un", textes.FieldPDF, textes.FieldTexteSource)
	}
	for _, f := range fm.Fields {
		if !schema.Contains(textes.KnownFields, f.Key) {
			warnf("champ inconnu : `%s`", f.Key)
		}
	}
	if !fm.IsEmpty(textes.FieldEntree) {
		v, _ := fm.Scalar(textes.FieldEntree)
		v = strings.TrimSpace(v)
		switch {
		case !entries[v]:
			errf("`entree` %q : aucune entrée à ce chemin", v)
		case path.Base(v) != name:
			errf("le fichier doit porter le nom de son entrée : %q", path.Base(v))
		}
	}
	if hasPDF {
		if v, _ := fm.Scalar(textes.FieldPDF); !isHTTPURL(v) {
			errf("`pdf` invalide %q : attendu l'URL officielle du PDF", v)
		}
	}
	if hasSrc {
		if v, _ := fm.Scalar(textes.FieldTexteSource); !isHTTPURL(v) {
			errf("`texte_source` invalide %q : attendu l'URL officielle du texte", v)
		}
	}
	if !fm.IsEmpty(textes.FieldEmpreintePDF) {
		v, _ := fm.Scalar(textes.FieldEmpreintePDF)
		switch {
		case !hasPDF:
			errf("`%s` ne s'emploie qu'avec `%s`", textes.FieldEmpreintePDF, textes.FieldPDF)
		case !empreinteRe.MatchString(v):
			errf("`%s` invalide %q : attendu sha256:<64 caractères hexadécimaux minuscules>", textes.FieldEmpreintePDF, v)
		}
	}
	for _, f := range []string{textes.FieldMetAJour, textes.FieldRemplace} {
		n := fm.Get(f)
		if n == nil {
			continue
		}
		ok := n.Kind == yaml.SequenceNode && len(n.Content) > 0
		if ok {
			for _, v := range n.Content {
				ok = ok && v.Kind == yaml.ScalarNode && rfcRefRe.MatchString(v.Value)
			}
		}
		if !ok {
			errf("`%s` invalide : attendu une liste non vide de RFC, ex. [RFC 5288, RFC 6066]", f)
		}
	}
	if t, err := textes.Parse(relPath, content); err == nil {
		for _, g := range t.SectionsGeantes(textes.SeuilGeant) {
			warnf("section n° %d « %s » : %d caractères hors code (seuil %d) : titres probablement avalés par la conversion", g.Numero, g.Titre, g.HorsCode, textes.SeuilGeant)
		}
	}
	if !fm.IsEmpty(textes.FieldConvertiLe) {
		v, _ := fm.Scalar(textes.FieldConvertiLe)
		d, err := time.Parse(time.DateOnly, v)
		today := now.In(Paris).Format(time.DateOnly)
		switch {
		case err != nil || d.Format(time.DateOnly) != v:
			errf("`converti_le` invalide %q : attendu une date AAAA-MM-JJ", v)
		case v > today:
			errf("`converti_le` %s est dans le futur (aujourd'hui : %s)", v, today)
		}
	}
	return issues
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
	if !entryNameRe.MatchString(name) {
		errf("nom de fichier invalide %q : attendu en kebab-case, sans accents (ex. mon-entree.md)", name)
	}

	fm, err := frontmatter.Read(content)
	if err != nil {
		errf("frontmatter : %v", err)
		return issues
	}

	// Champs obligatoires.
	for _, f := range schema.RequiredFields {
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
	typ, _ := fm.Scalar("type")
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
				errf("domaine(s) inconnu(s) %q : à déclarer d'abord dans _conventions/frontmatter.md", unknown)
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

	// verifie_le : date valide, pas dans le futur, pas trop ancienne.
	if !fm.IsEmpty("verifie_le") {
		v, _ := fm.Scalar("verifie_le")
		d, err := time.Parse(time.DateOnly, v)
		today := now.In(Paris).Format(time.DateOnly)
		limite := now.In(Paris).AddDate(0, -MoisReverification, 0).Format(time.DateOnly)
		switch {
		case err != nil || d.Format(time.DateOnly) != v:
			errf("`verifie_le` invalide %q : attendu une date AAAA-MM-JJ", v)
		case v > today:
			errf("`verifie_le` %s est dans le futur (aujourd'hui : %s)", v, today)
		case v < limite:
			warnf("`verifie_le` %s date de plus de %d mois : revérifier le lien et le contenu, puis mettre la date à jour", v, MoisReverification)
		}
	}

	// lien : URL absolue http/https.
	if !fm.IsEmpty("lien") {
		if v, _ := fm.Scalar("lien"); !isHTTPURL(v) {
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

// isHTTPURL indique si v est une URL absolue http(s).
// empreinteRe : format de `empreinte_pdf`.
var empreinteRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func isHTTPURL(v string) bool {
	u, err := url.Parse(strings.TrimSpace(v))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
