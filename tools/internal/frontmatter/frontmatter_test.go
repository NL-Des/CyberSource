package frontmatter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRead(t *testing.T) {
	tests := []struct {
		file      string
		wantErr   error // erreur attendue précise (nil = pas de contrôle précis)
		wantFail  bool
		wantTitre string
		wantDate  string
	}{
		{file: "valide.md", wantTitre: "Entrée valide", wantDate: "2026-11-10"},
		{file: "crlf.md", wantTitre: "Fin de ligne Windows", wantDate: "2026-11-10"},
		{file: "sans-frontmatter.md", wantFail: true, wantErr: ErrMissing},
		{file: "non-ferme.md", wantFail: true, wantErr: ErrUnclosed},
		{file: "yaml-invalide.md", wantFail: true},
		{file: "pas-un-dictionnaire.md", wantFail: true},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			fm, err := Read(string(data))
			if tt.wantFail {
				if err == nil {
					t.Fatal("erreur attendue, aucune obtenue")
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur %v, attendu %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got, _ := fm.Scalar("titre"); got != tt.wantTitre {
				t.Errorf("titre = %q, attendu %q", got, tt.wantTitre)
			}
			if got, _ := fm.Scalar("verifie_le"); got != tt.wantDate {
				t.Errorf("verifie_le = %q, attendu %q", got, tt.wantDate)
			}
		})
	}
}

func TestIsEmpty(t *testing.T) {
	fm, err := Parse("a: \nb: []\nc: x\nd: [x]\ne: ''\n")
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]bool{"a": true, "b": true, "c": false, "d": false, "e": true, "absent": true} {
		if got := fm.IsEmpty(key); got != want {
			t.Errorf("IsEmpty(%q) = %v, attendu %v", key, got, want)
		}
	}
}

func TestSplitBody(t *testing.T) {
	_, body, err := Split("---\ntitre: x\n---\nCorps\n")
	if err != nil || body != "Corps\n" {
		t.Fatalf("Split : body = %q, err = %v", body, err)
	}
}
