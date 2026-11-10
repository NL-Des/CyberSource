package sources

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseRealFile(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "..", "60-veille", "sources.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := Parse(f)
	if err != nil {
		t.Fatalf("erreur : %v", err)
	}
	if len(got) != 15 {
		t.Fatalf("%d sources, 15 attendues", len(got))
	}
	kev := got[4]
	if kev.Format != "json" || !strings.HasSuffix(kev.URL, "known_exploited_vulnerabilities.json") {
		t.Errorf("5e source inattendue : %+v", kev)
	}
	if !slices.Equal(got[0].Domains, []string{"vulnerabilites", "veille"}) {
		t.Errorf("domaines de la 1re source : %v", got[0].Domains)
	}
}

const head = "# Titre\n\nTexte avant.\n\n| Nom | Organisme | Flux | Format | Langue | Domaines |\n|---|---|---|---|---|---|\n"

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantN   int
		wantErr string // fragment attendu dans l'erreur ("" = pas d'erreur)
	}{
		{"valide", head + "| A | O | https://a.example/feed | rss | fr | veille |\n| B | O | https://b.example/feed | atom | en | veille, web |\n\n## Après\n| hors | tableau |\n", 2, ""},
		{"format inconnu", head + "| A | O | https://a.example/feed | xml | fr | veille |\n", 0, "ligne 7 : format inconnu"},
		{"colonnes", head + "| A | O | https://a.example/feed | rss | fr |\n", 0, "ligne 7 : 5 colonnes"},
		{"url", head + "| A | O | a.example/feed | rss | fr | veille |\n", 0, "ligne 7 : flux invalide"},
		{"langue", head + "| A | O | https://a.example/feed | rss | de | veille |\n", 0, "ligne 7 : langue inconnue"},
		{"domaine", head + "| A | O | https://a.example/feed | rss | fr | magie |\n", 0, "ligne 7 : domaine inconnu"},
		{"sans domaine", head + "| A | O | https://a.example/feed | rss | fr |  |\n", 0, "ligne 7 : aucun domaine"},
		{"deux erreurs", head + "| A | O | https://a.example/feed | xml | fr | veille |\n| B | O | https://b.example/feed | rss | fr | veille |\n| C | O | https://c.example/feed | rss | xx | veille |\n", 0, "ligne 9 : langue"},
		{"sans tableau", "# Rien\n", 0, "tableau introuvable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.input))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("erreur = %v, attendu un message contenant %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if len(got) != tt.wantN {
				t.Fatalf("%d sources, %d attendues", len(got), tt.wantN)
			}
			if got[0].Line != 7 {
				t.Errorf("ligne de la 1re source = %d, attendu 7", got[0].Line)
			}
		})
	}
}
