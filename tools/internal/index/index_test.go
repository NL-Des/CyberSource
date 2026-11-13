package index

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const root = "../lint/testdata/repo"

func TestBuild(t *testing.T) {
	data, n, err := Build(root, time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var idx Index
	if err := json.Unmarshal(data, &idx); err != nil {
		t.Fatal(err)
	}
	if n != len(idx.Entrees) || n == 0 || idx.GenereLe != "2026-11-10T09:00:00Z" {
		t.Fatalf("n=%d, %d entrées, genere_le=%s", n, len(idx.Entrees), idx.GenereLe)
	}
	var valide *Entry
	for i, e := range idx.Entrees {
		if e.Chemin == "10-referentiels/sans-frontmatter.md" {
			t.Error("entrée sans frontmatter incluse")
		}
		if i > 0 && idx.Entrees[i-1].Chemin >= e.Chemin {
			t.Errorf("ordre : %s puis %s", idx.Entrees[i-1].Chemin, e.Chemin)
		}
		if e.Chemin == "10-referentiels/valide.md" {
			valide = &idx.Entrees[i]
		}
	}
	if valide == nil || valide.Type != "referentiel" || len(valide.Domaines) == 0 || valide.Lien == "" {
		t.Errorf("valide.md mal lu : %+v", valide)
	}
}

func TestCatalogue(t *testing.T) {
	entries, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	cat := string(Catalogue(entries))
	for _, want := range []string{
		"# Catalogue CyberSource",
		"## Référentiels",
		"(10-referentiels/valide.md)",
		"## Par domaine",
	} {
		if !strings.Contains(cat, want) {
			t.Errorf("catalogue sans %q", want)
		}
	}
	if string(Catalogue(entries)) != cat {
		t.Error("catalogue non déterministe")
	}
}

func TestSortByTitle(t *testing.T) {
	list := []Entry{{Titre: "Zeta"}, {Titre: "État"}, {Titre: "alpha"}, {Titre: "Fox"}}
	sortByTitle(list)
	var got []string
	for _, e := range list {
		got = append(got, e.Titre)
	}
	if want := "alpha,État,Fox,Zeta"; strings.Join(got, ",") != want {
		t.Errorf("ordre %v ; attendu %s", got, want)
	}
}
