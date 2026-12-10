package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rfcTestdata contient rfc9325.txt et rfc-index.txt.
const rfcTestdata = "../../internal/rfc/testdata"

const entree9325 = `---
titre: "RFC 9325 — Recommendations for Secure Use of TLS and DTLS (BCP 195)"
type: referentiel
organisme: IETF
lien: https://www.rfc-editor.org/rfc/rfc9325
domaines: [crypto, reseau]
langue: en
source: officielle
verifie_le: 2026-11-19
---
Recommandations TLS.
`

// depot crée un dépôt minimal : le marqueur et l'entrée de la RFC 9325.
func depot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for p, c := range map[string]string{"architecture.md": "", "10-referentiels/rfc-9325.md": entree9325} {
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

// TestChaine : conversion d'une RFC, lint, catalogue, statut, de bout en bout.
func TestChaine(t *testing.T) {
	root := depot(t)
	var out, errb bytes.Buffer

	if code := runRFC([]string{"--root", root, "--source", rfcTestdata, "9325"}, &errb); code != 0 {
		t.Fatalf("rfc : code %d\n%s", code, errb.String())
	}
	texte, err := os.ReadFile(filepath.Join(root, "_textes", "rfc-9325.md"))
	if err != nil || !strings.Contains(string(texte), "remplace: [RFC 7525]") {
		t.Fatalf("texte converti : %v\n%.300s", err, texte)
	}

	if code := runLint([]string{"--root", root}, &out, &errb); code != 0 || !strings.Contains(out.String(), "1 entrées, 1 textes intégraux, 0 erreurs") {
		t.Errorf("lint : code %d\n%s%s", code, out.String(), errb.String())
	}

	errb.Reset()
	if code := runIndex([]string{"--root", root}, &errb); code != 0 {
		t.Fatalf("index : code %d\n%s", code, errb.String())
	}
	if cat, err := os.ReadFile(filepath.Join(root, "catalogue.md")); err != nil || !strings.Contains(string(cat), "RFC 9325") {
		t.Errorf("catalogue : %v\n%s", err, cat)
	}

	errb.Reset()
	if code := runRFC([]string{"--root", root, "--statut", "--source", rfcTestdata}, &errb); code != 0 ||
		!strings.Contains(errb.String(), "1 RFC dans la base : 0 plus en vigueur") {
		t.Errorf("statut : code %d\n%s", code, errb.String())
	}
}

func TestLintErreurs(t *testing.T) {
	root := depot(t)
	if err := os.WriteFile(filepath.Join(root, "10-referentiels", "Mauvais.md"), []byte("sans frontmatter"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := runLint([]string{"--root", root}, &out, &errb); code != 1 || !strings.Contains(out.String(), "Mauvais.md: erreur") {
		t.Errorf("lint avec erreurs : code %d\n%s", code, out.String())
	}
}

// TestArguments : options invalides (code 2) et racine introuvable (code 1).
func TestArguments(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent")
	var out, errb bytes.Buffer
	cas := []struct {
		nom  string
		run  func() int
		code int
	}{
		{"lint option inconnue", func() int { return runLint([]string{"--inconnue"}, &out, &errb) }, 2},
		{"lint racine absente", func() int { return runLint([]string{"--root", absent}, &out, &errb) }, 1},
		{"index option inconnue", func() int { return runIndex([]string{"--inconnue"}, &errb) }, 2},
		{"index racine absente", func() int { return runIndex([]string{"--root", absent}, &errb) }, 1},
		{"mcp option inconnue", func() int { return runMCP([]string{"--inconnue"}, &errb) }, 2},
		{"mcp racine absente", func() int { return runMCP([]string{"--root", absent}, &errb) }, 1},
		{"rfc numéro invalide", func() int { return runRFC([]string{"abc"}, &errb) }, 2},
		{"rfc statut et force", func() int { return runRFC([]string{"--statut", "--force"}, &errb) }, 2},
		{"rfc statut et numéros", func() int { return runRFC([]string{"--statut", "9325"}, &errb) }, 2},
		{"rfc sans source", func() int { return runRFC([]string{"--root", depot(t)}, &errb) }, 1},
		{"rfc statut sans source", func() int { return runRFC([]string{"--root", depot(t), "--statut"}, &errb) }, 1},
	}
	for _, c := range cas {
		if got := c.run(); got != c.code {
			t.Errorf("%s : code %d, attendu %d\n%s", c.nom, got, c.code, errb.String())
		}
	}
}

func TestResolveRoot(t *testing.T) {
	root := depot(t)
	t.Chdir(filepath.Join(root, "10-referentiels"))
	if got, err := resolveRoot(""); err != nil || got != root {
		t.Errorf("resolveRoot depuis un sous-dossier : %q, %v", got, err)
	}
	if got, err := resolveRoot(root); err != nil || got != root {
		t.Errorf("resolveRoot(--root) : %q, %v", got, err)
	}
}

// TestMajOptions : combinaisons d'options refusées avant tout accès réseau.
func TestMajOptions(t *testing.T) {
	root := depot(t)
	for _, args := range [][]string{
		{"--initialiser", "--telecharger", "x"},
		{"--telecharger"},
		{"x"},
		{"--seulement", "ftp"},
		{"--seulement", "pdf", "--initialiser"},
	} {
		var out, errb bytes.Buffer
		if code := runMaj(append([]string{"--root", root}, args...), &out, &errb, nil); code != 2 {
			t.Errorf("%v : code %d, attendu 2\n%s", args, code, errb.String())
		}
	}
	// Dépôt sans texte : rien à vérifier hors RFC, et --seulement pdf évite le réseau.
	var out, errb bytes.Buffer
	if code := runMaj([]string{"--root", root, "--seulement", "pdf"}, &out, &errb, nil); code != 0 || !strings.Contains(out.String(), "bilan : 0 à jour") {
		t.Errorf("code %d\n%s%s", code, out.String(), errb.String())
	}
}
