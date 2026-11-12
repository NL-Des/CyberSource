package veille

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// nvdDateLayout est le format de date attendu par l'API NVD 2.0.
const nvdDateLayout = "2006-01-02T15:04:05.000-07:00"

// nvdMaxPages borne la pagination (2 000 CVE par page).
const nvdMaxPages = 10

// nvdPage : sous-ensemble d'une réponse de l'API CVE 2.0 de la NVD.
type nvdPage struct {
	ResultsPerPage  int `json:"resultsPerPage"`
	StartIndex      int `json:"startIndex"`
	TotalResults    int `json:"totalResults"`
	Vulnerabilities []struct {
		CVE struct {
			ID           string `json:"id"`
			Published    string `json:"published"`
			Descriptions []struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"descriptions"`
			Metrics map[string][]struct {
				CvssData struct {
					BaseScore float64 `json:"baseScore"`
				} `json:"cvssData"`
			} `json:"metrics"`
		} `json:"cve"`
	} `json:"vulnerabilities"`
}

// fetchNVD interroge l'API NVD sur les CVE publiées pendant la semaine w. Les
// filtres (gravité, mot-clé…) sont ceux de l'URL de sources.md ; les dates de
// publication et la pagination sont ajoutées ici.
func (f *Fetcher) fetchNVD(ctx context.Context, rawURL string, w Week) ([]Item, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("pubStartDate", w.Start.UTC().Format(nvdDateLayout))
	q.Set("pubEndDate", w.End.Add(-time.Millisecond).UTC().Format(nvdDateLayout))
	var header map[string]string
	if f.NVDKey != "" {
		header = map[string]string{"apiKey": f.NVDKey}
	}

	var items []Item
	for page, start := 0, 0; ; page++ {
		if page == nvdMaxPages {
			return nil, fmt.Errorf("plus de %d pages de résultats : resserrer le filtre de l'URL", nvdMaxPages)
		}
		q.Set("startIndex", strconv.Itoa(start))
		u.RawQuery = q.Encode()
		body, err := f.get(ctx, u.String(), header)
		if err != nil {
			return nil, err
		}
		got, p, err := parseNVD(body)
		if err != nil {
			return nil, err
		}
		items = append(items, got...)
		start = p.StartIndex + len(p.Vulnerabilities)
		if len(p.Vulnerabilities) == 0 || start >= p.TotalResults {
			return items, nil
		}
	}
}

// parseNVD analyse une page de l'API NVD. La date de publication est en UTC.
func parseNVD(data []byte) ([]Item, nvdPage, error) {
	var p nvdPage
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, p, fmt.Errorf("JSON NVD illisible : %v", err)
	}
	if p.Vulnerabilities == nil && p.TotalResults > 0 {
		return nil, p, errors.New("JSON NVD illisible : champ `vulnerabilities` absent")
	}
	var items []Item
	for _, v := range p.Vulnerabilities {
		c := v.CVE
		d, err := time.ParseInLocation("2006-01-02T15:04:05.000", c.Published, time.UTC)
		if err != nil || c.ID == "" {
			continue
		}
		title := c.ID
		if score := nvdScore(c.Metrics); score > 0 {
			title += fmt.Sprintf(" (CVSS %.1f)", score)
		}
		if desc := nvdDescription(c.Descriptions); desc != "" {
			title += " — " + desc
		}
		items = append(items, Item{
			Title: cleanTitle(title),
			Link:  "https://nvd.nist.gov/vuln/detail/" + url.PathEscape(c.ID),
			Date:  d,
		})
	}
	return items, p, nil
}

// nvdScore renvoie le score CVSS le plus récent disponible (v4.0, puis v3.1,
// puis v3.0), ou 0.
func nvdScore(m map[string][]struct {
	CvssData struct {
		BaseScore float64 `json:"baseScore"`
	} `json:"cvssData"`
}) float64 {
	for _, k := range []string{"cvssMetricV40", "cvssMetricV31", "cvssMetricV30"} {
		if len(m[k]) > 0 {
			return m[k][0].CvssData.BaseScore
		}
	}
	return 0
}

// nvdDescription renvoie la description anglaise, tronquée à 160 caractères.
func nvdDescription(ds []struct {
	Lang  string `json:"lang"`
	Value string `json:"value"`
}) string {
	for _, d := range ds {
		if d.Lang == "en" {
			s := strings.Join(strings.Fields(d.Value), " ")
			if r := []rune(s); len(r) > 160 {
				s = strings.TrimRight(string(r[:160]), " ,.;:") + "…"
			}
			return s
		}
	}
	return ""
}
