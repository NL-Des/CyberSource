// Commande cyber : outillage de la base CyberSource.
//
// Utilisation : cd tools && go run ./cmd/cyber <lint|veille> [options]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/sources"
	"cybersource/tools/internal/veille"
)

const usage = `Utilisation : cyber <commande> [options]

Commandes :
  lint     valide le frontmatter de toutes les entrées
  veille   génère le digest hebdomadaire à partir de 60-veille/sources.md

« cyber <commande> -h » affiche les options d'une commande.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var code int
	switch os.Args[1] {
	case "lint":
		code = runLint(os.Args[2:], os.Stdout, os.Stderr)
	case "veille":
		code = runVeille(os.Args[2:], os.Stdout, os.Stderr)
	case "-h", "--help", "help":
		fmt.Fprint(os.Stdout, usage)
	default:
		fmt.Fprintf(os.Stderr, "commande inconnue %q\n\n%s", os.Args[1], usage)
		code = 2
	}
	os.Exit(code)
}

// resolveRoot renvoie --root s'il est fourni, sinon remonte depuis le
// répertoire courant jusqu'au dossier qui contient architecture.md.
func resolveRoot(flagRoot string) (string, error) {
	if flagRoot != "" {
		abs, err := filepath.Abs(flagRoot)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(filepath.Join(abs, repo.Marker)); err != nil {
			return "", fmt.Errorf("--root %s : %s introuvable", flagRoot, repo.Marker)
		}
		return abs, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return repo.FindRoot(wd)
}

func runLint(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "", "racine du dépôt (par défaut : dossier parent qui contient architecture.md)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dir, err := resolveRoot(*root)
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	res, err := lint.Check(dir, time.Now())
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	res.Print(stdout)
	if res.Count(lint.Error) > 0 {
		return 1
	}
	return 0
}

func runVeille(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("veille", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "", "racine du dépôt (par défaut : dossier parent qui contient architecture.md)")
	week := fs.String("semaine", "", "semaine ISO AAAA-Sxx (par défaut : dernière semaine complète)")
	force := fs.Bool("force", false, "écraser le digest s'il existe déjà")
	dryRun := fs.Bool("dry-run", false, "afficher le digest sur la sortie standard sans écrire de fichier")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}

	dir, err := resolveRoot(*root)
	if err != nil {
		return fail(err)
	}
	now := time.Now()
	w := veille.LastCompleteWeek(now)
	if *week != "" {
		if w, err = veille.ParseWeek(*week); err != nil {
			return fail(err)
		}
	}

	// Vérification anticipée : inutile d'interroger les flux si le digest
	// existe déjà et ne peut pas être écrasé.
	if !*dryRun && !*force {
		if _, err := os.Stat(veille.DigestPath(dir, w)); err == nil {
			return fail(fmt.Errorf("%w : %s (il a pu être annoté à la main ; utiliser --force pour l'écraser)",
				veille.ErrExists, veille.DigestPath(dir, w)))
		}
	}

	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(repo.SourcesFile)))
	if err != nil {
		return fail(err)
	}
	srcs, err := sources.Parse(f)
	f.Close()
	if err != nil {
		return fail(fmt.Errorf("%s :\n%w", repo.SourcesFile, err))
	}

	fmt.Fprintf(stderr, "Semaine %s (%s) : interrogation de %d sources…\n", w, w.Period(), len(srcs))
	results := veille.NewFetcher().FetchAll(context.Background(), srcs, w)
	veille.Dedup(results)
	items, failed := 0, 0
	for _, r := range results {
		items += len(r.Items)
		if r.Err != nil {
			failed++
			fmt.Fprintf(stderr, "  échec : %s : %v\n", r.Source.Name, r.Err)
		}
	}
	content := veille.Render(w, results, now)

	if *dryRun {
		fmt.Fprint(stdout, content)
	} else {
		p, err := veille.Write(dir, w, content, *force)
		if err != nil {
			if errors.Is(err, veille.ErrExists) {
				return fail(err)
			}
			return fail(fmt.Errorf("écriture du digest : %w", err))
		}
		rel, _ := filepath.Rel(dir, p)
		fmt.Fprintf(stderr, "Digest écrit : %s\n", filepath.ToSlash(rel))
	}
	fmt.Fprintf(stderr, "%d éléments, %d sources en échec sur %d\n", items, failed, len(srcs))
	return 0
}
