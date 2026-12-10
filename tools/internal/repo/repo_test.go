package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// depot crée un dépôt temporaire avec les fichiers donnés (chemin → contenu).
func depot(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, c := range files {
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

func TestFindRoot(t *testing.T) {
	root := depot(t, map[string]string{Marker: "", "20-guides/a/b/x.md": ""})
	for _, start := range []string{root, filepath.Join(root, "20-guides", "a", "b")} {
		got, err := FindRoot(start)
		if err != nil || got != root {
			t.Errorf("FindRoot(%s) = %q, %v ; attendu %q", start, got, err, root)
		}
	}
	// Chemin relatif : résolu depuis le répertoire courant.
	t.Chdir(filepath.Join(root, "20-guides"))
	if got, err := FindRoot("."); err != nil || got != root {
		t.Errorf("FindRoot(.) = %q, %v", got, err)
	}
	if _, err := FindRoot(t.TempDir()); err == nil || !strings.Contains(err.Error(), "--root") {
		t.Errorf("sans marqueur : %v", err)
	}
}

func TestEntries(t *testing.T) {
	root := depot(t, map[string]string{
		Marker:                        "",
		"README.md":                   "racine : ignoré",
		"10-referentiels/b.md":        "",
		"10-referentiels/a.md":        "",
		"10-referentiels/.gitkeep":    "",
		"10-referentiels/notes.txt":   "pas du Markdown",
		"10-referentiels/.cache/c.md": "dossier caché",
		"20-guides/sous/d.md":         "",
		SourcesFile:                   "flux de veille",
		"_textes/rfc-1.md":            "dossier non numéroté",
		"_templates/guide.md":         "",
	})
	got, err := Entries(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := "10-referentiels/a.md|10-referentiels/b.md|20-guides/sous/d.md"; strings.Join(got, "|") != want {
		t.Errorf("Entries = %q, attendu %q", got, want)
	}
	if _, err := Entries(filepath.Join(root, "absent")); err == nil {
		t.Error("racine absente : erreur attendue")
	}
}
