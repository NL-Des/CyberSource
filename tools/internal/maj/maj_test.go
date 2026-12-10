package maj

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	pdfV1 = "%PDF-1.7 version 1"
	pdfV2 = "%PDF-1.7 version 2"
)

// serveur simule les sites officiels : PDF, page HTML à la place d'un PDF,
// 404, releases/latest de GitHub, rfc-index.txt et rfcN.txt.
func serveur(t *testing.T) *httptest.Server {
	t.Helper()
	index, err := os.ReadFile("../rfc/testdata/rfc-index.txt")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/a.pdf", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(pdfV1)) })
	mux.HandleFunc("/b.pdf", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(pdfV2)) })
	mux.HandleFunc("/html.pdf", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>")) })
	refs := func(tags ...string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("service") != "git-upload-pack" {
				http.NotFound(w, r)
				return
			}
			w.Write([]byte("001e# service=git-upload-pack\n0000"))
			for _, t := range tags {
				w.Write([]byte("003f0123456789abcdef0123456789abcdef01234567 refs/tags/" + t + "\n"))
				w.Write([]byte("00420123456789abcdef0123456789abcdef01234567 refs/tags/" + t + "^{}\n"))
			}
			w.Write([]byte("0000"))
		}
	}
	mux.HandleFunc("/OWASP/ASVS.git/info/refs", refs("latest", "v4.0.3_release", "v5.1.0_release", "v5.0.0_release"))
	mux.HandleFunc("/X/Y.git/info/refs", refs("v1", "v0.9", "nightly"))
	mux.HandleFunc("/rfc-index.txt", func(w http.ResponseWriter, r *http.Request) { w.Write(index) })
	mux.HandleFunc("/rfc/rfc9325.txt", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("RFC 9325")) })
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func texte(source, empreinte string) string {
	s := "---\nentree: 20-guides/x.md\n" + source + "\n"
	if empreinte != "" {
		s += "empreinte_pdf: " + empreinte + "\n"
	}
	return s + "converti_le: 2026-11-01\n---\n## A\n\nCorps.\n"
}

// depot crée un dépôt de test avec ses textes et copies locales.
func depot(t *testing.T, fichiers map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, c := range fichiers {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestVerifier(t *testing.T) {
	s := serveur(t)
	e1 := Empreinte([]byte(pdfV1))
	root := depot(t, map[string]string{
		"_textes/a-jour.md":           texte("pdf: "+s.URL+"/a.pdf", e1),
		"_textes/modifie.md":          texte("pdf: "+s.URL+"/b.pdf", e1),
		"_textes/sans.md":             texte("pdf: "+s.URL+"/a.pdf", ""),
		"_textes/absent.md":           texte("pdf: "+s.URL+"/absent.pdf", e1),
		"_textes/html.md":             texte("pdf: "+s.URL+"/html.pdf", e1),
		"_textes/asvs.md":             texte("texte_source: https://github.com/OWASP/ASVS/tree/v5.0.0/5.0/en", ""),
		"_textes/y.md":                texte("texte_source: https://github.com/X/Y/tree/v1/doc", ""),
		"_textes/rfc-9325.md":         texte("texte_source: https://www.rfc-editor.org/rfc/rfc9325.txt", ""),
		"10-referentiels/rfc-9325.md": "---\ntitre: RFC 9325\norganisme: IETF\n---\n",
	})
	var out bytes.Buffer
	b, err := Verifier(Options{Root: root, Client: s.Client(), RFCIndexURL: s.URL + "/rfc-index.txt", GitHubBase: s.URL, Verbeux: true}, &out)
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, attendu := range []string{
		"pdf     a-jour : à jour",
		"pdf     modifie : modifié en ligne",
		"pdf     sans : sans empreinte",
		"pdf     absent : erreur : HTTP 404",
		"pdf     html : erreur : la réponse n'est pas un PDF",
		"github  asvs : nouvelle version publiée, tag v5.1.0_release (texte converti depuis v5.0.0)",
		"github  y : à jour (v1)",
		"rfc     1 RFC dans la base",
	} {
		if !strings.Contains(got, attendu) {
			t.Errorf("absent de la sortie : %q\n%s", attendu, got)
		}
	}
	// a-jour, y, rfc ; modifie, asvs ; sans ; absent, html.
	if b != (Bilan{AJour: 3, Modifies: 2, SansEmpreinte: 1, Erreurs: 2}) {
		t.Errorf("bilan %+v\n%s", b, got)
	}
	if _, err := os.Stat(filepath.Join(root, "_cache", "rfc", "rfc-index.txt")); err != nil {
		t.Errorf("rfc-index.txt non mis en cache : %v", err)
	}

	out.Reset()
	b, _ = Verifier(Options{Root: root, Client: s.Client(), GitHubBase: s.URL, Seulement: FamilleGitHub}, &out)
	if b != (Bilan{AJour: 1, Modifies: 1}) || strings.Contains(out.String(), "y : à jour") || strings.Contains(out.String(), "pdf ") {
		t.Errorf("--seulement github : %+v\n%s", b, out.String())
	}
}

func TestInitialiserEtTelecharger(t *testing.T) {
	s := serveur(t)
	root := depot(t, map[string]string{
		"_textes/x.md":   texte("version_document: \"1.0\"\npdf: "+s.URL+"/b.pdf", ""),
		"_cache/x.pdf":   pdfV1,
		"_textes/rfc.md": texte("texte_source: https://exemple.fr/r.txt", ""),
	})
	var out bytes.Buffer
	if err := Initialiser(root, nil, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	lire := func(p string) string {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	e1 := Empreinte([]byte(pdfV1))
	if got := lire("_textes/x.md"); got != texte("version_document: \"1.0\"\npdf: "+s.URL+"/b.pdf", e1) {
		t.Errorf("empreinte mal placée :\n%s", got)
	}
	if strings.Contains(lire("_textes/rfc.md"), "empreinte_pdf") {
		t.Error("empreinte écrite dans un texte sans pdf")
	}

	// Nouveau PDF accepté : l'ancien est gardé, puis l'empreinte est remplacée.
	if err := Telecharger(Options{Root: root, Client: s.Client(), RFCTexteURL: s.URL + "/rfc/rfc%d.txt"}, []string{"x", "rfc-9325"}, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if lire("_cache/x.pdf") != pdfV2 || lire("_cache/x.ancien.pdf") != pdfV1 || lire("_cache/rfc/rfc9325.txt") != "RFC 9325" {
		t.Error("téléchargements incorrects")
	}
	if err := Initialiser(root, []string{"x"}, &out); err != nil {
		t.Fatal(err)
	}
	if got := lire("_textes/x.md"); strings.Count(got, "empreinte_pdf") != 1 || !strings.Contains(got, Empreinte([]byte(pdfV2))) {
		t.Errorf("empreinte non remplacée :\n%s", got)
	}

	if err := Telecharger(Options{Root: root, Client: s.Client()}, []string{"inconnu", "rfc"}, &out); err == nil {
		t.Error("noms invalides acceptés")
	}
	if err := Initialiser(root, []string{"inconnu"}, &out); err == nil {
		t.Error("nom inconnu accepté par Initialiser")
	}
}

func TestVersion(t *testing.T) {
	for ref, attendu := range map[string][]int{"v5.0.0": {5, 0, 0}, "v5.0.0_release": {5, 0, 0}, "4.10": {4, 10}, "latest": nil} {
		v, ok := version(ref)
		if ok != (attendu != nil) || !slices.Equal(v, attendu) {
			t.Errorf("%s : %v %v", ref, v, ok)
		}
	}
}

func TestNumeroRFC(t *testing.T) {
	for nom, ok := range map[string]bool{"rfc-9325": true, "rfc-0": false, "rfc-9325x": false, "rfc-09325": false, "x": false} {
		if _, got := numeroRFC(nom); got != ok {
			t.Errorf("%s : %v", nom, got)
		}
	}
}
