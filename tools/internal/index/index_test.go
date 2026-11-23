package index

import (
	"strings"
	"testing"
)

const root = "../lint/testdata/repo"

func TestLoad(t *testing.T) {
	entries, err := Load(root)
	if err != nil || len(entries) == 0 {
		t.Fatalf("Load : %d entrées, %v", len(entries), err)
	}
	var valide *Entry
	for i, e := range entries {
		if e.Chemin == "10-referentiels/sans-frontmatter.md" {
			t.Error("entrée sans frontmatter incluse")
		}
		if i > 0 && entries[i-1].Chemin >= e.Chemin {
			t.Errorf("ordre : %s puis %s", entries[i-1].Chemin, e.Chemin)
		}
		if e.Chemin == "10-referentiels/valide.md" {
			valide = &entries[i]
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
