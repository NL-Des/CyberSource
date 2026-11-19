package textes

import (
	"strings"
	"testing"
)

const root = "testdata/repo"

func load(t *testing.T) Texte {
	t.Helper()
	tx, err := Read(root, "_textes/guide-test.md")
	if err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestSommaire(t *testing.T) {
	tx := load(t)
	if tx.Entree != "20-guides/guide-test.md" || tx.PDF == "" || tx.VersionDocument != "v1.0" || tx.ConvertiLe != "2026-11-12" {
		t.Errorf("métadonnées inattendues : %+v", tx)
	}
	var got []string
	for _, s := range tx.Sections {
		got = append(got, strings.Repeat("#", s.Niveau)+s.Titre)
	}
	want := []string{"Préambule", "##1. Authentification", "###R1 — Mots de passe", "###R2 — Hygiène des comptes", "##2. Journalisation"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("sommaire = %q, attendu %q (le titre du bloc de code doit être ignoré)", got, want)
	}
	for i, s := range tx.Sections {
		if s.Numero != i+1 || s.Taille == 0 {
			t.Errorf("section %d : numéro %d, taille %d", i+1, s.Numero, s.Taille)
		}
	}
}

func TestSection(t *testing.T) {
	tx := load(t)

	// Par numéro : le chapitre 1 contient ses sous-sections, pas le chapitre 2.
	_, txt, err := tx.Section("2")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(txt, "R1 : Utiliser") || !strings.Contains(txt, "R2 : Désactiver") || strings.Contains(txt, "journaux") {
		t.Errorf("section 2 :\n%s", txt)
	}

	// Par titre, sans accents ni casse, correspondance partielle.
	s, txt, err := tx.Section("hygiene des COMPTES")
	if err != nil || s.Numero != 4 || !strings.Contains(txt, "R2") || strings.Contains(txt, "R1 :") {
		t.Errorf("section par titre : %+v, %q, %v", s, txt, err)
	}

	for _, ref := range []string{"0", "99", "inexistant"} {
		if _, _, err := tx.Section(ref); err == nil {
			t.Errorf("Section(%q) : erreur attendue", ref)
		}
	}
}

func TestSectionAmbigue(t *testing.T) {
	tx := Texte{Sections: split(`## Fiche 1 — Piloter
### Pour aller plus loin
Un.
## Fiche 2 — Définir
### Pour aller plus loin
Deux.
## Fiche 20 — Analyse
### R1 — Former
R1 : a.
### R10 — Sauvegarder
R10 : b.
###### PR.DS-11.N1
Première note.
###### PR.DS-11.N1
Seconde note.`)}

	// Titre exact en double : aucune section choisie, les candidates sont listées avec leur parent.
	_, _, err := tx.Section("pour aller plus loin")
	if err == nil || !strings.Contains(err.Error(), "n° 2 «") || !strings.Contains(err.Error(), "n° 4 «") ||
		!strings.Contains(err.Error(), "(dans « Fiche 2 — Définir »)") {
		t.Errorf("titre en double : %v", err)
	}
	if _, _, err := tx.Section("PR.DS-11.N1"); err == nil || !strings.Contains(err.Error(), "2 sections") {
		t.Errorf("identifiant en double : %v", err)
	}

	// L'identifiant exact l'emporte sur la correspondance partielle (Fiche 2 ≠ Fiche 20, R1 ≠ R10).
	for ref, want := range map[string]string{"fiche 2": "Fiche 2 — Définir", "R1": "R1 — Former", "r10": "R10 — Sauvegarder"} {
		if s, _, err := tx.Section(ref); err != nil || s.Titre != want {
			t.Errorf("Section(%q) = %q, %v ; attendu %q", ref, s.Titre, err, want)
		}
	}

	// Correspondance partielle ambiguë : listée, pas choisie.
	if _, _, err := tx.Section("fiche"); err == nil || !strings.Contains(err.Error(), "3 sections") {
		t.Errorf("partielle ambiguë : %v", err)
	}
	if _, _, err := tx.Section("  "); err == nil {
		t.Error("section vide : erreur attendue")
	}
}

func TestFind(t *testing.T) {
	tx := load(t)
	m := tx.Find([]string{Fold("Multifacteur"), "12"})
	if len(m) != 1 || m[0].Numero != 3 || !strings.Contains(m[0].Extrait, "multifacteur") {
		t.Fatalf("Find = %+v", m)
	}
	// Les accents du texte n'empêchent pas la correspondance.
	if m := tx.Find([]string{"hygiene"}); len(m) != 1 || m[0].Numero != 4 {
		t.Errorf("Find(hygiene) = %+v", m)
	}
	// La recherche porte sur le texte propre : le chapitre 1 ne répète pas R1.
	if m := tx.Find([]string{"robustes"}); len(m) != 1 {
		t.Errorf("Find(robustes) = %+v, attendu une seule section", m)
	}
	if m := tx.Find([]string{"absent"}); m != nil {
		t.Errorf("Find(absent) = %+v", m)
	}
}

func TestForEntryAndPaths(t *testing.T) {
	if got := ForEntry(root, "20-guides/guide-test.md"); got != "_textes/guide-test.md" {
		t.Errorf("ForEntry = %q", got)
	}
	if got := ForEntry(root, "20-guides/autre.md"); got != "" {
		t.Errorf("ForEntry sans texte = %q", got)
	}
	ps, err := Paths(root)
	if err != nil || len(ps) != 1 {
		t.Errorf("Paths = %v, %v", ps, err)
	}
	if ps, err := Paths(t.TempDir()); err != nil || ps != nil {
		t.Errorf("Paths sans dossier = %v, %v", ps, err)
	}
}

func TestReadRejectsOutside(t *testing.T) {
	for _, p := range []string{"../architecture.md", "_textes/../20-guides/guide-test.md", "20-guides/guide-test.md", "_textes/x.txt"} {
		if _, err := Read(root, p); err == nil {
			t.Errorf("Read(%q) : erreur attendue", p)
		}
	}
}

func TestParseTexteSource(t *testing.T) {
	tx, err := Parse("_textes/rfc-1.md", "---\nentree: 10-referentiels/rfc-1.md\ntexte_source: https://www.rfc-editor.org/rfc/rfc1.txt\nconverti_le: 2026-11-19\n---\n## 1. Introduction\n\nTexte.\n")
	if err != nil {
		t.Fatal(err)
	}
	if tx.TexteSource != "https://www.rfc-editor.org/rfc/rfc1.txt" || tx.PDF != "" {
		t.Errorf("texte_source = %q, pdf = %q", tx.TexteSource, tx.PDF)
	}
}

func TestSectionNumero(t *testing.T) {
	tx, err := Parse("_textes/rfc-1.md", "---\nentree: 10-referentiels/rfc-1.md\n---\n"+
		"## 3. General\n\n### 3.1. Versions\n\n#### 3.1.1. SSL/TLS\n\nMUST NOT.\n\n#### 3.1.2. DTLS\n\n"+
		"## Annexe CyberSource — Exigences BCP 14\n\n### §3.1.1 SSL/TLS\n\n- **E1** · MUST NOT · §3.1.1 — MUST NOT.\n")
	if err != nil {
		t.Fatal(err)
	}
	for ref, want := range map[string]string{"3.1.1": "3.1.1. SSL/TLS", "3.1": "3.1. Versions", "3.1.1.": "3.1.1. SSL/TLS", "§3.1.1": "§3.1.1 SSL/TLS"} {
		s, _, err := tx.Section(ref)
		if err != nil || s.Titre != want {
			t.Errorf("Section(%q) = %q, %v ; attendu %q", ref, s.Titre, err, want)
		}
	}
}
