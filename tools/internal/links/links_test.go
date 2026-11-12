package links

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cybersource/tools/internal/lint"
)

func TestCheck(t *testing.T) {
	// Deux serveurs : « other » joue le rôle d'un autre domaine.
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(other.Close)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
		case "/mort":
			http.NotFound(w, r)
		case "/robot":
			w.WriteHeader(http.StatusForbidden)
		case "/panne":
			w.WriteHeader(http.StatusInternalServerError)
		case "/sans-head":
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		case "/demenage":
			http.Redirect(w, r, other.URL+"/nouveau", http.StatusMovedPermanently)
		case "/temporaire":
			http.Redirect(w, r, other.URL+"/nouveau", http.StatusFound)
		case "/meme-domaine":
			http.Redirect(w, r, "/ok", http.StatusMovedPermanently)
		}
	}))
	t.Cleanup(srv.Close)

	tests := []struct {
		path string
		want lint.Severity // "" = aucun problème
		msg  string
	}{
		{"/ok", "", ""},
		{"/mort", lint.Error, "lien mort"},
		{"/robot", lint.Warning, "anti-robot"},
		{"/panne", lint.Error, "500"},
		{"/sans-head", "", ""},
		{"/demenage", lint.Warning, other.URL + "/nouveau"},
		{"/temporaire", "", ""},
		{"/meme-domaine", "", ""},
	}
	c := New()
	for _, tt := range tests {
		got := c.Check(context.Background(), Target{Path: "e.md", URL: srv.URL + tt.path})
		if tt.want == "" {
			if len(got) != 0 {
				t.Errorf("%s : problème inattendu %v", tt.path, got)
			}
			continue
		}
		if len(got) != 1 || got[0].Severity != tt.want || !strings.Contains(got[0].Message, tt.msg) {
			t.Errorf("%s : obtenu %v, attendu %s contenant %q", tt.path, got, tt.want, tt.msg)
		}
	}

	if got := c.Check(context.Background(), Target{Path: "e.md", URL: "http://127.0.0.1:1/"}); len(got) != 1 || got[0].Severity != lint.Error {
		t.Errorf("serveur injoignable : %v", got)
	}
}

func TestTargets(t *testing.T) {
	root := "../lint/testdata/repo"
	all, err := Targets(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("aucune cible")
	}
	for _, tg := range all {
		if strings.HasPrefix(tg.Path, "60-veille/digests/") {
			t.Errorf("digest retenu : %s", tg.Path)
		}
	}
	one, err := Targets(root, "10-referentiels/valide.md")
	if err != nil || len(one) != 1 {
		t.Errorf("--fichier : %v, %v", one, err)
	}
	if _, err := Targets(root, "absent.md"); err == nil {
		t.Error("entrée absente : erreur attendue")
	}
}
