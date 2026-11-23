package textes

import (
	"math"
	"strings"
)

// Paramètres usuels de BM25.
const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

// Poids d'une occurrence selon le champ : un mot du titre compte plus qu'un
// mot du corps.
const (
	poidsTitre = 3
	poidsMeta  = 2
)

// Doc est un document à classer. Ses champs sont déjà normalisés par Fold.
type Doc struct {
	Titre string
	Meta  string // organisme, chemin…
	Corps string
}

func (d Doc) contient(w string) bool {
	return strings.Contains(d.Titre, w) || strings.Contains(d.Meta, w) || strings.Contains(d.Corps, w)
}

// tf compte les occurrences de w, pondérées par champ. Le comptage se fait
// par sous-chaîne, comme la correspondance.
func (d Doc) tf(w string) float64 {
	return float64(strings.Count(d.Corps, w)) +
		poidsTitre*float64(strings.Count(d.Titre, w)) +
		poidsMeta*float64(strings.Count(d.Meta, w))
}

func (d Doc) longueur() int { return len(d.Titre) + len(d.Meta) + len(d.Corps) }

// Corpus rassemble les statistiques d'un ensemble de documents pour une
// requête : un mot présent partout (« must ») pèse peu, un mot rare beaucoup.
type Corpus struct {
	mots []string
	df   []int // documents qui contiennent chaque mot
	n    int
	moy  float64 // longueur moyenne d'un document
}

// NewCorpus calcule les statistiques de docs pour mots (déjà normalisés).
func NewCorpus(mots []string, docs []Doc) Corpus {
	c := Corpus{mots: mots, df: make([]int, len(mots)), n: len(docs)}
	total := 0
	for _, d := range docs {
		total += d.longueur()
		for i, w := range mots {
			if d.contient(w) {
				c.df[i]++
			}
		}
	}
	if c.n > 0 {
		c.moy = float64(total) / float64(c.n)
	}
	return c
}

// Correspond indique si d contient tous les mots.
func (c Corpus) Correspond(d Doc) bool {
	for _, w := range c.mots {
		if !d.contient(w) {
			return false
		}
	}
	return true
}

// Score renvoie le score BM25 de d ; 0 sans mot.
func (c Corpus) Score(d Doc) float64 {
	if c.moy == 0 {
		return 0
	}
	norm := bm25K1 * (1 - bm25B + bm25B*float64(d.longueur())/c.moy)
	s := 0.0
	for i, w := range c.mots {
		tf := d.tf(w)
		if tf == 0 {
			continue
		}
		idf := math.Log(1 + (float64(c.n-c.df[i])+0.5)/(float64(c.df[i])+0.5))
		s += idf * tf * (bm25K1 + 1) / (tf + norm)
	}
	return s
}
