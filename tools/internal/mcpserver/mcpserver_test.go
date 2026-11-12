package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const root = "../lint/testdata/repo"

func TestSearch(t *testing.T) {
	all, err := Search(root, Query{})
	if err != nil || all.Total == 0 {
		t.Fatalf("sans filtre : %v, %v", all, err)
	}
	for _, s := range all.Resultats {
		if s.Type == "digest" {
			t.Errorf("digest listé sans type=digest : %s", s.Chemin)
		}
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
	if r, _ := Search(root, Query{Type: "digest"}); r.Total == 0 {
		t.Error("type=digest : aucun résultat")
	}
}

func TestReadAndDigest(t *testing.T) {
	e, err := Read(root, "./10-referentiels/valide.md")
	if err != nil || e.Texte != "Corps." {
		t.Errorf("Read : %+v, %v", e, err)
	}
	for _, p := range []string{"../../../../architecture.md", "README.md", "absent.md"} {
		if _, err := Read(root, p); !errors.Is(err, ErrNotFound) {
			t.Errorf("Read(%q) : err = %v", p, err)
		}
	}
	d, err := LatestDigest(root)
	if err != nil || d.Type != "digest" {
		t.Errorf("LatestDigest : %+v, %v", d, err)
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
	if err != nil || len(tools.Tools) != 3 {
		t.Fatalf("outils : %v, %v", tools, err)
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

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "lire_entree", Arguments: map[string]any{"chemin": "absent.md"}})
	if err != nil || !res.IsError {
		t.Errorf("lire_entree sur un chemin absent : erreur d'outil attendue (%+v, %v)", res, err)
	}
}
