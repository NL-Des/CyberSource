package mcpserver

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"cybersource/tools/internal/repo"
)

// Jeu de requêtes de référence sur le vrai corpus : il protège le classement
// (poids, pénalités, dédoublonnage, synonymes) contre une régression
// silencieuse. Ignoré si le corpus n'est pas présent.

// maxReponse borne la taille d'une réponse JSON (en caractères) : Claude Code
// rejette une réponse d'outil au-delà d'environ 25 000 tokens.
const maxReponse = 100000

// corpus renvoie la racine du vrai dépôt, ou ignore le test.
func corpus(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	r, err := repo.FindRoot(wd)
	if err != nil {
		t.Skip("corpus absent :", err)
	}
	if _, err := os.Stat(r + "/_textes"); err != nil {
		t.Skip("corpus sans textes intégraux")
	}
	return r
}

// taille vérifie qu'une réponse reste sous maxReponse.
func taille(t *testing.T, nom string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > maxReponse {
		t.Errorf("%s : réponse de %d caractères (maximum %d)", nom, len(b), maxReponse)
	}
}

const rfcDir = "10-referentiels/"

type attenduTexte struct {
	entree  string // entrée du texte attendu
	rang    int    // rang maximal dans Textes (1 = premier)
	section string // si non vide : fragment du titre d'une section renvoyée
	// premiere : si non vide, fragment du titre de la meilleure section.
	premiere string
	// sansBiblio : aucune section « References » parmi les sections renvoyées.
	sansBiblio bool
}

type casReference struct {
	nom     string
	q       Query
	entrees map[string]int // entrée attendue → rang maximal dans Resultats
	textes  []attenduTexte
}

var casReferences = []casReference{
	{nom: "tls", q: Query{Texte: "tls", DansTextes: true},
		entrees: map[string]int{rfcDir + "rfc-8996.md": 5},
		textes: []attenduTexte{
			{entree: rfcDir + "rfc-9325.md", rang: 10, section: "Protocol Versions", sansBiblio: true},
			{entree: "20-guides/recommandations-tls-anssi.md", rang: 10},
		}},
	{nom: "mot de passe entre guillemets", q: Query{Texte: `"mot de passe"`, DansTextes: true, SansSynonymes: true},
		entrees: map[string]int{"20-guides/recommandations-mfa-mots-de-passe-anssi.md": 1},
		textes: []attenduTexte{
			{entree: "20-guides/recommandations-administration-securisee-anssi.md", rang: 10, section: "R35"},
			{entree: "20-guides/recommandations-mfa-mots-de-passe-anssi.md", rang: 1},
		}},
	// Synonymes (A3) : la forme française garde la tête, les RFC remontent.
	{nom: "synonymes mot de passe", q: Query{Texte: `"mot de passe"`, DansTextes: true},
		entrees: map[string]int{"20-guides/recommandations-mfa-mots-de-passe-anssi.md": 3, rfcDir + "rfc-8018.md": 5, rfcDir + "rfc-9106.md": 10},
		textes: []attenduTexte{
			{entree: "20-guides/recommandations-mfa-mots-de-passe-anssi.md", rang: 1},
			{entree: rfcDir + "rfc-8265.md", rang: 10, section: "Password"},
		}},
	{nom: "synonymes pare-feu", q: Query{Texte: "pare-feu", DansTextes: true},
		entrees: map[string]int{"20-guides/politique-filtrage-pare-feu-anssi.md": 1},
		textes:  []attenduTexte{{entree: rfcDir + "rfc-3552.md", rang: 10, section: "Firewall"}}},
	{nom: "synonymes chiffrement", q: Query{Texte: "chiffrement", DansTextes: true},
		textes: []attenduTexte{{entree: "20-guides/mecanismes-cryptographiques-anssi.md", rang: 3}}},
	{nom: "deprecating tls", q: Query{Texte: "deprecating tls", DansTextes: true},
		entrees: map[string]int{rfcDir + "rfc-8996.md": 1, rfcDir + "rfc-9155.md": 3},
		textes: []attenduTexte{
			{entree: rfcDir + "rfc-9325.md", rang: 5, premiere: "Protocol Versions", sansBiblio: true},
			{entree: rfcDir + "rfc-8996.md", rang: 5, premiere: "Introduction", sansBiblio: true},
		}},
	{nom: "mot de passe sans guillemets", q: Query{Texte: "mot de passe", DansTextes: true, SansSynonymes: true},
		entrees: map[string]int{"20-guides/recommandations-mfa-mots-de-passe-anssi.md": 3},
		textes:  []attenduTexte{{entree: "20-guides/recommandations-mfa-mots-de-passe-anssi.md", rang: 3}}},
	{nom: "identifiant collé", q: Query{Texte: "rfc9325"},
		entrees: map[string]int{rfcDir + "rfc-9325.md": 1}},
	{nom: "hygiène", q: Query{Texte: "Hygiène"},
		entrees: map[string]int{"20-guides/guide-hygiene-informatique-anssi.md": 1}},
	{nom: "active directory", q: Query{Texte: "active directory"},
		entrees: map[string]int{"20-guides/recommandations-active-directory-anssi.md": 1}},
	{nom: "pare-feu", q: Query{Texte: "pare-feu", DansTextes: true},
		entrees: map[string]int{"20-guides/politique-filtrage-pare-feu-anssi.md": 1},
		textes: []attenduTexte{
			{entree: "20-guides/recommandations-interconnexion-internet-anssi.md", rang: 3},
			{entree: "20-guides/politique-filtrage-pare-feu-anssi.md", rang: 3},
		}},
	{nom: "journalisation", q: Query{Texte: "journalisation", DansTextes: true},
		entrees: map[string]int{"20-guides/recommandations-journalisation-anssi.md": 1},
		textes:  []attenduTexte{{entree: "20-guides/recommandations-journalisation-anssi.md", rang: 1}}},
	{nom: "password hashing", q: Query{Texte: "password hashing", DansTextes: true},
		entrees: map[string]int{rfcDir + "rfc-9106.md": 1},
		textes:  []attenduTexte{{entree: rfcDir + "rfc-9106.md", rang: 1}}},
	{nom: "dnssec", q: Query{Texte: "dnssec", DansTextes: true},
		entrees: map[string]int{rfcDir + "rfc-9364.md": 5},
		textes:  []attenduTexte{{entree: rfcDir + "rfc-9364.md", rang: 3}}},
	{nom: "ebios", q: Query{Texte: "ebios"},
		entrees: map[string]int{rfcDir + "ebios-risk-manager.md": 1}},
	{nom: "cvss", q: Query{Texte: "cvss"},
		entrees: map[string]int{rfcDir + "cvss-4.md": 1}},
	{nom: "ssh", q: Query{Texte: "ssh"},
		entrees: map[string]int{rfcDir + "rfc-4251.md": 5}},
	{nom: "filtres", q: Query{Texte: "tls", Type: "guide", Langue: "fr"},
		entrees: map[string]int{"20-guides/recommandations-tls-anssi.md": 1}},
	// Requêtes très fréquentes : seule la taille de la réponse compte.
	{nom: "must", q: Query{Texte: "must", DansTextes: true}},
	{nom: "sans filtre", q: Query{}},
	{nom: "page maximale", q: Query{Limite: LimiteMax}},
}

func TestReferenceRecherche(t *testing.T) {
	root := corpus(t)
	for _, c := range casReferences {
		t.Run(c.nom, func(t *testing.T) {
			r, err := Search(root, c.q)
			if err != nil {
				t.Fatal(err)
			}
			taille(t, c.nom, r)
			for chemin, max := range c.entrees {
				rang := 0
				for i, s := range r.Resultats {
					if s.Chemin == chemin {
						rang = i + 1
						break
					}
				}
				if rang == 0 || rang > max {
					t.Errorf("entrée %s : rang %d, attendu ≤ %d (rang 0 = absente de la page)", chemin, rang, max)
				}
			}
			for _, a := range c.textes {
				rang := 0
				var tr TexteResult
				for i, x := range r.Textes {
					if x.Entree == a.entree {
						rang, tr = i+1, x
						break
					}
				}
				if rang == 0 || rang > a.rang {
					t.Errorf("texte %s : rang %d, attendu ≤ %d", a.entree, rang, a.rang)
					continue
				}
				var titres []string
				for _, s := range tr.Sections {
					titres = append(titres, s.Titre)
				}
				if a.section != "" && !strings.Contains(strings.Join(titres, "\n"), a.section) {
					t.Errorf("texte %s : aucune section « %s » parmi %q", a.entree, a.section, titres)
				}
				if a.premiere != "" && (len(titres) == 0 || !strings.Contains(titres[0], a.premiere)) {
					t.Errorf("texte %s : meilleure section %q, attendu « %s »", a.entree, titres, a.premiere)
				}
				if a.sansBiblio {
					for _, ti := range titres {
						if strings.Contains(ti, "References") {
							t.Errorf("texte %s : liste de références renvoyée %q", a.entree, titres)
						}
					}
				}
			}
		})
	}
}

// TestReferenceSection : un numéro seul désigne le chapitre (A2), et le
// glossaire de la RFC 4949 est découpé terme par terme.
func TestReferenceSection(t *testing.T) {
	root := corpus(t)
	out, err := ReadTexte(root, TexteInput{Chemin: rfcDir + "rfc-4949.md", Section: "4", Sommaire: true})
	if err != nil || out.Section == nil || out.Section.Titre != "4. Definitions" {
		t.Fatalf("section \"4\" : %+v, %v", out.Section, err)
	}
	out, err = ReadTexte(root, TexteInput{Chemin: rfcDir + "rfc-4949.md", Section: "strength"})
	if err != nil || out.Section == nil || out.Section.Taille > 2000 {
		t.Errorf("strength : %+v, %v (découpage du glossaire)", out.Section, err)
	}
	out, err = ReadTexte(root, TexteInput{Chemin: rfcDir + "rfc-9325.md", Section: "3.1.1"})
	if err != nil || out.Section == nil || out.Section.Titre != "3.1.1. SSL/TLS Protocol Versions" {
		t.Errorf("section 3.1.1 : %+v, %v", out.Section, err)
	}
}

// TestReferenceLecture borne la taille des sommaires et des sections les plus
// longs.
func TestReferenceLecture(t *testing.T) {
	root := corpus(t)
	for _, in := range []TexteInput{
		{Chemin: rfcDir + "rfc-4949.md"},
		{Chemin: rfcDir + "rfc-9325.md"},
		{Chemin: "_textes/rfc-10073.md"},
	} {
		out, err := ReadTexte(root, in)
		if err != nil {
			t.Errorf("%+v : %v", in, err)
			continue
		}
		taille(t, in.Chemin, out)
	}
}

// TestReferenceRelations : les relations figées d'une RFC et leur inverse
// calculé (A4).
func TestReferenceRelations(t *testing.T) {
	root := corpus(t)
	e, err := Read(root, rfcDir+"rfc-9325.md")
	if err != nil || e.Relations == nil {
		t.Fatalf("rfc-9325 : %+v, %v", e.Relations, err)
	}
	if got := fmt.Sprint(e.Relations.Remplace, e.Relations.MetAJour); !strings.Contains(got, "RFC 7525") || !strings.Contains(got, "RFC 5288") || !strings.Contains(got, "RFC 6066 "+rfcDir+"rfc-6066.md") {
		t.Errorf("relations de la RFC 9325 : %s", got)
	}
	// RFC 9852 et 10015 mettent à jour la RFC 9325 : calculé, non stocké.
	if got := fmt.Sprint(e.Relations.MiseAJourPar); !strings.Contains(got, "RFC 9852") || !strings.Contains(got, "RFC 10015") {
		t.Errorf("mise_a_jour_par de la RFC 9325 : %s", got)
	}
	r, err := Search(root, Query{Texte: "rfc9325"})
	if err != nil || len(r.Resultats) == 0 || r.Resultats[0].Relations == nil {
		t.Errorf("relations absentes de rechercher : %+v, %v", r, err)
	}
}

// TestReferenceExigences : l'outil exigences sur la RFC 9325 (A5).
func TestReferenceExigences(t *testing.T) {
	root := corpus(t)
	out, err := Exigences(root, ExigencesInput{Chemin: rfcDir + "rfc-9325.md", Niveau: "must not"})
	if err != nil || out.Total == 0 {
		t.Fatalf("MUST NOT : %+v, %v", out, err)
	}
	premiere := false
	for _, e := range out.Exigences {
		if !strings.Contains(strings.Join(e.Niveaux, ","), "MUST NOT") {
			t.Errorf("niveau inattendu : %+v", e)
		}
		premiere = premiere || e.Section == "3.1.1" && strings.Contains(e.Phrase, "SSL version 2")
	}
	if !premiere {
		t.Error("« Implementations MUST NOT negotiate SSL version 2 » (§3.1.1) absente")
	}
	taille(t, "exigences 9325", out)
	tout, _ := Exigences(root, ExigencesInput{Chemin: "_textes/rfc-9325.md"})
	sec, _ := Exigences(root, ExigencesInput{Chemin: "_textes/rfc-9325.md", Section: "3.1"})
	mots, _ := Exigences(root, ExigencesInput{Chemin: "_textes/rfc-9325.md", Niveau: "SHOULD", Texte: "cipher"})
	if !(tout.Total > out.Total && sec.Total > 0 && sec.Total < tout.Total && mots.Total > 0 && mots.Total < tout.Total) {
		t.Errorf("filtres : tout %d, MUST NOT %d, §3.1 %d, SHOULD+cipher %d", tout.Total, out.Total, sec.Total, mots.Total)
	}
	if _, err := Exigences(root, ExigencesInput{Chemin: "20-guides/recommandations-tls-anssi.md"}); err == nil {
		t.Error("texte sans annexe : erreur attendue")
	}
}
