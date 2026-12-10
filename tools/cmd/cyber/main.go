// Commande cyber : outillage de la base CyberSource.
//
// Utilisation : cd tools && go run ./cmd/cyber <commande> [options]
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"cybersource/tools/internal/index"
	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/maj"
	"cybersource/tools/internal/mcpserver"
	"cybersource/tools/internal/repo"
	"cybersource/tools/internal/rfc"
)

const usage = `Utilisation : cyber <commande> [options]

Commandes :
  lint     valide le frontmatter de toutes les entrées
  index    génère catalogue.md (lecture humaine)
  mcp      sert la base à une IA via le protocole MCP (stdio, lecture seule)
  rfc      convertit les RFC (rfcN.txt) des entrées IETF en textes intégraux
  maj      signale les documents officiels modifiés depuis leur conversion (réseau)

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
	case "index":
		code = runIndex(os.Args[2:], os.Stderr)
	case "mcp":
		code = runMCP(os.Args[2:], os.Stderr)
	case "rfc":
		code = runRFC(os.Args[2:], os.Stderr)
	case "maj":
		code = runMaj(os.Args[2:], os.Stdout, os.Stderr, nil)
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
	root := fs.String("root", "", rootHelp)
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

const rootHelp = "racine du dépôt (par défaut : dossier parent qui contient architecture.md)"

func runIndex(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("index", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "", rootHelp)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dir, err := resolveRoot(*root)
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	all, err := index.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(dir, index.CatalogueFile), index.Catalogue(all), 0o644); err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	fmt.Fprintf(stderr, "%s écrit : %d entrées\n", index.CatalogueFile, len(all))
	return 0
}

func runMCP(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "", rootHelp)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dir, err := resolveRoot(*root)
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	// stdout est réservé au protocole : tout message va sur stderr.
	if err := mcpserver.Run(context.Background(), dir); err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	return 0
}

func runRFC(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("rfc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Utilisation : cyber rfc --source <dossier RFC> [--force] [--sortie <dossier>] [N…]")
		fmt.Fprintln(stderr, "            cyber rfc --statut --source <dossier RFC>")
		fmt.Fprintln(stderr, "Convertit <source>/rfcN.txt en _textes/rfc-N.md pour chaque entrée 10-referentiels/rfc-N.md (organisme IETF) sans texte.")
		fmt.Fprintln(stderr, "Avec --statut, ne convertit rien : relit <source>/rfc-index.txt et liste les RFC de la base devenues obsolètes ou historiques, et celles mises à jour par des RFC absentes de la base.")
		fs.PrintDefaults()
	}
	root := fs.String("root", "", rootHelp)
	source := fs.String("source", "", "dossier qui contient les rfcN.txt et, s'il existe, rfc-index.txt (refus des RFC obsolètes ou historiques)")
	force := fs.Bool("force", false, "reconvertir les textes existants et accepter les RFC obsolètes ou historiques")
	sortie := fs.String("sortie", "", "écrire dans ce dossier au lieu de _textes/ (aperçu ; numéros obligatoires, entrée non exigée)")
	statut := fs.Bool("statut", false, "vérifier le statut des RFC de la base d'après <source>/rfc-index.txt, sans rien convertir")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *statut {
		if *force || *sortie != "" || fs.NArg() > 0 {
			fmt.Fprintln(stderr, "--statut ne se combine ni avec --force, ni avec --sortie, ni avec des numéros")
			return 2
		}
		dir, err := resolveRoot(*root)
		if err != nil {
			fmt.Fprintln(stderr, "erreur :", err)
			return 1
		}
		if err := rfc.Statut(dir, *source, stderr); err != nil {
			fmt.Fprintln(stderr, "erreur :", err)
			return 1
		}
		return 0
	}
	var nums []int
	for _, a := range fs.Args() {
		n, err := strconv.Atoi(a)
		if err != nil || n <= 0 {
			fmt.Fprintf(stderr, "numéro de RFC invalide %q\n", a)
			return 2
		}
		nums = append(nums, n)
	}
	dir, err := resolveRoot(*root)
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	o := rfc.Options{Source: *source, Sortie: *sortie, Force: *force, Numeros: nums, Now: time.Now()}
	if err := rfc.Run(dir, o, stderr); err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	return 0
}

// runMaj : sans option, vérifie les documents (réseau) ; --initialiser et
// --telecharger agissent sur les noms donnés. o (URL, client) est nil hors tests.
func runMaj(args []string, stdout, stderr io.Writer, o *maj.Options) int {
	fs := flag.NewFlagSet("maj", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Utilisation : cyber maj [--seulement pdf|rfc|github] [-v]")
		fmt.Fprintln(stderr, "            cyber maj --initialiser [nom…]")
		fmt.Fprintln(stderr, "            cyber maj --telecharger nom|rfc-N…")
		fmt.Fprintln(stderr, "Signale les PDF modifiés en ligne (empreinte_pdf), les RFC de la base qui ne sont plus en vigueur et les nouveaux tags des dépôts GitHub de texte_source. Ne modifie aucun texte.")
		fs.PrintDefaults()
	}
	root := fs.String("root", "", rootHelp)
	seulement := fs.String("seulement", "", "ne vérifier qu'une famille : "+strings.Join(maj.Familles, ", "))
	verbeux := fs.Bool("v", false, "afficher aussi les documents à jour")
	initialiser := fs.Bool("initialiser", false, "écrire empreinte_pdf d'après _cache/<nom>.pdf : textes sans empreinte, ou les noms donnés (valeur remplacée)")
	tele := fs.Bool("telecharger", false, "télécharger les noms donnés : <nom> → _cache/<nom>.pdf (ancien gardé en .ancien.pdf), rfc-N → _cache/rfc/rfcN.txt")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	switch {
	case *initialiser && *tele:
		fmt.Fprintln(stderr, "--initialiser et --telecharger sont exclusifs")
		return 2
	case *tele && fs.NArg() == 0:
		fmt.Fprintln(stderr, "--telecharger : donner au moins un nom")
		return 2
	case !*initialiser && !*tele && fs.NArg() > 0:
		fmt.Fprintln(stderr, "des noms ne s'emploient qu'avec --initialiser ou --telecharger")
		return 2
	case *seulement != "" && !slices.Contains(maj.Familles, *seulement):
		fmt.Fprintf(stderr, "--seulement %q : attendu %s\n", *seulement, strings.Join(maj.Familles, ", "))
		return 2
	case *seulement != "" && (*initialiser || *tele):
		fmt.Fprintln(stderr, "--seulement ne s'emploie que pour la vérification")
		return 2
	}
	dir, err := resolveRoot(*root)
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	opts := maj.Options{}
	if o != nil {
		opts = *o
	}
	opts.Root, opts.Seulement, opts.Verbeux = dir, *seulement, *verbeux
	switch {
	case *initialiser:
		err = maj.Initialiser(dir, fs.Args(), stdout)
	case *tele:
		err = maj.Telecharger(opts, fs.Args(), stdout)
	default:
		var b maj.Bilan
		b, err = maj.Verifier(opts, stdout)
		if err == nil && b.Signales() > 0 {
			return 1
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "erreur :", err)
		return 1
	}
	return 0
}
