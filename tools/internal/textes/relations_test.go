package textes

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRelations(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	ecrit := func(n int, champs string) {
		c := fmt.Sprintf("---\nentree: 10-referentiels/rfc-%d.md\ntexte_source: https://www.rfc-editor.org/rfc/rfc%d.txt\n%sconverti_le: 2026-11-19\n---\n## Abstract\n\nTexte.\n", n, n, champs)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("rfc-%d.md", n)), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ecrit(9325, "met_a_jour: [RFC 5288, RFC 6066]\nremplace: [RFC 7525]\n")
	ecrit(8996, "met_a_jour: [RFC 7525, RFC 6066]\n")
	ecrit(6066, "")
	rels, err := Relations(root)
	if err != nil {
		t.Fatal(err)
	}
	r := rels["10-referentiels/rfc-9325.md"]
	if fmt.Sprint(r.MetAJour) != "[{RFC 5288 } {RFC 6066 10-referentiels/rfc-6066.md}]" || fmt.Sprint(r.Remplace) != "[{RFC 7525 }]" || r.MiseAJourPar != nil {
		t.Errorf("9325 : %+v", r)
	}
	// L'inverse n'est calculé que pour les RFC de la base.
	if r := rels["10-referentiels/rfc-6066.md"]; fmt.Sprint(r.MiseAJourPar) != "[{RFC 8996 10-referentiels/rfc-8996.md} {RFC 9325 10-referentiels/rfc-9325.md}]" {
		t.Errorf("6066 : %+v", r)
	}
	if _, ok := rels["10-referentiels/rfc-7525.md"]; ok {
		t.Error("7525 hors de la base : aucune relation attendue")
	}
	if NumeroRFC("10-referentiels/rfc-9325.md") != 9325 || NumeroRFC("20-guides/x.md") != 0 {
		t.Error("NumeroRFC")
	}
}
