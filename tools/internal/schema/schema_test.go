package schema

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestFolderType(t *testing.T) {
	tests := []struct {
		path   string
		want   string
		wantOK bool
	}{
		{"10-referentiels/iso-27001.md", "referentiel", true},
		{"20-guides/a.md", "guide", true},
		{"20-guides/sous-dossier/a.md", "guide", true},
		{"30-outils/a.md", "outil", true},
		{"40-depots/a.md", "depot", true},
		{"50-statuts/a.md", "statut", true},
		{"60-veille/autre.md", "", false},
		{"70-inconnu/a.md", "", false},
		{"README.md", "", false},
	}
	for _, tt := range tests {
		got, ok := FolderType(tt.path)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("FolderType(%q) = %q, %v ; attendu %q, %v", tt.path, got, ok, tt.want, tt.wantOK)
		}
	}
}

// section renvoie le texte situé entre le titre `### <name>` et le titre suivant.
func section(t *testing.T, doc, name string) string {
	t.Helper()
	start := strings.Index(doc, "\n### "+name+"\n")
	if start < 0 {
		t.Fatalf("section %q introuvable dans _conventions/frontmatter.md", name)
	}
	rest := doc[start+len(name)+6:]
	if end := strings.Index(rest, "\n#"); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

func sorted(list []string) []string {
	c := slices.Clone(list)
	slices.Sort(c)
	return c
}

// TestSyncArchitecture échoue si les listes codées en dur divergent des
// tableaux Types, Domaines et Champs de _conventions/frontmatter.md.
func TestSyncArchitecture(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "_conventions", "frontmatter.md"))
	if err != nil {
		t.Fatalf("lecture de _conventions/frontmatter.md : %v", err)
	}
	doc := strings.ReplaceAll(string(data), "\r\n", "\n")

	// Types : ligne unique du type `guide` · `referentiel` (…) · …
	var types []string
	for _, part := range strings.Split(section(t, doc, "Types"), "·") {
		if m := regexp.MustCompile("^\\s*`([^`]+)`").FindStringSubmatch(part); m != nil {
			types = append(types, m[1])
		}
	}
	if !slices.Equal(sorted(types), sorted(Types)) {
		t.Errorf("types divergents :\n frontmatter.md  : %v\n schema          : %v", sorted(types), sorted(Types))
	}

	// Domaines : première colonne du tableau.
	var domains []string
	rowRe := regexp.MustCompile("^\\|\\s*`([^`]+)`\\s*\\|")
	for _, line := range strings.Split(section(t, doc, "Domaines"), "\n") {
		if m := rowRe.FindStringSubmatch(line); m != nil {
			domains = append(domains, m[1])
		}
	}
	if !slices.Equal(sorted(domains), sorted(Domains)) {
		t.Errorf("domaines divergents :\n frontmatter.md  : %v\n schema          : %v", sorted(domains), sorted(Domains))
	}

	// Champs : première colonne du tableau (contrôle supplémentaire).
	var fields []string
	for _, line := range strings.Split(section(t, doc, "Champs"), "\n") {
		if m := rowRe.FindStringSubmatch(line); m != nil {
			fields = append(fields, m[1])
		}
	}
	if !slices.Equal(sorted(fields), sorted(KnownFields)) {
		t.Errorf("champs divergents :\n frontmatter.md  : %v\n schema          : %v", sorted(fields), sorted(KnownFields))
	}
}

func TestContainsJoin(t *testing.T) {
	if !Contains(Types, "guide") || Contains(Types, "Guide") || Contains(nil, "") {
		t.Error("Contains")
	}
	if got := Join([]string{"fr", "en"}); got != "`fr`, `en`" {
		t.Errorf("Join = %q", got)
	}
}
