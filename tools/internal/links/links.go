// Package links vérifie que le champ `lien` de chaque entrée répond encore.
package links

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/httpx"
	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/repo"
)

// Réglages réseau.
const (
	Timeout     = 20 * time.Second
	Concurrency = 4
	// Certains sites refusent les clients qui ne ressemblent pas à un navigateur.
	UserAgent = "Mozilla/5.0 (compatible; CyberSource-links/0.1)"
)

// Target est un lien à vérifier.
type Target struct {
	Path string // chemin relatif de l'entrée
	URL  string
}

// Checker vérifie des liens.
type Checker struct {
	Client      *http.Client
	Concurrency int
}

// New renvoie un Checker avec les réglages par défaut.
func New() *Checker {
	return &Checker{Client: &http.Client{Timeout: Timeout}, Concurrency: Concurrency}
}

// Targets lit le champ `lien` des entrées du dépôt. Si only n'est pas vide,
// seule cette entrée (chemin relatif) est retenue. Les entrées sans lien
// (digests) sont ignorées.
func Targets(root, only string) ([]Target, error) {
	paths, err := repo.Entries(root)
	if err != nil {
		return nil, err
	}
	only = filepath.ToSlash(only)
	var out []Target
	found := false
	for _, p := range paths {
		if only != "" && p != only {
			continue
		}
		found = true
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		fm, err := frontmatter.Read(string(data))
		if err != nil {
			continue // signalé par cyber lint
		}
		if u, ok := fm.Scalar("lien"); ok && strings.TrimSpace(u) != "" {
			out = append(out, Target{Path: p, URL: strings.TrimSpace(u)})
		}
	}
	if only != "" && !found {
		return nil, fmt.Errorf("entrée introuvable : %s", only)
	}
	return out, nil
}

// CheckAll vérifie les cibles (au plus Concurrency en parallèle) et renvoie
// les problèmes dans l'ordre des cibles.
func (c *Checker) CheckAll(ctx context.Context, targets []Target) lint.Result {
	issues := make([][]lint.Issue, len(targets))
	sem := make(chan struct{}, max(c.Concurrency, 1))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			issues[i] = c.Check(ctx, t)
		}()
	}
	wg.Wait()
	res := lint.Result{Entries: len(targets)}
	for _, is := range issues {
		res.Issues = append(res.Issues, is...)
	}
	return res
}

// Check vérifie un lien : HEAD, puis GET si HEAD n'aboutit pas (beaucoup de
// serveurs gèrent mal HEAD).
func (c *Checker) Check(ctx context.Context, t Target) []lint.Issue {
	issue := func(s lint.Severity, format string, a ...any) []lint.Issue {
		return []lint.Issue{{Path: t.Path, Severity: s, Message: fmt.Sprintf(format, a...)}}
	}
	resp, err := c.request(ctx, http.MethodHead, t.URL)
	if err != nil || resp.StatusCode < 200 || resp.StatusCode > 299 {
		resp, err = c.request(ctx, http.MethodGet, t.URL)
	}
	if err != nil {
		return issue(lint.Error, "lien injoignable : %v (%s)", err, t.URL)
	}

	switch code := resp.StatusCode; {
	case code >= 200 && code <= 299:
		if final, ok := movedElsewhere(t.URL, resp); ok {
			return issue(lint.Warning, "redirection permanente vers %s : mettre à jour `lien`", final)
		}
		return nil
	case code == http.StatusUnauthorized || code == http.StatusForbidden || code == http.StatusTooManyRequests:
		return issue(lint.Warning, "accès refusé au script (HTTP %s), probablement un filtrage anti-robot : vérifier dans un navigateur (%s)", resp.Status, t.URL)
	default:
		return issue(lint.Error, "lien mort : HTTP %s (%s)", resp.Status, t.URL)
	}
}

// request envoie une requête et referme le corps : seuls le code et la chaîne
// de redirections sont utiles.
func (c *Checker) request(ctx context.Context, method, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := httpx.Do(c.Client, req)
	if err != nil {
		return nil, err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	return resp, nil
}

// movedElsewhere indique si la réponse provient d'une redirection permanente
// (301 ou 308) vers un autre domaine que celui du lien d'origine, et renvoie
// l'URL finale.
func movedElsewhere(orig string, resp *http.Response) (string, bool) {
	permanent := false
	for r := resp.Request; r != nil && r.Response != nil; r = r.Response.Request {
		if c := r.Response.StatusCode; c == http.StatusMovedPermanently || c == http.StatusPermanentRedirect {
			permanent = true
		}
	}
	if !permanent {
		return "", false
	}
	o, err := url.Parse(orig)
	if err != nil {
		return "", false
	}
	final := resp.Request.URL
	if host(o) == host(final) {
		return "", false
	}
	return final.String(), true
}

func host(u *url.URL) string {
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
}
