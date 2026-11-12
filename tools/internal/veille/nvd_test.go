package veille

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cybersource/tools/internal/sources"
)

// Deux pages de deux CVE ; CVE-2026-0003 est hors semaine.
var nvdPages = map[string]string{
	"0": `{"resultsPerPage":2,"startIndex":0,"totalResults":4,"vulnerabilities":[
	  {"cve":{"id":"CVE-2026-0001","published":"2026-11-03T10:00:00.000",
	    "descriptions":[{"lang":"es","value":"no"},{"lang":"en","value":"Remote   code execution in Exemple."}],
	    "metrics":{"cvssMetricV31":[{"cvssData":{"baseScore":9.8}}]}}},
	  {"cve":{"id":"CVE-2026-0002","published":"2026-11-04T10:00:00.000",
	    "descriptions":[{"lang":"en","value":"` + strings.Repeat("a", 200) + `"}],
	    "metrics":{"cvssMetricV40":[{"cvssData":{"baseScore":9.3}}],"cvssMetricV31":[{"cvssData":{"baseScore":9.0}}]}}}]}`,
	"2": `{"resultsPerPage":2,"startIndex":2,"totalResults":4,"vulnerabilities":[
	  {"cve":{"id":"CVE-2026-0003","published":"2026-11-09T10:00:00.000","descriptions":[],"metrics":{}}},
	  {"cve":{"id":"CVE-2026-0004","published":"2026-11-08T22:00:00.000","descriptions":[],"metrics":{}}}]}`,
}

func TestNVD(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("cvssV3Severity") != "CRITICAL" {
			t.Errorf("filtre de l'URL perdu : %s", r.URL.RawQuery)
		}
		if q.Get("pubStartDate") != "2026-11-01T23:00:00.000+00:00" || q.Get("pubEndDate") != "2026-11-08T22:59:59.999+00:00" {
			t.Errorf("dates : %s → %s", q.Get("pubStartDate"), q.Get("pubEndDate"))
		}
		if r.Header.Get("apiKey") != "cle" {
			t.Errorf("apiKey = %q", r.Header.Get("apiKey"))
		}
		page, ok := nvdPages[q.Get("startIndex")]
		if !ok {
			t.Errorf("startIndex inattendu : %s", q.Get("startIndex"))
		}
		w.Write([]byte(page))
	}))
	t.Cleanup(srv.Close)

	f := NewFetcher()
	f.Client = srv.Client()
	f.NVDKey = "cle"
	w, _ := ParseWeek("2026-S45")
	res := f.FetchAll(context.Background(), []sources.Source{
		{Name: "NVD", URL: srv.URL + "/rest/json/cves/2.0?cvssV3Severity=CRITICAL", Format: "nvd"},
	}, w)
	if res[0].Err != nil {
		t.Fatal(res[0].Err)
	}
	got := titles(res[0].Items)
	if len(got) != 3 {
		t.Fatalf("%d éléments, 3 attendus (0003 hors semaine) : %q", len(got), got)
	}
	if got[0] != "CVE-2026-0001 (CVSS 9.8) — Remote code execution in Exemple." {
		t.Errorf("titre : %q", got[0])
	}
	if !strings.HasPrefix(got[1], "CVE-2026-0002 (CVSS 9.3) — aaa") || !strings.HasSuffix(got[1], "…") {
		t.Errorf("CVSS v4 prioritaire et description tronquée : %q", got[1])
	}
	// 22:00 UTC le dimanche 08/11 = 23:00 à Paris : encore dans la semaine.
	if got[2] != "CVE-2026-0004" || res[0].Items[2].Link != "https://nvd.nist.gov/vuln/detail/CVE-2026-0004" {
		t.Errorf("dernier élément : %q %s", got[2], res[0].Items[2].Link)
	}
}
