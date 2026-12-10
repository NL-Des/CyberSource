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

// TestSectionGeante : une section de plus de SeuilGeant caractères hors code
// est signalée ; le même volume en bloc de code ne l'est pas.
func TestSectionGeante(t *testing.T) {
	fm := "---\nentree: 20-guides/x.md\npdf: https://exemple.fr/x.pdf\nconverti_le: 2026-11-01\n---\n"
	entries := map[string]bool{"20-guides/x.md": true}
	prose := strings.Repeat("Une phrase de texte courant.\n", 2000)
	got := CheckTexte("_textes/x.md", fm+"## 1. Court\n\nTexte.\n\n## 2. Long\n\n"+prose, entries, now)
	if len(got) != 1 || got[0].Severity != Warning || !strings.Contains(got[0].Message, "n° 2 « 2. Long »") {
		t.Errorf("section géante non signalée : %v", got)
	}
	code := "## Vecteurs\n\n```\n" + prose + "```\n"
	if got := CheckTexte("_textes/x.md", fm+code, entries, now); len(got) != 0 {
		t.Errorf("bloc de code signalé à tort : %v", got)
	}
}

func TestRelationsRFC(t *testing.T) {
	entries := map[string]bool{"10-referentiels/rfc-1.md": true}
	fm := func(champs string) string {
		return "---\nentree: 10-referentiels/rfc-1.md\ntexte_source: https://www.rfc-editor.org/rfc/rfc1.txt\n" + champs + "converti_le: 2026-11-01\n---\n## Abstract\n"
	}
	if got := CheckTexte("_textes/rfc-1.md", fm("met_a_jour: [RFC 5288, RFC 6066]\nremplace: [RFC 7525]\n"), entries, now); len(got) != 0 {
		t.Errorf("relations valides signalées : %v", got)
	}
	for _, champs := range []string{"met_a_jour: RFC 5288\n", "remplace: [7525]\n", "remplace: []\n"} {
		if got := CheckTexte("_textes/rfc-1.md", fm(champs), entries, now); len(got) != 1 || got[0].Severity != Error {
			t.Errorf("%q : %v", champs, got)
		}
	}
}

// TestEmpreintePDF : `empreinte_pdf` au bon format avec `pdf`, refusée
// sinon.
func TestEmpreintePDF(t *testing.T) {
	entries := map[string]bool{"20-guides/x.md": true}
	ok := "sha256:" + strings.Repeat("ab", 32)
	cas := []struct {
		source, empreinte string
		erreur            bool
	}{
		{"pdf: https://exemple.fr/x.pdf", ok, false},
		{"pdf: https://exemple.fr/x.pdf", "sha256:ABC", true},
		{"pdf: https://exemple.fr/x.pdf", strings.Repeat("ab", 32), true},
		{"texte_source: https://exemple.fr/x.txt", ok, true},
	}
	for _, c := range cas {
		texte := "---\nentree: 20-guides/x.md\n" + c.source + "\nempreinte_pdf: " + c.empreinte + "\nconverti_le: 2026-11-01\n---\n## A\n"
		got := CheckTexte("_textes/x.md", texte, entries, now)
		if c.erreur != (len(got) == 1 && got[0].Severity == Error) || (!c.erreur && len(got) != 0) {
			t.Errorf("%s / %s : %v", c.source, c.empreinte, got)
		}
	}
}

// TestVerifieLeAncien : une vérification de plus de MoisReverification mois
// est signalée par un avertissement, pas une erreur.
func TestVerifieLeAncien(t *testing.T) {
	entree := func(date string) string {
		return "---\ntitre: T\ntype: guide\nlien: https://exemple.fr\ndomaines: [hygiene]\nlangue: fr\nsource: officielle\nverifie_le: " + date + "\n---\nCorps.\n"
	}
	if got := CheckFile("20-guides/x.md", entree("2025-11-10"), now); len(got) != 0 {
		t.Errorf("12 mois pile : %v", got)
	}
	got := CheckFile("20-guides/x.md", entree("2025-11-09"), now)
	if len(got) != 1 || got[0].Severity != Warning || !strings.Contains(got[0].Message, "plus de 12 mois") {
		t.Errorf("plus de 12 mois : %v", got)
	}
}
