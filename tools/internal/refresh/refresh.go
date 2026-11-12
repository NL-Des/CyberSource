// Package refresh remplit `version` et `derniere_maj` des entrées qui ont un
// champ `depot`, à partir de l'API GitHub.
package refresh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/httpx"
	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/repo"
)

// Réglages réseau.
const (
	API       = "https://api.github.com"
	Timeout   = 20 * time.Second
	UserAgent = "CyberSource-refresh/0.1"
)

// Champs remplis par cette commande.
const (
	FieldVersion = "version"
	FieldDate    = "derniere_maj"
)

// Info est ce que GitHub renvoie d'utile pour un dépôt.
type Info struct {
	FullName string // nom actuel (diffère de `depot` si le dépôt a été renommé)
	Archived bool
	PushedAt time.Time
	Version  string // tag de la dernière release, vide s'il n'y en a pas
}

// Client interroge l'API GitHub.
type Client struct {
	HTTP    *http.Client
	BaseURL string
	Token   string // facultatif (GITHUB_TOKEN)
}

// NewClient renvoie un client avec les réglages par défaut.
func NewClient(token string) *Client {
	return &Client{HTTP: &http.Client{Timeout: Timeout}, BaseURL: API, Token: token}
}

func (c *Client) get(ctx context.Context, path string, v any) error {
	h := map[string]string{
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": "2022-11-28",
	}
	if c.Token != "" {
		h["Authorization"] = "Bearer " + c.Token
	}
	data, err := httpx.Get(ctx, c.HTTP, c.BaseURL+path, UserAgent, h)
	if err != nil {
		var se *httpx.StatusError
		if errors.As(err, &se) && (se.Code == http.StatusForbidden || se.Code == http.StatusTooManyRequests) && c.Token == "" {
			return fmt.Errorf("%w (limite de l'API GitHub atteinte ? définir GITHUB_TOKEN)", err)
		}
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("réponse GitHub illisible : %v", err)
	}
	return nil
}

// Fetch renvoie les informations du dépôt `proprietaire/nom`.
func (c *Client) Fetch(ctx context.Context, depot string) (Info, error) {
	var r struct {
		FullName string    `json:"full_name"`
		Archived bool      `json:"archived"`
		PushedAt time.Time `json:"pushed_at"`
	}
	if err := c.get(ctx, "/repos/"+depot, &r); err != nil {
		var se *httpx.StatusError
		if errors.As(err, &se) && se.Code == http.StatusNotFound {
			return Info{}, errors.New("dépôt introuvable sur GitHub")
		}
		return Info{}, err
	}
	info := Info{FullName: r.FullName, Archived: r.Archived, PushedAt: r.PushedAt}

	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := c.get(ctx, "/repos/"+depot+"/releases/latest", &rel); err != nil {
		var se *httpx.StatusError
		if !errors.As(err, &se) || se.Code != http.StatusNotFound {
			return Info{}, fmt.Errorf("dernière release : %w", err)
		}
		// 404 : aucune release publiée.
	}
	info.Version = rel.TagName
	return info, nil
}

// Change est une valeur modifiée dans une entrée.
type Change struct {
	Path, Field, Old, New string
}

func (c Change) String() string {
	return fmt.Sprintf("%s: %s : %q → %q", c.Path, c.Field, c.Old, c.New)
}

// Result est le résultat d'une exécution.
type Result struct {
	Entries int // entrées avec un champ `depot`
	Changes []Change
	Issues  []lint.Issue
}

// Print écrit les modifications, les problèmes puis un résumé.
func (r Result) Print(w io.Writer, dryRun bool) {
	for _, c := range r.Changes {
		fmt.Fprintln(w, c)
	}
	for _, i := range r.Issues {
		fmt.Fprintln(w, i)
	}
	verb := "modifiées"
	if dryRun {
		verb = "à modifier (simulation)"
	}
	files := map[string]bool{}
	for _, c := range r.Changes {
		files[c.Path] = true
	}
	errs := lint.Result{Issues: r.Issues}
	fmt.Fprintf(w, "%d entrées avec `depot`, %d %s, %d erreurs, %d avertissements\n",
		r.Entries, len(files), verb, errs.Count(lint.Error), errs.Count(lint.Warning))
}

// Paris sert à convertir pushed_at en date locale.
var Paris = lint.Paris

// Run met à jour toutes les entrées du dépôt qui ont un champ `depot`. Avec
// dryRun, aucun fichier n'est écrit.
func Run(ctx context.Context, root string, c *Client, dryRun bool) (Result, error) {
	paths, err := repo.Entries(root)
	if err != nil {
		return Result{}, err
	}
	var res Result
	for _, p := range paths {
		full := filepath.Join(root, filepath.FromSlash(p))
		data, err := os.ReadFile(full)
		if err != nil {
			return res, err
		}
		content := string(data)
		fm, err := frontmatter.Read(content)
		if err != nil {
			continue // signalé par cyber lint
		}
		depot, _ := fm.Scalar("depot")
		depot = strings.TrimSpace(depot)
		if depot == "" {
			continue
		}
		res.Entries++
		issue := func(s lint.Severity, format string, a ...any) {
			res.Issues = append(res.Issues, lint.Issue{Path: p, Severity: s, Message: fmt.Sprintf(format, a...)})
		}

		info, err := c.Fetch(ctx, url.PathEscape(owner(depot))+"/"+url.PathEscape(name(depot)))
		if err != nil {
			issue(lint.Error, "%s : %v", depot, err)
			continue
		}
		if info.Archived {
			issue(lint.Warning, "le dépôt %s est archivé (plus maintenu)", depot)
		}
		if info.FullName != "" && !strings.EqualFold(info.FullName, depot) {
			issue(lint.Warning, "le dépôt %s a été renommé en %s : mettre à jour `depot` et `lien`", depot, info.FullName)
		}

		want := []Value{{FieldVersion, info.Version, false}}
		if !info.PushedAt.IsZero() {
			want = append(want, Value{FieldDate, info.PushedAt.In(Paris).Format(time.DateOnly), true})
		}
		var vals []Value
		for _, v := range want {
			old, _ := fm.Scalar(v.Key)
			if old != v.Val {
				res.Changes = append(res.Changes, Change{Path: p, Field: v.Key, Old: old, New: v.Val})
				vals = append(vals, v)
			}
		}
		if len(vals) == 0 || dryRun {
			continue
		}
		updated, err := SetFields(content, vals)
		if err != nil {
			issue(lint.Error, "réécriture impossible : %v", err)
			continue
		}
		if err := os.WriteFile(full, []byte(updated), 0o644); err != nil {
			return res, err
		}
	}
	return res, nil
}

func owner(depot string) string { o, _, _ := strings.Cut(depot, "/"); return o }
func name(depot string) string  { _, n, _ := strings.Cut(depot, "/"); return n }

// Value est une valeur à écrire dans le frontmatter. Raw : écrite telle quelle
// (dates), sinon encodée en YAML (guillemets si nécessaire).
type Value struct {
	Key, Val string
	Raw      bool
}

func (v Value) line() string {
	if v.Val == "" {
		return v.Key + ":"
	}
	if v.Raw {
		return v.Key + ": " + v.Val
	}
	out, err := yaml.Marshal(v.Val)
	if err != nil {
		return v.Key + ": " + v.Val
	}
	return v.Key + ": " + strings.TrimSuffix(string(out), "\n")
}

// SetFields remplace, ligne à ligne, les champs de premier niveau du bloc
// YAML, ou les ajoute avant le `---` de fermeture. Le reste du fichier est
// conservé à l'identique (fins de ligne comprises).
func SetFields(content string, vals []Value) (string, error) {
	nl := "\n"
	if strings.Contains(content, "\r\n") {
		nl = "\r\n"
	}
	lines := strings.Split(content, nl)
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return "", frontmatter.ErrMissing
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return "", frontmatter.ErrUnclosed
	}
	var missing []string
	for _, v := range vals {
		re := regexp.MustCompile(`^` + regexp.QuoteMeta(v.Key) + `\s*:`)
		done := false
		for i := 1; i < end; i++ {
			if re.MatchString(lines[i]) {
				lines[i] = v.line()
				done = true
				break
			}
		}
		if !done {
			missing = append(missing, v.line())
		}
	}
	if len(missing) > 0 {
		lines = append(lines[:end], append(missing, lines[end:]...)...)
	}
	return strings.Join(lines, nl), nil
}
