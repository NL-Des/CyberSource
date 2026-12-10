package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const root = "../lint/testdata/repo"

func TestSearch(t *testing.T) {
	all, err := Search(root, Query{})
	if err != nil || all.Total == 0 {
		t.Fatalf("sans filtre : %v, %v", all, err)
	}
	r, _ := Search(root, Query{Texte: "CORPS", Domaines: []string{"gouvernance", "inexistant"}, Type: "referentiel", Source: "officielle", Langue: "fr"})
	found := false
	for _, s := range r.Resultats {
		if s.Chemin == "10-referentiels/valide.md" {
			found = true
		}
	}
	if !found {
		t.Errorf("valide.md non trouvé : %+v", r)
	}

	if r, _ := Search(root, Query{Texte: "corps introuvable-xyz"}); r.Total != 0 {
		t.Errorf("tous les mots doivent être présents : %+v", r)
	}
}

func TestRead(t *testing.T) {
	e, err := Read(root, "./10-referentiels/valide.md")
	if err != nil || e.Texte != "Corps." {
		t.Errorf("Read : %+v, %v", e, err)
	}
	for _, p := range []string{"../../../../architecture.md", "README.md", "absent.md"} {
		if _, err := Read(root, p); !errors.Is(err, ErrNotFound) {
			t.Errorf("Read(%q) : err = %v", p, err)
		}
	}
}

// TestProtocol vérifie les outils de bout en bout, via un transport en mémoire.
func TestProtocol(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := New(root).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 4 {
		t.Fatalf("outils : %v, %v", tools, err)
	}
	for _, tool := range tools.Tools {
		a := tool.Annotations
		if tool.Title == "" || a == nil || !a.ReadOnlyHint || !a.IdempotentHint || a.OpenWorldHint == nil || *a.OpenWorldHint {
			t.Errorf("annotations de %s : %+v", tool.Name, a)
		}
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "rechercher", Arguments: map[string]any{"domaines": []string{"gouvernance"}}})
	if err != nil || res.IsError {
		t.Fatalf("rechercher : %+v, %v", res, err)
	}
	var sr SearchResult
	data, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(data, &sr); err != nil || sr.Total == 0 {
		t.Errorf("rechercher : %s, %v", data, err)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "lire_texte", Arguments: map[string]any{"chemin": "10-referentiels/valide.md", "numero": 1}})
	if err != nil || res.IsError {
		t.Fatalf("lire_texte : %+v, %v", res, err)
	}
	var to TexteOutput
	data, _ = json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(data, &to); err != nil || to.Contenu != "Texte." {
		t.Errorf("lire_texte : %s, %v", data, err)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "lire_entree", Arguments: map[string]any{"chemin": "absent.md"}})
	if err != nil || !res.IsError {
		t.Errorf("lire_entree sur un chemin absent : erreur d'outil attendue (%+v, %v)", res, err)
	}
}

func TestTextes(t *testing.T) {
	// texte_integral est renseigné quand _textes/<même nom> existe.
	e, err := Read(root, "10-referentiels/valide.md")
	if err != nil || e.TexteIntegral != "_textes/valide.md" {
		t.Errorf("texte_integral : %q, %v", e.TexteIntegral, err)
	}

	// Sommaire, par le chemin du texte ou celui de l'entrée.
	for _, c := range []string{"_textes/valide.md", "10-referentiels/valide.md"} {
		out, err := ReadTexte(root, TexteInput{Chemin: c})
		if err != nil || len(out.Sommaire) != 1 || out.Sommaire[0].Titre != "Titre" || out.Contenu != "" {
			t.Errorf("sommaire de %s : %+v, %v", c, out, err)
		}
	}
	// Section par titre.
	out, err := ReadTexte(root, TexteInput{Chemin: "_textes/valide.md", Section: "titre"})
	if err != nil || out.Section == nil || out.Contenu != "Texte." || out.Sommaire != nil {
		t.Errorf("section : %+v, %v", out, err)
	}
	for _, in := range []TexteInput{
		{Chemin: "20-guides/type-incoherent.md"},                   // entrée sans texte
		{Chemin: "_textes/../architecture.md"},                     // hors de _textes
		{Chemin: "_textes/valide.md", Section: "99"},               // section absente
		{Chemin: "_textes/valide.md", Numero: 99},                  // position absente
		{Chemin: "_textes/valide.md", Numero: 1, Section: "titre"}, // exclusifs
	} {
		if _, err := ReadTexte(root, in); err == nil {
			t.Errorf("ReadTexte(%+v) : erreur attendue", in)
		}
	}

	// Recherche dans les textes : seulement avec dans_textes, et filtrée par l'entrée.
	r, err := Search(root, Query{Texte: "TEXTE", DansTextes: true})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tr := range r.Textes {
		if tr.Entree == "10-referentiels/absent.md" {
			t.Errorf("texte rattaché à une entrée absente renvoyé : %+v", tr)
		}
		if tr.Chemin == "_textes/valide.md" && len(tr.Sections) == 1 && tr.Sections[0].Extrait != "" {
			found = true
		}
	}
	if !found {
		t.Errorf("dans_textes : _textes/valide.md absent : %+v", r.Textes)
	}
	if r, _ := Search(root, Query{Texte: "texte"}); r.Textes != nil {
		t.Errorf("sans dans_textes : %+v", r.Textes)
	}
	if r, _ := Search(root, Query{Texte: "texte", DansTextes: true, Type: "guide"}); len(r.Textes) != 0 {
		t.Errorf("le filtre de type doit s'appliquer à l'entrée du texte : %+v", r.Textes)
	}
}

func TestSearchAccents(t *testing.T) {
	// « Corps. » est trouvé avec des accents ou des majuscules dans la requête.
	r, _ := Search(root, Query{Texte: "CÔRPS", Type: "referentiel"})
	if r.Total == 0 {
		t.Error("recherche insensible aux accents : aucun résultat")
	}
}

func TestSearchPagination(t *testing.T) {
	all, _ := Search(root, Query{})
	if all.Total < 3 || all.Tronque {
		t.Fatalf("sans filtre : total %d, tronqué %v", all.Total, all.Tronque)
	}
	var vus []string
	for dec := 0; dec < all.Total; dec += 2 {
		r, err := Search(root, Query{Limite: 2, Decalage: dec})
		if err != nil || r.Total != all.Total || len(r.Resultats) > 2 {
			t.Fatalf("page %d : %+v, %v", dec, r, err)
		}
		if fin := dec+2 >= all.Total; r.Tronque == fin || (!fin && !strings.Contains(r.Suite, fmt.Sprintf("decalage: %d", dec+2))) {
			t.Errorf("page %d : tronque %v, suite %q", dec, r.Tronque, r.Suite)
		}
		for _, s := range r.Resultats {
			vus = append(vus, s.Chemin)
		}
	}
	if len(vus) != all.Total {
		t.Errorf("pages : %d résultats vus sur %d", len(vus), all.Total)
	}
	if r, _ := Search(root, Query{Decalage: 999}); r.Resultats == nil || len(r.Resultats) != 0 {
		t.Errorf("au-delà de la fin : %+v", r.Resultats)
	}
	if r, _ := Search(root, Query{Limite: 999}); len(r.Resultats) != min(all.Total, LimiteMax) {
		t.Errorf("limite plafonnée : %d", len(r.Resultats))
	}
}

func TestSearchClassement(t *testing.T) {
	// « rfc1 » est coupé en « rfc 1 » ; l'entrée dont le titre ou le chemin
	// contient les mots sort en tête.
	r, err := Search(root, Query{Texte: "rfc1"})
	if err != nil || r.Total == 0 || !strings.Contains(r.Resultats[0].Chemin, "rfc") {
		t.Errorf("rfc1 : %+v, %v", r, err)
	}
}

func TestTexteSommaireDeSection(t *testing.T) {
	out, err := ReadTexte(root, TexteInput{Chemin: "_textes/valide.md", Numero: 1, Sommaire: true})
	if err != nil || out.Section == nil || out.Contenu != "" || out.Sommaire == nil || len(out.Sommaire) != 0 || out.Tronque {
		t.Errorf("sommaire d'une section sans sous-section : %+v, %v", out, err)
	}
	out, err = ReadTexte(root, TexteInput{Chemin: "_textes/valide.md", Numero: 1, Decalage: 999})
	if err != nil || out.Contenu != "" || out.Tronque {
		t.Errorf("contenu au-delà de la fin : %+v, %v", out, err)
	}
}
