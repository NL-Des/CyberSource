// Package rfc convertit les RFC au format texte (rfcN.txt) en textes
// intégraux Markdown (`_textes/rfc-N.md`), selon
// _conventions/textes-integraux.md : sans en-tête, sommaire ni pagination,
// avec une annexe qui reprend les exigences BCP 14 mot pour mot.
package rfc

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/textes"
)

// EntriesDir est le dossier des entrées RFC.
const EntriesDir = "10-referentiels"

// IndexFile est le nom de l'index officiel des RFC dans le dossier source.
const IndexFile = "rfc-index.txt"

var entryRe = regexp.MustCompile(`^` + EntriesDir + `/rfc-(\d+)\.md$`)

// Options de la commande `cyber rfc`.
type Options struct {
	Source  string // dossier qui contient rfcN.txt (et rfc-index.txt)
	Sortie  string // dossier d'écriture ; vide pour `_textes/` du dépôt
	Force   bool   // reconvertir les textes existants et accepter les RFC obsolètes
	Numeros []int  // vide : toutes les entrées RFC sans texte
	Now     time.Time
}

// Entrees renvoie les numéros des RFC qui ont une entrée IETF dans la base.
func Entrees(root string) (map[int]bool, error) {
	paths, err := repo.Entries(root)
	if err != nil {
		return nil, err
	}
	out := map[int]bool{}
	for _, p := range paths {
		m := entryRe.FindStringSubmatch(p)
		if m == nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		fm, err := frontmatter.Read(string(data))
		if err != nil {
			continue // cyber lint le signale
		}
		if org, _ := fm.Scalar("organisme"); strings.TrimSpace(org) == "IETF" {
			n, _ := strconv.Atoi(m[1])
			out[n] = true
		}
	}
	return out, nil
}

// Run convertit les RFC demandées. Une ligne par RFC est écrite sur log.
// L'erreur renvoyée signale qu'au moins une RFC a échoué ou a été refusée.
func Run(root string, o Options, log io.Writer) error {
	if o.Source == "" {
		return errors.New("--source manquant : dossier qui contient les rfcN.txt")
	}
	entrees, err := Entrees(root)
	if err != nil {
		return err
	}
	var index map[int]Meta
	if data, err := os.ReadFile(filepath.Join(o.Source, IndexFile)); err == nil {
		index = ParseIndex(string(data))
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	outDir := filepath.Join(root, textes.Dir)
	targets := o.Numeros
	if o.Sortie != "" {
		outDir = o.Sortie
		if len(targets) == 0 {
			return errors.New("--sortie : donner explicitement les numéros des RFC")
		}
	} else {
		if len(targets) == 0 {
			for n := range entrees {
				targets = append(targets, n)
			}
		}
		sort.Ints(targets)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	day := o.Now.In(lint.Paris).Format(time.DateOnly)
	failed := 0
	for _, n := range targets {
		name := fmt.Sprintf("rfc-%d", n)
		fail := func(format string, a ...any) {
			fmt.Fprintf(log, "%s : %s\n", name, fmt.Sprintf(format, a...))
			failed++
		}
		if o.Sortie == "" && !entrees[n] {
			fail("aucune entrée IETF %s/%s.md", EntriesDir, name)
			continue
		}
		dest := filepath.Join(outDir, name+".md")
		if _, err := os.Stat(dest); err == nil && !o.Force && o.Sortie == "" {
			if len(o.Numeros) > 0 {
				fmt.Fprintf(log, "%s : texte existant, ignoré (--force pour reconvertir)\n", name)
			}
			continue
		}
		meta, ok := index[n]
		if ok && meta.Refus() != "" && !o.Force {
			fail("refusée (%s) : seules les RFC en vigueur sont intégrées (--force pour passer outre)", meta.Refus())
			continue
		}
		src, err := os.ReadFile(filepath.Join(o.Source, fmt.Sprintf("rfc%d.txt", n)))
		if err != nil {
			fail("lecture impossible : %v", err)
			continue
		}
		if !ok {
			if index != nil {
				fmt.Fprintf(log, "%s : absente de %s, métadonnées lues dans l'en-tête\n", name, IndexFile)
			}
			meta = metaFromHeader(n, strings.ReplaceAll(string(src), "\r\n", "\n"))
		}
		res := Convert(string(src), ConvertOptions{Meta: meta, ConvertiLe: day, Entrees: entrees})
		if err := os.WriteFile(dest, []byte(res.Markdown), 0o644); err != nil {
			fail("écriture impossible : %v", err)
			continue
		}
		rel := dest
		if r, err := filepath.Rel(root, dest); err == nil && !strings.HasPrefix(r, "..") {
			rel = path.Clean(filepath.ToSlash(r))
		}
		fmt.Fprintf(log, "%s : %s écrit, %d sections, %d exigences\n", name, rel, res.Sections, res.Exigences)
	}
	if failed > 0 {
		return fmt.Errorf("%d RFC non converties", failed)
	}
	return nil
}

// Statut relit rfc-index.txt (dossier source) et signale, pour chaque RFC de
// la base : celles devenues obsolètes ou historiques (à remplacer par leur
// successeur), et celles mises à jour par des RFC absentes de la base (pistes
// d'ajout). Lecture seule. L'erreur renvoyée signale au moins une RFC qui
// n'est plus en vigueur.
func Statut(root, source string, log io.Writer) error {
	if source == "" {
		return errors.New("--source manquant : dossier qui contient rfc-index.txt")
	}
	data, err := os.ReadFile(filepath.Join(source, IndexFile))
	if err != nil {
		return fmt.Errorf("%s illisible : %w", IndexFile, err)
	}
	index := ParseIndex(string(data))
	entrees, err := Entrees(root)
	if err != nil {
		return err
	}
	nums := make([]int, 0, len(entrees))
	for n := range entrees {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	perimees, absentes, pistes := 0, 0, 0
	for _, n := range nums {
		name := fmt.Sprintf("rfc-%d", n)
		meta, ok := index[n]
		if !ok {
			fmt.Fprintf(log, "%s : absente de %s (index plus ancien que la RFC ?)\n", name, IndexFile)
			absentes++
			continue
		}
		if r := meta.Refus(); r != "" {
			fmt.Fprintf(log, "%s : n'est plus en vigueur (%s) : la remplacer par son successeur\n", name, r)
			perimees++
		}
		var hors []string
		for _, m := range meta.MiseAJourPar {
			// Une RFC qui met à jour mais n'est plus en vigueur n'est pas une piste.
			if !entrees[m] && index[m].Refus() == "" {
				hors = append(hors, fmt.Sprintf("RFC %d", m))
			}
		}
		if len(hors) > 0 {
			fmt.Fprintf(log, "%s : mise à jour par %s, absente(s) de la base\n", name, strings.Join(hors, ", "))
			pistes++
		}
	}
	fmt.Fprintf(log, "%d RFC dans la base : %d plus en vigueur, %d absentes de l'index, %d mises à jour par des RFC hors de la base\n", len(nums), perimees, absentes, pistes)
	if perimees > 0 {
		return fmt.Errorf("%d RFC ne sont plus en vigueur", perimees)
	}
	return nil
}
