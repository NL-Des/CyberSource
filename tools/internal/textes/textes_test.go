package textes

import (
	"fmt"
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

	// Par position : le chapitre 1 contient ses sous-sections, pas le chapitre 2.
	_, txt, err := tx.SectionNumero(2)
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

	for _, ref := range []string{"99", "inexistant"} {
		if _, _, err := tx.Section(ref); err == nil {
			t.Errorf("Section(%q) : erreur attendue", ref)
		}
	}
	for _, n := range []int{0, -1, 99} {
		if _, _, err := tx.SectionNumero(n); err == nil {
			t.Errorf("SectionNumero(%d) : erreur attendue", n)
		}
	}

	// Un nombre seul désigne le chapitre, pas la position dans le sommaire :
	// « 2 » renvoie « 2. Journalisation » (n° 5), pas la section n° 2.
	if s, _, err := tx.Section("2"); err != nil || s.Titre != "2. Journalisation" || s.Numero != 5 {
		t.Errorf("Section(\"2\") = %+v, %v ; attendu le chapitre « 2. Journalisation »", s, err)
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
	if err == nil || !strings.Contains(err.Error(), "numero: <n°>") || !strings.Contains(err.Error(), "n° 2 «") || !strings.Contains(err.Error(), "n° 4 «") ||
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
	m := tx.Find(Termes("Multifacteur 12"))
	if len(m) != 1 || m[0].Numero != 3 || !strings.Contains(m[0].Extrait, "multifacteur") {
		t.Fatalf("Find = %+v", m)
	}
	// Les accents du texte n'empêchent pas la correspondance.
	if m := tx.Find(Termes("hygiene")); len(m) != 1 || m[0].Numero != 4 {
		t.Errorf("Find(hygiene) = %+v", m)
	}
	// La recherche porte sur le texte propre : le chapitre 1 ne répète pas R1.
	if m := tx.Find(Termes("robustes")); len(m) != 1 {
		t.Errorf("Find(robustes) = %+v, attendu une seule section", m)
	}
	if m := tx.Find(Termes("absent")); m != nil {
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

func TestFoldEtMots(t *testing.T) {
	if got := Fold("Le  CŒUR,\n\t l'Ætat’"); got != "le coeur, l'aetat'" {
		t.Errorf("Fold = %q", got)
	}
	for q, want := range map[string]string{
		"RFC9325":        "rfc|9325",
		"x509":           "x509",
		"TLS 1.3":        "tls|1.3",
		"sha256 Hygiène": "sha|256|hygiene",
	} {
		if got := strings.Join(Mots(q), "|"); got != want {
			t.Errorf("Mots(%q) = %q, attendu %q", q, got, want)
		}
	}
}

func TestExtraitLigature(t *testing.T) {
	// Les ligatures développées ne décalent pas l'extrait.
	hay := []rune(strings.Repeat("œ", 300) + " système cible")
	if ex := extract(hay, []Terme{{Texte: "systeme"}}); !strings.Contains(ex, "système cible") {
		t.Errorf("extrait = %q", ex)
	}
}

// TestExtraitDense : l'extrait se place sur le passage qui réunit les
// termes, pas sur la première occurrence du premier.
func TestExtraitDense(t *testing.T) {
	remplissage := strings.Repeat("texte sans rapport. ", 40)
	hay := []rune("Le tls apparaît seul ici. " + remplissage + "Ici tls et cipher suites vont ensemble. " + remplissage + "Fin.")
	ex := extract(hay, Termes("tls cipher"))
	if !strings.Contains(ex, "tls et cipher suites") || strings.Contains(ex, "apparaît seul") {
		t.Errorf("extrait = %q", ex)
	}
	// Sans occurrence : le début du texte.
	if ex := extract([]rune("Début. "+remplissage), Termes("absent")); !strings.HasPrefix(ex, "Début.") {
		t.Errorf("extrait sans occurrence = %q", ex)
	}
}

func TestAnalyser(t *testing.T) {
	r := Analyser("politique de mots de passe", false)
	var got []string
	for _, w := range r.Termes {
		got = append(got, w.Texte)
	}
	if strings.Join(got, "|") != "politique|mots|passe" || strings.Join(r.Ignores, "|") != "de|de" {
		t.Errorf("Analyser = %q, ignorés %q", got, r.Ignores)
	}
	// Entre guillemets, rien n'est retiré ; une requête de mots vides seuls est gardée.
	if r := Analyser(`"mot de passe"`, false); len(r.Termes) != 1 || r.Termes[0].Texte != "mot de passe" || r.Ignores != nil {
		t.Errorf("expression exacte : %+v", r)
	}
	if r := Analyser("de la", false); len(r.Termes) != 2 || r.Ignores != nil {
		t.Errorf("mots vides seuls : %+v", r)
	}
}

// TestSansBibliographie : une liste de références n'est renvoyée que si le
// texte ne correspond nulle part ailleurs.
func TestSansBibliographie(t *testing.T) {
	tx := Texte{Chemin: "_textes/x.md", Sections: split("## 1. Introduction\nDeprecating TLS 1.0.\n## 8. References\n- [RFC8996] Deprecating TLS 1.0 and TLS 1.1.\n")}
	m := tx.Find(Termes("deprecating tls"))
	if len(m) != 1 || m[0].Titre != "1. Introduction" {
		t.Errorf("Find = %+v", m)
	}
	tx = Texte{Chemin: "_textes/y.md", Sections: split("## 1. Introduction\nAutre sujet.\n## 8. References\n- [RFC8996] Deprecating TLS 1.0.\n")}
	if m := tx.Find(Termes("deprecating tls")); len(m) != 1 || m[0].Titre != "8. References" {
		t.Errorf("Find (références seules) = %+v", m)
	}
}

func TestBM25(t *testing.T) {
	docs := []Doc{
		{Corps: "tls must tls"},
		{Corps: "must must"},
		{Corps: "must"},
		{Titre: "tls", Corps: "must"},
	}
	c := NewCorpus(Termes("tls must"), docs)
	if c.Correspond(docs[1]) || !c.Correspond(docs[0]) {
		t.Error("Correspond : tous les mots doivent être présents")
	}
	// Le mot rare (tls) pèse plus que le mot présent partout (must).
	if c.Score(docs[0]) <= c.Score(docs[1]) {
		t.Errorf("score tls %.3f ≤ score must %.3f", c.Score(docs[0]), c.Score(docs[1]))
	}
	if NewCorpus(nil, nil).Score(docs[0]) != 0 {
		t.Error("corpus vide : score 0 attendu")
	}
}

func TestChercherClassement(t *testing.T) {
	parse := func(chemin, corps string) Texte {
		tx, err := Parse(chemin, "---\nentree: 10-referentiels/x.md\n---\n"+corps)
		if err != nil {
			t.Fatal(err)
		}
		return tx
	}
	mention := parse("_textes/a.md", "## 1. Divers\n\nUn mot sur TLS parmi beaucoup d'autres choses sans rapport, longuement décrites ici.\n")
	sujet := parse("_textes/b.md", "## 3.1. TLS\n\nTLS : utiliser TLS 1.3.\n\n## 4. Autre\n\nRien.\n\n## 8. Normative References\n\nTLS TLS TLS.\n\n"+
		"## Annexe CyberSource — Exigences BCP 14\n\n### §3.1 TLS\n\n- **E1** TLS MUST.\n")
	r := Chercher([]Texte{mention, sujet}, Termes("tls"), nil)
	if len(r) != 2 || r[0].Chemin != "_textes/b.md" {
		t.Fatalf("classement = %+v", r)
	}
	var titres []string
	for _, m := range r[0].Sections {
		titres = append(titres, m.Titre)
	}
	// Le titre exact passe en tête, la reprise « §3.1 » de l'annexe est
	// écartée, la bibliographie aussi (le texte correspond ailleurs).
	if want := "3.1. TLS"; strings.Join(titres, "|") != want {
		t.Errorf("sections = %q, attendu %q", titres, want)
	}
	if r[0].Total != 3 {
		t.Errorf("Total = %d, attendu 3 (avant dédoublonnage)", r[0].Total)
	}
	// Le bonus multiplie le score d'un texte.
	r = Chercher([]Texte{mention, sujet}, Termes("tls"), func(tx Texte) float64 {
		if tx.Chemin == "_textes/a.md" {
			return 1000
		}
		return 1
	})
	if r[0].Chemin != "_textes/a.md" {
		t.Errorf("bonus ignoré : %+v", r)
	}
	if Chercher([]Texte{sujet}, nil, nil) != nil {
		t.Error("sans mot : nil attendu")
	}
}

func TestSommaireCondense(t *testing.T) {
	var b strings.Builder
	b.WriteString("Préambule.\n\n## A\n\n")
	for i := range 200 {
		fmt.Fprintf(&b, "### Terme %d\n\nDéfinition.\n\n", i)
	}
	b.WriteString("## B\n\n### B1\n\n### B2\n\n### B3\n")
	tx := Texte{Sections: split(b.String())}

	som := tx.Sommaire(-1, 0)
	var got []string
	for _, s := range som.Sections {
		got = append(got, fmt.Sprintf("%s:%d", s.Titre, s.SousSections))
	}
	if !som.Condense || som.Tronque || som.Total != 206 || strings.Join(got, "|") != "Préambule:0|A:200|B:3" {
		t.Errorf("sommaire condensé = %q, %+v", got, som)
	}

	// Sous-sommaire plat de A : paginé par SeuilSommaire.
	som = tx.Sommaire(1, 0)
	if som.Condense || !som.Tronque || som.Suivant != SeuilSommaire || len(som.Sections) != SeuilSommaire || som.Sections[0].Titre != "Terme 0" {
		t.Errorf("page 1 : %d sections, %+v", len(som.Sections), som)
	}
	som = tx.Sommaire(1, som.Suivant)
	if som.Tronque || len(som.Sections) != 50 || som.Sections[49].Titre != "Terme 199" {
		t.Errorf("page 2 : %d sections, tronqué %v", len(som.Sections), som.Tronque)
	}
	if som := tx.Sommaire(1, 999); len(som.Sections) != 0 {
		t.Errorf("au-delà de la fin : %+v", som.Sections)
	}

	// Petit sommaire : inchangé, sans sous_sections.
	if som := tx.Sommaire(202, 0); som.Condense || len(som.Sections) != 3 || som.Sections[0].SousSections != 0 {
		t.Errorf("sous-sommaire de B : %+v", som)
	}
}

func TestPage(t *testing.T) {
	ligne := strings.Repeat("é", 99) + "\n"
	contenu := strings.TrimRight(strings.Repeat(ligne, 700), "\n") // 70 000 caractères
	var pages []string
	dec := 0
	for {
		p, suivant := Page(contenu, dec)
		if len([]rune(p)) > MaxContenu {
			t.Fatalf("page de %d caractères", len([]rune(p)))
		}
		pages = append(pages, p)
		if suivant == 0 {
			break
		}
		dec = suivant
	}
	if len(pages) != 3 || strings.Join(pages, "\n") != contenu {
		t.Errorf("%d pages, recomposition fidèle : %v", len(pages), strings.Join(pages, "\n") == contenu)
	}
	if p, s := Page("court", 0); p != "court" || s != 0 {
		t.Errorf("Page(court) = %q, %d", p, s)
	}
	if p, s := Page("court", 10); p != "" || s != 0 {
		t.Errorf("Page au-delà = %q, %d", p, s)
	}
}

func TestTermes(t *testing.T) {
	str := func(ts []Terme) string {
		var out []string
		for _, x := range ts {
			if x.Exact {
				out = append(out, `"`+x.Texte+`"`)
			} else {
				out = append(out, x.Texte)
			}
		}
		return strings.Join(out, "|")
	}
	for q, want := range map[string]string{
		`"Mot de  passe" ANSSI`:    `"mot de passe"|anssi`,
		"« mot de passe » rfc9325": `"mot de passe"|rfc|9325`,
		"“TLS 1.3”":                `"tls 1.3"`,
		`tls "non fermé`:           `tls|"non ferme"`,
		`"" vide`:                  "vide",
		"sans guillemets":          "sans|guillemets",
	} {
		if got := str(Termes(q)); got != want {
			t.Errorf("Termes(%q) = %s, attendu %s", q, got, want)
		}
	}
}

func TestTermeExact(t *testing.T) {
	tls := Exacte("tls")
	for s, n := range map[string]int{
		"tls":                   1,
		"starttls et tlsa":      0,
		"tls, (tls) et tls1":    2,
		"le tls/dtls puis tls.": 2,
		"":                      0,
	} {
		if got := tls.count(s); got != n {
			t.Errorf("count(%q) = %d, attendu %d", s, got, n)
		}
		if got := tls.index(s) >= 0; got != (n > 0) {
			t.Errorf("index(%q) trouvé = %v", s, got)
		}
	}
	mdp := Exacte("mot de passe")
	if mdp.index("un remot de passe") >= 0 || mdp.index(Fold("Le mot\nde passe")) < 0 {
		t.Error("expression : mots entiers, retour à la ligne toléré")
	}
	// Un mot simple reste une sous-chaîne.
	if (Terme{Texte: "tls"}).count("starttls tlsa") != 2 {
		t.Error("mot simple : sous-chaîne attendue")
	}
}

func TestChercherExpression(t *testing.T) {
	tx, err := Parse("_textes/a.md", "---\nentree: 10-referentiels/x.md\n---\n## 1. Remote\n\nThe remote device de passe.\n\n## 2. Authentification\n\nChoisir un mot\nde passe robuste.\n")
	if err != nil {
		t.Fatal(err)
	}
	// Mots séparés : « mot » est dans « remote », les deux sections répondent.
	if r := tx.Find(Termes("mot de passe")); len(r) != 2 {
		t.Errorf("mots séparés : %+v", r)
	}
	// Expression exacte : seule la vraie, coupée par un retour à la ligne.
	r := tx.Find(Termes(`"mot de passe"`))
	if len(r) != 1 || r[0].Numero != 2 || !strings.Contains(r[0].Extrait, "mot de passe robuste") {
		t.Errorf("expression : %+v", r)
	}
}

func TestTermePluriel(t *testing.T) {
	for expr, cas := range map[string]map[string]bool{
		"mot de passe": {
			"un mot de passe":     true,
			"des mots de passe":   true,
			"les mots des passes": true,
			"un mot\nde passe":    true,
			"un remot de passe":   false,
			"un mot de passeport": false,
		},
		"mots de passe": {"un mot de passe": true, "des mots de passe": true},
		"dns":           {"le dns": true, "les dnss": true, "un dn": false},
		"process":       {"process": true, "proces": false},
		"tls 1.3":       {"tls 1.3": true, "tls 1.3s": false, "tls 1.30": false},
		"x.509":         {"un certificat x.509": true, "x.509s": false},
	} {
		tm := Exacte(expr)
		for s, want := range cas {
			if got := tm.index(Fold(s)) >= 0; got != want {
				t.Errorf("%q dans %q : %v, attendu %v", expr, s, got, want)
			}
		}
	}
	if n := Exacte("clé").count(Fold("une clé, deux clés, la cléf")); n != 2 {
		t.Errorf("count(clé) = %d, attendu 2", n)
	}
}

// TestFenceListe : un bloc de code ouvert en tête d'un élément de liste
// (« 2. ``` », RFC 4949 « strength ») ne doit pas inverser l'état des blocs,
// sinon tous les titres qui suivent sont avalés.
func TestFenceListe(t *testing.T) {
	body := "---\nentree: x\n---\n## Glossaire\n\n### strength\n\n1. Texte.\n\n2. ```\n      # pas un titre\n   ```\n\n### strong\n\nDéfinition.\n\n- ```\n  code\n  ```\n\n### subject\n"
	tx, err := Parse("_textes/x.md", body)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range tx.Sections {
		got = append(got, s.Titre)
	}
	if strings.Join(got, "|") != "Glossaire|strength|strong|subject" {
		t.Errorf("sommaire = %q", got)
	}
	for _, l := range []string{"```", "  ```go", "2. ```", "- ```", "a. ```", "- 1. ```"} {
		if !fenceCode(l) {
			t.Errorf("fenceCode(%q) = false", l)
		}
	}
	for _, l := range []string{"texte ```", "2. texte", "R12 ```"} {
		if fenceCode(l) {
			t.Errorf("fenceCode(%q) = true", l)
		}
	}
}
