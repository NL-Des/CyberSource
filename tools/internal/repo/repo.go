// Package repo localise la racine du dépôt et parcourt les entrées.
package repo

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Marker est le fichier qui identifie la racine du dépôt.
const Marker = "architecture.md"

// SourcesFile est le chemin relatif de la liste des flux de veille.
const SourcesFile = "60-veille/sources.md"

// DigestsDir est le chemin relatif du dossier des digests.
const DigestsDir = "60-veille/digests"

var numberedDir = regexp.MustCompile(`^\d{2}-`)

// FindRoot remonte depuis start jusqu'au dossier qui contient Marker.
func FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, Marker)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("racine introuvable : aucun dossier parent ne contient " + Marker + " (utiliser --root)")
		}
		dir = parent
	}
}

// Entries renvoie les chemins relatifs (séparateur `/`, triés) des fichiers
// `.md` des dossiers numérotés, hors `.gitkeep` et SourcesFile.
func Entries(root string) ([]string, error) {
	top, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, d := range top {
		if !d.IsDir() || !numberedDir.MatchString(d.Name()) {
			continue
		}
		err := filepath.WalkDir(filepath.Join(root, d.Name()), func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				if p != filepath.Join(root, d.Name()) && strings.HasPrefix(e.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(e.Name(), ".md") {
				return nil // .gitkeep et fichiers non Markdown
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if rel == SourcesFile {
				return nil
			}
			out = append(out, rel)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}
