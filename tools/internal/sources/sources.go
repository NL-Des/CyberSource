// Package sources lit le tableau des flux de veille de 60-veille/sources.md.
package sources

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"cybersource/tools/internal/schema"
)

// Formats : formats de flux acceptés.
var Formats = []string{"rss", "atom", "json", "nvd"}

// header : colonnes attendues, dans l'ordre.
var header = []string{"Nom", "Organisme", "Flux", "Format", "Langue", "Domaines"}

var separatorRe = regexp.MustCompile(`^\|?(\s*:?-+:?\s*\|)+\s*:?-*:?\s*$`)

// Source est un flux de veille.
type Source struct {
	Name      string
	Organisme string
	URL       string
	Format    string
	Lang      string
	Domains   []string
	Line      int // numéro de ligne dans sources.md
}

// splitRow découpe une ligne de tableau Markdown en cellules nettoyées.
func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	cells := strings.Split(line, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

func isHeader(cells []string) bool {
	if len(cells) != len(header) {
		return false
	}
	for i := range header {
		if cells[i] != header[i] {
			return false
		}
	}
	return true
}

// Parse lit le tableau des sources. Tout ce qui est hors du tableau est
// ignoré. Chaque ligne invalide produit une erreur qui indique son numéro.
func Parse(r io.Reader) ([]Source, error) {
	sc := bufio.NewScanner(r)
	var (
		out      []Source
		errs     []error
		inTable  bool
		seenHead bool
		lineNo   int
	)
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if !inTable {
			if strings.HasPrefix(line, "|") && isHeader(splitRow(line)) {
				inTable, seenHead = true, true
			}
			continue
		}
		if !strings.HasPrefix(line, "|") {
			break // fin du tableau
		}
		if separatorRe.MatchString(line) {
			continue
		}
		s, err := parseRow(splitRow(line), lineNo)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, s)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if !seenHead {
		return nil, fmt.Errorf("tableau introuvable : en-tête attendu « %s »", strings.Join(header, " | "))
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return out, nil
}

func parseRow(cells []string, lineNo int) (Source, error) {
	fail := func(format string, a ...any) (Source, error) {
		return Source{}, fmt.Errorf("ligne %d : %s", lineNo, fmt.Sprintf(format, a...))
	}
	if len(cells) != len(header) {
		return fail("%d colonnes, %d attendues (%s)", len(cells), len(header), strings.Join(header, " | "))
	}
	s := Source{
		Name:      cells[0],
		Organisme: cells[1],
		URL:       cells[2],
		Format:    cells[3],
		Lang:      cells[4],
		Line:      lineNo,
	}
	if s.Name == "" {
		return fail("nom vide")
	}
	if u, err := url.Parse(s.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fail("flux invalide %q : attendu une URL absolue http(s)", s.URL)
	}
	if !schema.Contains(Formats, s.Format) {
		return fail("format inconnu %q : valeurs autorisées %s", s.Format, schema.Join(Formats))
	}
	if !schema.Contains(schema.Languages, s.Lang) {
		return fail("langue inconnue %q : valeurs autorisées %s", s.Lang, schema.Join(schema.Languages))
	}
	for _, d := range strings.Split(cells[5], ",") {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if !schema.Contains(schema.Domains, d) {
			return fail("domaine inconnu %q", d)
		}
		s.Domains = append(s.Domains, d)
	}
	if len(s.Domains) == 0 {
		return fail("aucun domaine")
	}
	return s, nil
}
