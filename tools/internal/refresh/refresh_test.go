package refresh

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cybersource/tools/internal/lint"
)

func TestSetFields(t *testing.T) {
	in := "---\ntitre: X\nversion: \nautre: a\n---\nCorps\n---\nversion: ne pas toucher\n"
	got, err := SetFields(in, []Value{{FieldVersion, "1.10", false}, {FieldDate, "2026-11-01", true}})
	if err != nil {
		t.Fatal(err)
	}
	want := "---\ntitre: X\nversion: \"1.10\"\nautre: a\nderniere_maj: 2026-11-01\n---\nCorps\n---\nversion: ne pas toucher\n"
	if got != want {
		t.Errorf("obtenu :\n%s\nattendu :\n%s", got, want)
	}

	crlf := strings.ReplaceAll(in, "\n", "\r\n")
	got, err = SetFields(crlf, []Value{{FieldVersion, "v2", false}})
	if err != nil || got != strings.Replace(crlf, "version: \r\n", "version: v2\r\n", 1) {
		t.Errorf("CRLF : %q, %v", got, err)
	}

	got, _ = SetFields("---\nversion: v1\n---\n", []Value{{FieldVersion, "", false}})
	if got != "---\nversion:\n---\n" {
		t.Errorf("valeur vide : %q", got)
	}

	if _, err := SetFields("pas de frontmatter", nil); err == nil {
		t.Error("erreur attendue sans frontmatter")
	}
}

func TestRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer jeton" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/repos/acme/outil":
			w.Write([]byte(`{"full_name":"acme/outil","archived":false,"pushed_at":"2026-10-31T23:30:00Z"}`))
		case "/repos/acme/outil/releases/latest":
			w.Write([]byte(`{"tag_name":"v3.2.1"}`))
		case "/repos/acme/vieux":
			w.Write([]byte(`{"full_name":"autre/vieux","archived":true,"pushed_at":"2020-01-01T10:00:00Z"}`))
		case "/repos/acme/a-jour":
			w.Write([]byte(`{"full_name":"acme/a-jour","pushed_at":"2026-01-01T10:00:00Z"}`))
		case "/repos/acme/a-jour/releases/latest":
			w.Write([]byte(`{"tag_name":"1.0"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "architecture.md"), nil, 0o644)
	os.MkdirAll(filepath.Join(root, "40-depots"), 0o755)
	write := func(name, depot, extra string) string {
		p := filepath.Join(root, "40-depots", name)
		os.WriteFile(p, []byte("---\ntitre: T\ntype: depot\ndepot: "+depot+"\n"+extra+"---\nTexte.\n"), 0o644)
		return p
	}
	outil := write("outil.md", "acme/outil", "derniere_maj: \nversion: \n")
	vieux := write("vieux.md", "acme/vieux", "")
	aJour := write("a-jour.md", "acme/a-jour", "derniere_maj: 2026-01-01\nversion: \"1.0\"\n")
	write("absent.md", "acme/absent", "")
	before, _ := os.ReadFile(aJour)

	c := &Client{HTTP: srv.Client(), BaseURL: srv.URL, Token: "jeton"}

	// Simulation : rien n'est écrit.
	res, err := Run(context.Background(), root, c, true)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(outil); strings.Contains(string(data), "v3.2.1") {
		t.Error("--dry-run a écrit le fichier")
	}
	if res.Entries != 4 || len(res.Changes) != 3 {
		t.Errorf("simulation : %d entrées, modifications %v", res.Entries, res.Changes)
	}

	res, err = Run(context.Background(), root, c, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(outil)
	// 23:30 UTC le 31/10 = 1er novembre à Paris.
	if want := "---\ntitre: T\ntype: depot\ndepot: acme/outil\nderniere_maj: 2026-11-01\nversion: v3.2.1\n---\nTexte.\n"; string(data) != want {
		t.Errorf("outil.md :\n%s", data)
	}
	data, _ = os.ReadFile(vieux)
	if !strings.Contains(string(data), "derniere_maj: 2020-01-01\n") || strings.Contains(string(data), "version:") {
		t.Errorf("vieux.md (sans release : version laissée de côté) :\n%s", data)
	}
	if after, _ := os.ReadFile(aJour); string(after) != string(before) {
		t.Errorf("a-jour.md modifié :\n%s", after)
	}

	var msgs []string
	for _, i := range res.Issues {
		msgs = append(msgs, string(i.Severity)+" "+i.Path+" "+i.Message)
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{"archivé", "renommé en autre/vieux", "introuvable"} {
		if !strings.Contains(all, want) {
			t.Errorf("problème %q absent de :\n%s", want, all)
		}
	}
	if (lint.Result{Issues: res.Issues}).Count(lint.Error) != 1 {
		t.Errorf("une seule erreur attendue (dépôt absent) :\n%s", all)
	}
}
