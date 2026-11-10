// Package veille récupère les flux de 60-veille/sources.md et produit le
// digest hebdomadaire.
package veille

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"

	"cybersource/tools/internal/sources"
)

// Réglages réseau imposés par le cahier des charges.
const (
	Timeout     = 20 * time.Second
	Concurrency = 4
	UserAgent   = "CyberSource-veille/0.1"
	maxBody     = 32 << 20 // 32 Mo
)

// Item est un élément de flux retenu pour le digest.
type Item struct {
	Title string
	Link  string
	Date  time.Time
}

// Result est le résultat de la récupération d'une source.
type Result struct {
	Source sources.Source
	Items  []Item
	Err    error // non nil si la source est en échec
}

// Fetcher récupère les flux.
type Fetcher struct {
	Client      *http.Client
	Concurrency int
}

// NewFetcher renvoie un Fetcher avec les réglages par défaut.
func NewFetcher() *Fetcher {
	return &Fetcher{Client: &http.Client{Timeout: Timeout}, Concurrency: Concurrency}
}

// FetchAll récupère toutes les sources (au plus Concurrency en parallèle) et
// ne garde que les éléments de la semaine w. L'ordre des résultats est celui
// des sources. Une source en échec ne bloque pas les autres.
func (f *Fetcher) FetchAll(ctx context.Context, srcs []sources.Source, w Week) []Result {
	results := make([]Result, len(srcs))
	sem := make(chan struct{}, max(f.Concurrency, 1))
	var wg sync.WaitGroup
	for i, s := range srcs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			items, err := f.fetch(ctx, s, w)
			results[i] = Result{Source: s, Items: items, Err: err}
		}()
	}
	wg.Wait()
	return results
}

func (f *Fetcher) fetch(ctx context.Context, s sources.Source, w Week) ([]Item, error) {
	body, err := f.get(ctx, s.URL)
	if err != nil {
		return nil, err
	}
	var items []Item
	if s.Format == "json" {
		items, err = parseKEV(body)
	} else {
		items, err = parseFeed(body, s.URL)
	}
	if err != nil {
		return nil, err
	}
	var kept []Item
	for _, it := range items {
		if w.Contains(it.Date) {
			kept = append(kept, it)
		}
	}
	return kept, nil
}

// get télécharge une URL et renvoie son contenu, avec un message d'erreur
// lisible en cas d'échec.
func (f *Fetcher) get(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := f.Client.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			if uerr.Timeout() {
				return nil, fmt.Errorf("délai dépassé (%s)", f.Client.Timeout)
			}
			return nil, uerr.Err
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("lecture de la réponse : %v", err)
	}
	return data, nil
}

// parseFeed analyse un flux RSS ou Atom. Date : publication, à défaut mise à
// jour ; un élément sans date ou sans lien est ignoré.
func parseFeed(data []byte, base string) ([]Item, error) {
	feed, err := gofeed.NewParser().Parse(strings.NewReader(string(data)))
	if err != nil {
		return nil, fmt.Errorf("flux illisible : %v", err)
	}
	baseURL, _ := url.Parse(base)
	var items []Item
	for _, it := range feed.Items {
		var date *time.Time
		switch {
		case it.PublishedParsed != nil:
			date = it.PublishedParsed
		case it.UpdatedParsed != nil:
			date = it.UpdatedParsed
		default:
			continue
		}
		link := strings.TrimSpace(it.Link)
		if link == "" && len(it.Links) > 0 {
			link = strings.TrimSpace(it.Links[0])
		}
		if link == "" {
			continue
		}
		if u, err := url.Parse(link); err == nil && baseURL != nil {
			link = baseURL.ResolveReference(u).String()
		}
		items = append(items, Item{Title: cleanTitle(it.Title), Link: link, Date: *date})
	}
	return items, nil
}

// kevCatalog : sous-ensemble du catalogue CISA KEV.
type kevCatalog struct {
	Vulnerabilities []struct {
		CveID             string `json:"cveID"`
		VendorProject     string `json:"vendorProject"`
		Product           string `json:"product"`
		VulnerabilityName string `json:"vulnerabilityName"`
		DateAdded         string `json:"dateAdded"`
	} `json:"vulnerabilities"`
}

// parseKEV analyse le catalogue CISA KEV ; dateAdded est lu à minuit, heure
// de Paris.
func parseKEV(data []byte) ([]Item, error) {
	var cat kevCatalog
	if err := json.Unmarshal(data, &cat); err != nil {
		return nil, fmt.Errorf("JSON KEV illisible : %v", err)
	}
	if cat.Vulnerabilities == nil {
		return nil, errors.New("JSON KEV illisible : champ `vulnerabilities` absent")
	}
	var items []Item
	for _, v := range cat.Vulnerabilities {
		d, err := time.ParseInLocation(time.DateOnly, v.DateAdded, Paris)
		if err != nil || v.CveID == "" {
			continue
		}
		items = append(items, Item{
			Title: cleanTitle(fmt.Sprintf("%s — %s %s : %s", v.CveID, v.VendorProject, v.Product, v.VulnerabilityName)),
			Link:  "https://nvd.nist.gov/vuln/detail/" + url.PathEscape(v.CveID),
			Date:  d,
		})
	}
	return items, nil
}

// cleanTitle décode les entités HTML restantes (certains flux les encodent
// deux fois, ex. `&amp;amp;`) et ramène le titre sur une seule ligne.
func cleanTitle(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

// Dedup supprime les éléments dont l'URL a déjà été vue, en parcourant les
// sources dans l'ordre : la première occurrence l'emporte.
func Dedup(results []Result) {
	seen := map[string]bool{}
	for i := range results {
		var kept []Item
		for _, it := range results[i].Items {
			if seen[it.Link] {
				continue
			}
			seen[it.Link] = true
			kept = append(kept, it)
		}
		results[i].Items = kept
	}
}
