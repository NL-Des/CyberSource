package textes

import (
	"strings"
	"testing"
)

func TestExigences(t *testing.T) {
	body := "---\nentree: x\n---\n## 3. Recommendations\n\nTexte.\n\n## " + TitreAnnexeExigences + "\n\n### §3.1 Versions\n\n" +
		"- **E1** · MUST NOT · §3.1 — Implementations MUST NOT negotiate SSL version 2.\n" +
		"- **E2** · MUST, SHOULD NOT · §3.1.1 — A MUST and a SHOULD NOT about cipher suites.\n\n### §3.10 Autre\n\n" +
		"- **E3** · SHOULD · §3.10 — Tableau :\n\n  | a | b |\n  | --- | --- |\n  | x | SHOULD |\n" +
		"- **E4** · RECOMMENDED · §APPENDIX B - Point — It is RECOMMENDED.\n"
	tx, err := Parse("_textes/x.md", body)
	if err != nil {
		t.Fatal(err)
	}
	ex := tx.Exigences()
	if len(ex) != 4 || ex[1].ID != "E2" || strings.Join(ex[1].Niveaux, "|") != "MUST|SHOULD NOT" || ex[1].Section != "3.1.1" || ex[3].Section != "APPENDIX B - Point" {
		t.Fatalf("exigences = %+v", ex)
	}
	if !strings.Contains(ex[2].Phrase, "| x | SHOULD |") {
		t.Errorf("tableau non rattaché : %q", ex[2].Phrase)
	}
	garde := func(f FiltreExigences) string {
		var ids []string
		for _, e := range ex {
			if f.Garde(e) {
				ids = append(ids, e.ID)
			}
		}
		return strings.Join(ids, ",")
	}
	for f, want := range map[*FiltreExigences]string{
		{Niveau: "must"}:                        "E2",
		{Niveau: "MUST  NOT"}:                   "E1",
		{Section: "3.1"}:                        "E1,E2",
		{Section: "§3.1.1."}:                    "E2",
		{Section: "appendix b"}:                 "E4",
		{Termes: Termes("cipher")}:              "E2",
		{Niveau: "SHOULD", Termes: Termes("x")}: "E3",
		{}:                                      "E1,E2,E3,E4",
	} {
		if got := garde(*f); got != want {
			t.Errorf("%+v : %s, attendu %s", *f, got, want)
		}
	}
	if (Texte{}).Exigences() != nil {
		t.Error("sans annexe : nil attendu")
	}
}
