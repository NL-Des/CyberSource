package veille

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/sources"
)

var today = time.Date(2026, 11, 10, 9, 0, 0, 0, Paris)

func TestWeeks(t *testing.T) {
	w := LastCompleteWeek(today)
	if w.String() != "2026-S45" || w.Period() != "2026-11-02 → 2026-11-08" {
		t.Errorf("dernière semaine complète = %s (%s)", w, w.Period())
	}
	// Un lundi à 00:30 : la semaine qui vient de finir est la précédente.
	if got := LastCompleteWeek(time.Date(2026, 11, 9, 0, 30, 0, 0, Paris)); got.String() != "2026-S45" {
		t.Errorf("lundi 00:30 → %s", got)
	}
	// Dimanche 23:00 : la semaine en cours n'est pas finie.
	if got := LastCompleteWeek(time.Date(2026, 11, 8, 23, 0, 0, 0, Paris)); got.String() != "2026-S44" {
		t.Errorf("dimanche 23:00 → %s", got)
	}

	tests := []struct {
		in, period string
		wantErr    bool
	}{
		{"2026-S45", "2026-11-02 → 2026-11-08", false},
		{"2026-S01", "2025-12-29 → 2026-01-04", false},
		{"2026-S53", "2026-12-28 → 2027-01-03", false}, // 2026 a 53 semaines
		{"2025-S53", "", true},
		{"2026-S00", "", true},
		{"2026-45", "", true},
		{"26-S45", "", true},
	}
	for _, tt := range tests {
		w, err := ParseWeek(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseWeek(%q) : err = %v", tt.in, err)
			continue
		}
		if !tt.wantErr && (w.String() != tt.in || w.Period() != tt.period) {
			t.Errorf("ParseWeek(%q) = %s (%s), attendu %s", tt.in, w, w.Period(), tt.period)
		}
	}
}

// newServer sert les fichiers de testdata/ ; /erreur renvoie une 500.
func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua != UserAgent {
			t.Errorf("User-Agent = %q", ua)
		}
		if r.URL.Path == "/erreur" {
			http.Error(w, "panne", http.StatusInternalServerError)
			return
		}
		data, err := os.ReadFile(filepath.Join("testdata", filepath.Base(r.URL.Path)))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func testSources(base string) []sources.Source {
	return []sources.Source{
		{Name: "RSS test", URL: base + "/rss.xml", Format: "rss", Domains: []string{"vulnerabilites", "veille"}},
		{Name: "KEV test", URL: base + "/kev.json", Format: "json", Domains: []string{"vulnerabilites"}},
		{Name: "Atom test", URL: base + "/atom.xml", Format: "atom", Domains: []string{"veille", "gouvernance"}},
		{Name: "Second RSS", URL: base + "/rss-doublon.xml", Format: "rss", Domains: []string{"detection", "veille"}},
		{Name: "Source en panne", URL: base + "/erreur", Format: "rss", Domains: []string{"veille"}},
		{Name: "JSON cassé", URL: base + "/atom.xml", Format: "json", Domains: []string{"veille"}},
	}
}

func fetchTest(t *testing.T) (string, []Result) {
	t.Helper()
	srv := newServer(t)
	f := NewFetcher()
	f.Client = srv.Client()
	f.Client.Timeout = Timeout
	w, _ := ParseWeek("2026-S45")
	res := f.FetchAll(context.Background(), testSources(srv.URL), w)
	Dedup(res)
	return srv.URL, res
}

func titles(items []Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Title)
	}
	return out
}

func TestFetchFilterDedup(t *testing.T) {
	base, res := fetchTest(t)

	// Filtrage par semaine (heure de Paris), élément sans date ignoré.
	got := titles(res[0].Items)
	want := []string{"Dimanche soir, encore dans la semaine", "Lundi 00:30 heure de Paris", "Mercredi, avec [crochets] & <b>"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("RSS : %q, attendu %q", got, want)
	}

	// KEV : format du titre et lien NVD.
	if len(res[1].Items) != 2 {
		t.Fatalf("KEV : %d éléments, 2 attendus", len(res[1].Items))
	}
	kev := res[1].Items[0]
	if kev.Title != "CVE-2026-0001 — Exemple Serveur : Exemple Serveur Improper Authentication Vulnerability" ||
		kev.Link != "https://nvd.nist.gov/vuln/detail/CVE-2026-0001" {
		t.Errorf("KEV : %+v", kev)
	}

	// Atom : repli sur la date de mise à jour ; la date de publication prime ;
	// lien relatif résolu.
	got = titles(res[2].Items)
	want = []string{"Seulement une date de mise à jour", "Lien relatif"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Atom : %q, attendu %q", got, want)
	}
	if res[2].Items[1].Link != base+"/relatif" {
		t.Errorf("lien relatif : %q", res[2].Items[1].Link)
	}

	// Dédoublonnage : l'URL partagée reste dans le premier flux.
	got = titles(res[3].Items)
	if len(got) != 1 || got[0] != "Élément propre au second flux" {
		t.Errorf("second RSS après dédoublonnage : %q", got)
	}

	// Sources en échec.
	if res[4].Err == nil || !strings.Contains(res[4].Err.Error(), "500") {
		t.Errorf("source en panne : err = %v", res[4].Err)
	}
	if res[5].Err == nil || !strings.Contains(res[5].Err.Error(), "JSON KEV illisible") {
		t.Errorf("JSON cassé : err = %v", res[5].Err)
	}
	for i := 0; i < 4; i++ {
		if res[i].Err != nil {
			t.Errorf("%s : erreur inattendue %v", res[i].Source.Name, res[i].Err)
		}
	}
}

func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()
	f := NewFetcher()
	f.Client.Timeout = 50 * time.Millisecond
	w, _ := ParseWeek("2026-S45")
	res := f.FetchAll(context.Background(), []sources.Source{{Name: "lent", URL: srv.URL, Format: "rss"}}, w)
	if res[0].Err == nil || !strings.Contains(res[0].Err.Error(), "délai dépassé") {
		t.Errorf("err = %v", res[0].Err)
	}
}

func TestRender(t *testing.T) {
	_, res := fetchTest(t)
	w, _ := ParseWeek("2026-S45")
	out := Render(w, res, today)

	wantFront := "---\ntitre: Digest 2026-S45\ntype: digest\ndomaines: [veille]\nlangue: fr\nsource: communautaire\nverifie_le: 2026-11-10\nperiode: 2026-11-02 → 2026-11-08\n---\n"
	if !strings.HasPrefix(out, wantFront) {
		t.Fatalf("frontmatter inattendu :\n%s", out)
	}

	// Ordre des sections et classement des sources.
	order := []string{
		"## Alertes et vulnérabilités", "### RSS test", "### KEV test",
		"## Réglementation et gouvernance", "### Atom test",
		"## Défensif", "### Second RSS",
		"## Actualités", emptySection,
		"## À approfondir",
		"## Sources en échec", "Source en panne", "JSON cassé",
	}
	pos := 0
	for _, s := range order {
		i := strings.Index(out[pos:], s)
		if i < 0 {
			t.Fatalf("%q absent ou mal placé dans :\n%s", s, out)
		}
		pos += i + len(s)
	}

	// Éléments du plus récent au plus ancien, format, crochets remplacés par
	// des parenthèses et `<` échappé.
	wantRSS := "### RSS test\n\n" +
		"- [Dimanche soir, encore dans la semaine](https://rss.example/dimanche) — 08/11\n" +
		"- [Mercredi, avec (crochets) & &lt;b>](https://rss.example/partage) — 04/11\n" +
		"- [Lundi 00:30 heure de Paris](https://rss.example/lundi) — 02/11\n"
	if !strings.Contains(out, wantRSS) {
		t.Errorf("bloc RSS attendu :\n%s\ndans :\n%s", wantRSS, out)
	}
	if !strings.Contains(out, "- [CVE-2026-0002 — Autre Client : Autre Client Use-After-Free Vulnerability](https://nvd.nist.gov/vuln/detail/CVE-2026-0002) — 08/11\n") {
		t.Errorf("ligne KEV absente :\n%s", out)
	}

	// « À approfondir » reste vide.
	if !strings.Contains(out, "## À approfondir\n\n## Sources en échec") {
		t.Errorf("section « À approfondir » non vide :\n%s", out)
	}

	// Le digest généré passe cyber lint.
	if issues := lint.CheckFile("60-veille/digests/2026-S45.md", out, today); len(issues) > 0 {
		t.Errorf("le digest ne passe pas lint : %v", issues)
	}
}

func TestRenderNoFailure(t *testing.T) {
	w, _ := ParseWeek("2026-S45")
	out := Render(w, nil, today)
	if strings.Contains(out, "Sources en échec") {
		t.Error("section « Sources en échec » présente sans échec")
	}
	if strings.Count(out, emptySection) != len(sections) {
		t.Errorf("chaque section vide doit afficher %q :\n%s", emptySection, out)
	}
	if !strings.HasSuffix(out, "## À approfondir\n") {
		t.Errorf("fin inattendue :\n%s", out)
	}
}

func TestWriteForce(t *testing.T) {
	root := t.TempDir()
	w, _ := ParseWeek("2026-S45")
	p, err := Write(root, w, "v1", false)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "60-veille", "digests", "2026-S45.md"); p != want {
		t.Errorf("chemin = %s, attendu %s", p, want)
	}
	if _, err := Write(root, w, "v2", false); !errors.Is(err, ErrExists) {
		t.Fatalf("écrasement sans force : err = %v, attendu ErrExists", err)
	}
	if data, _ := os.ReadFile(p); string(data) != "v1" {
		t.Errorf("fichier modifié sans force : %q", data)
	}
	if _, err := Write(root, w, "v2", true); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(p); string(data) != "v2" {
		t.Errorf("force sans effet : %q", data)
	}
}

func TestRenderNewsCap(t *testing.T) {
	w, _ := ParseWeek("2026-S45")
	items := func(prefix string) []Item {
		var its []Item
		for i := range newsCap + 2 {
			its = append(its, Item{
				Title: fmt.Sprintf("%s %02d", prefix, i),
				Link:  fmt.Sprintf("https://exemple.test/%s/%d", prefix, i),
				Date:  time.Date(2026, 11, 2, i, 0, 0, 0, Paris),
			})
		}
		return its
	}
	res := []Result{
		{Source: sources.Source{Name: "Presse", Domains: []string{"veille"}}, Items: items("presse")},
		{Source: sources.Source{Name: "Alertes", Domains: []string{"vulnerabilites"}}, Items: items("alerte")},
	}
	out := Render(w, res, today)

	if n := strings.Count(out, "https://exemple.test/presse/"); n != newsCap {
		t.Errorf("Actualités : %d articles, attendu %d", n, newsCap)
	}
	if !strings.Contains(out, "- _… et 2 autres articles._") {
		t.Errorf("ligne « … et 2 autres articles » absente :\n%s", out)
	}
	// Les plus récents sont gardés : les deux plus anciens (00 et 01) disparaissent.
	if strings.Contains(out, "presse 00") || strings.Contains(out, "presse 01") || !strings.Contains(out, "presse 11") {
		t.Errorf("le plafond doit garder les articles les plus récents :\n%s", out)
	}
	if n := strings.Count(out, "https://exemple.test/alerte/"); n != newsCap+2 {
		t.Errorf("Alertes : %d articles, attendu %d (pas de plafond)", n, newsCap+2)
	}
	if strings.Count(out, "autres articles") != 1 {
		t.Errorf("seule la section Actualités doit être plafonnée :\n%s", out)
	}
}
