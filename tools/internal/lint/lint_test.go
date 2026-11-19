package lint

import (
	"bytes"
	"sort"
	"strings"
	"testing"
	"time"
)

// now fixe la date du jour des tests au 2026-11-10 (heure de Paris).
var now = time.Date(2026, 11, 10, 12, 0, 0, 0, Paris)

// want décrit un problème attendu : gravité + fragment du message.
type want struct {
	sev  Severity
	frag string
}

func TestCheck(t *testing.T) {
	res, err := Check("testdata/repo", now)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path string
		want []want // liste exhaustive des problèmes attendus
	}{
		{"10-referentiels/valide.md", nil},
		{"10-referentiels/rfc-valide.md", nil},
		{"30-outils/champs-vides.md", nil},
		{"10-referentiels/champ-manquant.md", []want{{Error, "champ obligatoire manquant : `lien`"}}},
		{"20-guides/type-incoherent.md", []want{{Error, "incohérent avec le dossier"}}},
		{"30-outils/domaine-inconnu.md", []want{{Error, `domaine(s) inconnu(s) ["magie"]`}}},
		{"10-referentiels/date-future.md", []want{{Error, "dans le futur"}}},
		{"10-referentiels/date-invalide.md", []want{{Error, "`verifie_le` invalide"}}},
		{"10-referentiels/Nom_Invalide.md", []want{{Error, "nom de fichier invalide"}}},
		{"10-referentiels/lien-invalide.md", []want{{Error, "`lien` invalide"}}},
		{"40-depots/depot-invalide.md", []want{{Error, "`depot` invalide"}}},
		{"50-statuts/champ-inconnu.md", []want{{Warning, "champ inconnu : `niveau`"}}},
		{"10-referentiels/enum-invalides.md", []want{{Error, "`langue` invalide"}, {Error, "`source` invalide"}}},
		{"10-referentiels/type-inconnu.md", []want{{Error, `type inconnu "cours"`}}},
		{"10-referentiels/sans-frontmatter.md", []want{{Error, "frontmatter : le fichier ne commence pas par `---`"}}},
		{"60-veille/hors-type.md", []want{{Error, "ne correspond à aucun type"}}},
	}

	// Fichiers ignorés : racine, _templates, sources.md, .gitkeep.
	if res.Entries != len(tests) {
		t.Errorf("Entries = %d, attendu %d", res.Entries, len(tests))
	}

	byPath := map[string][]Issue{}
	for _, i := range res.Issues {
		byPath[i.Path] = append(byPath[i.Path], i)
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := byPath[tt.path]
			if len(got) != len(tt.want) {
				t.Fatalf("%d problème(s), attendu %d : %v", len(got), len(tt.want), got)
			}
			for _, w := range tt.want {
				found := false
				for _, g := range got {
					if g.Severity == w.sev && strings.Contains(g.Message, w.frag) {
						found = true
					}
				}
				if !found {
					t.Errorf("problème attendu absent : %s %q ; obtenu %v", w.sev, w.frag, got)
				}
			}
		})
	}
}

func TestPrint(t *testing.T) {
	res := Result{Entries: 2, Issues: []Issue{
		{"a.md", Error, "message"},
		{"b.md", Warning, "autre"},
	}}
	var buf bytes.Buffer
	res.Print(&buf)
	wantOut := "a.md: erreur: message\nb.md: avertissement: autre\n2 entrées, 1 erreurs, 1 avertissements\n"
	if buf.String() != wantOut {
		t.Errorf("sortie :\n%s\nattendu :\n%s", buf.String(), wantOut)
	}
}

func TestIssuesSorted(t *testing.T) {
	res, err := Check("testdata/repo", now)
	if err != nil {
		t.Fatal(err)
	}
	if !sort.SliceIsSorted(res.Issues, func(i, j int) bool { return res.Issues[i].Path < res.Issues[j].Path }) {
		t.Error("les problèmes ne sont pas triés par chemin")
	}
}

func TestCheckTextes(t *testing.T) {
	res, err := Check("testdata/repo", now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Textes != 6 {
		t.Errorf("Textes = %d, attendu 6", res.Textes)
	}
	byPath := map[string][]Issue{}
	for _, i := range res.Issues {
		byPath[i.Path] = append(byPath[i.Path], i)
	}
	for _, p := range []string{"_textes/valide.md", "_textes/rfc-valide.md"} {
		if got := byPath[p]; len(got) != 0 {
			t.Errorf("%s : %v", p, got)
		}
	}
	tests := map[string][]want{
		"_textes/orphelin.md": {
			{Error, "aucune entrée à ce chemin"},
			{Error, "`pdf` invalide"},
			{Error, "`converti_le` 2099-01-01 est dans le futur"},
			{Warning, "champ inconnu : `note`"},
		},
		"_textes/mauvais-nom.md": {{Error, "doit porter le nom de son entrée"}},
		"_textes/sans-source.md": {
			{Error, "doit porter le nom de son entrée"},
			{Error, "champ obligatoire manquant : `pdf` ou `texte_source`"},
		},
		"_textes/deux-sources.md": {
			{Error, "doit porter le nom de son entrée"},
			{Error, "`pdf` et `texte_source` sont exclusifs"},
			{Error, "`texte_source` invalide"},
		},
	}
	for p, ws := range tests {
		got := byPath[p]
		if len(got) != len(ws) {
			t.Errorf("%s : %d problème(s), attendu %d : %v", p, len(got), len(ws), got)
		}
		for _, w := range ws {
			found := false
			for _, g := range got {
				if g.Severity == w.sev && strings.Contains(g.Message, w.frag) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s : problème attendu absent : %s %q ; obtenu %v", p, w.sev, w.frag, got)
			}
		}
	}

	var buf bytes.Buffer
	res.Print(&buf)
	if !strings.Contains(buf.String(), ", 6 textes intégraux, ") {
		t.Errorf("résumé sans les textes :\n%s", buf.String())
	}
}
