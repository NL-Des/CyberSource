package textes

import (
	"os"
	"strings"
	"testing"
)

func TestAvecSynonymes(t *testing.T) {
	r := Analyser("politique de mots de passe", true)
	if len(r.Termes) != 2 || r.Termes[0].Texte != "politique" || r.Termes[1].Texte != "mots de passe" || len(r.Termes[1].Alternatives) != 3 {
		t.Fatalf("termes = %+v", r.Termes)
	}
	if strings.Join(r.Synonymes, "|") != "mots de passe → password, passphrase" || strings.Join(r.Ignores, "|") != "de" {
		t.Errorf("synonymes %q, ignorés %q", r.Synonymes, r.Ignores)
	}
	// La forme la plus longue l'emporte ; une expression exacte entière aussi.
	if r := Analyser(`"authentification multifacteur"`, true); len(r.Termes) != 1 || !strings.Contains(strings.Join(r.Synonymes, ""), "mfa") {
		t.Errorf("forme longue : %+v", r)
	}
	// Une expression exacte qui ne correspond qu'en partie reste telle quelle.
	if r := Analyser(`"politique de mot de passe"`, true); len(r.Termes) != 1 || r.Termes[0].Alternatives != nil || r.Synonymes != nil {
		t.Errorf("expression partielle : %+v", r)
	}
	if r := Analyser("mot de passe", false); r.Synonymes != nil || len(r.Termes) != 2 {
		t.Errorf("sans synonymes : %+v", r)
	}

	// Correspondance et poids : la forme écrite pèse plus que la forme ajoutée.
	w := Analyser("pare-feu", true).Termes[0]
	fr, en := Fold("Le pare-feu filtre."), Fold("The firewalls filter.")
	if w.index(fr) < 0 || w.index(en) < 0 || w.index(Fold("rien")) >= 0 {
		t.Errorf("index : %d, %d", w.index(fr), w.index(en))
	}
	if w.poids(fr) != 1 || w.poids(en) != PoidsSynonyme || w.count(fr+" "+en) != 2 {
		t.Errorf("poids : %v, %v", w.poids(fr), w.poids(en))
	}
	if occ := w.occurrences(fr+" "+en, 10); len(occ) != 2 || occ[0] > occ[1] {
		t.Errorf("occurrences = %v", occ)
	}
}

// TestSynonymesLexique : chaque forme de la table figure dans la section 3
// « Termes et variantes » de _conventions/lexique.md, seule source de vérité
// pour un lecteur humain.
func TestSynonymesLexique(t *testing.T) {
	data, err := os.ReadFile("../../../_conventions/lexique.md")
	if err != nil {
		t.Skip("lexique absent :", err)
	}
	s := string(data)
	debut := strings.Index(s, "\n## 3.")
	if debut < 0 {
		t.Fatal("section 3 du lexique introuvable")
	}
	section := s[debut+1:]
	if fin := strings.Index(section, "\n## "); fin >= 0 {
		section = section[:fin]
	}
	section = Fold(section)
	for _, grp := range Synonymes {
		for _, f := range grp {
			if !Exacte(f).trouveDans(section) {
				t.Errorf("forme %q absente de lexique.md §3", f)
			}
		}
	}
}
