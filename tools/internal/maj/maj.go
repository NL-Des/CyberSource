// Package maj détecte les nouvelles versions des documents officiels dont
// la base garde le texte intégral (`_textes/`) : PDF modifiés en ligne, RFC
// qui ne sont plus en vigueur, nouveau tag d'un dépôt GitHub. Il ne modifie
// jamais un texte : il signale, et télécharge seulement sur demande
// (Telecharger), pour une reconversion validée par l'utilisateur.
package maj

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/textes"
)

// CacheDir est le dossier des copies locales (non versionné).
const CacheDir = "_cache"

// RFCCacheDir reçoit rfc-index.txt et les rfcN.txt téléchargés.
const RFCCacheDir = CacheDir + "/rfc"

// Familles de documents, pour Options.Seulement.
const (
	FamillePDF    = "pdf"
	FamilleRFC    = "rfc"
	FamilleGitHub = "github"
)

// Familles liste les valeurs admises par Options.Seulement.
var Familles = []string{FamillePDF, FamilleRFC, FamilleGitHub}

// TailleMax : au-delà, un téléchargement est refusé.
const TailleMax = 200 << 20

// UserAgent générique envoyé aux serveurs.
const UserAgent = "cybersource-maj"

// Options paramètre la vérification. Les URL sont injectables pour les tests.
type Options struct {
	Root        string
	Client      *http.Client
	RFCIndexURL string // défaut : https://www.rfc-editor.org/rfc-index.txt
	RFCTexteURL string // format avec %d ; défaut : https://www.rfc-editor.org/rfc/rfc%d.txt
	GitHubBase  string // défaut : https://github.com
	Seulement   string // "" (tout) ou une valeur de Familles
	Verbeux     bool   // affiche aussi les documents à jour
}

func (o *Options) defauts() {
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 3 * time.Minute}
	}
	if o.RFCIndexURL == "" {
		o.RFCIndexURL = "https://www.rfc-editor.org/rfc-index.txt"
	}
	if o.RFCTexteURL == "" {
		o.RFCTexteURL = "https://www.rfc-editor.org/rfc/rfc%d.txt"
	}
	if o.GitHubBase == "" {
		o.GitHubBase = "https://github.com"
	}
}

func (o Options) famille(f string) bool { return o.Seulement == "" || o.Seulement == f }

// Bilan compte les documents signalés.
type Bilan struct {
	AJour, Modifies, SansEmpreinte, Erreurs int
}

// Signales renvoie le nombre de documents qui demandent une action.
func (b Bilan) Signales() int { return b.Modifies + b.SansEmpreinte + b.Erreurs }

// source est le frontmatter utile d'un texte.
type source struct {
	nom, chemin, pdf, texteSource, empreinte string
}

// sources lit le frontmatter de tous les textes de `_textes/`.
func sources(root string) ([]source, error) {
	paths, err := textes.Paths(root)
	if err != nil {
		return nil, err
	}
	var out []source
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		fm, err := frontmatter.Read(string(data))
		if err != nil {
			continue // cyber lint le signale
		}
		s := source{nom: strings.TrimSuffix(path.Base(p), ".md"), chemin: p}
		s.pdf, _ = fm.Scalar(textes.FieldPDF)
		s.texteSource, _ = fm.Scalar(textes.FieldTexteSource)
		s.empreinte, _ = fm.Scalar(textes.FieldEmpreintePDF)
		out = append(out, s)
	}
	return out, nil
}

// Verifier contrôle chaque famille de documents et écrit une ligne par
// document à signaler (et par document à jour si o.Verbeux), puis un bilan.
func Verifier(o Options, w io.Writer) (Bilan, error) {
	o.defauts()
	var b Bilan
	srcs, err := sources(o.Root)
	if err != nil {
		return b, err
	}
	if o.famille(FamillePDF) {
		verifierPDF(o, srcs, &b, w)
	}
	if o.famille(FamilleGitHub) {
		verifierGitHub(o, srcs, &b, w)
	}
	if o.famille(FamilleRFC) {
		verifierRFC(o, &b, w)
	}
	fmt.Fprintf(w, "bilan : %d à jour, %d modifiés, %d sans empreinte, %d erreurs\n", b.AJour, b.Modifies, b.SansEmpreinte, b.Erreurs)
	return b, nil
}

// telecharger lit une URL (statut 200 exigé, TailleMax au plus).
func telecharger(c *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, TailleMax+1))
	if err != nil {
		return nil, err
	}
	if len(data) > TailleMax {
		return nil, fmt.Errorf("plus de %d Mo", TailleMax>>20)
	}
	return data, nil
}

// ecrire écrit data dans root/rel via un fichier temporaire.
func ecrire(root, rel string, data []byte) error {
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	tmp := full + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, full)
}

// Telecharger récupère, pour chaque nom accepté par l'utilisateur, le
// nouveau document : `<nom>` (texte PDF) → `_cache/<nom>.pdf`, l'ancien
// étant gardé en `_cache/<nom>.ancien.pdf` ; `rfc-N` → `_cache/rfc/rfcN.txt`.
func Telecharger(o Options, noms []string, w io.Writer) error {
	o.defauts()
	srcs, err := sources(o.Root)
	if err != nil {
		return err
	}
	parNom := map[string]source{}
	for _, s := range srcs {
		parNom[s.nom] = s
	}
	var echecs []string
	for _, nom := range noms {
		if err := telechargerUn(o, parNom, nom, w); err != nil {
			fmt.Fprintf(w, "%s : %v\n", nom, err)
			echecs = append(echecs, nom)
		}
	}
	if len(echecs) > 0 {
		return fmt.Errorf("échec pour %s", strings.Join(echecs, ", "))
	}
	return nil
}

func telechargerUn(o Options, parNom map[string]source, nom string, w io.Writer) error {
	if n, ok := numeroRFC(nom); ok {
		data, err := telecharger(o.Client, fmt.Sprintf(o.RFCTexteURL, n))
		if err != nil {
			return err
		}
		rel := fmt.Sprintf("%s/rfc%d.txt", RFCCacheDir, n)
		if err := ecrire(o.Root, rel, data); err != nil {
			return err
		}
		fmt.Fprintf(w, "%s : écrit dans %s\n", nom, rel)
		return nil
	}
	s, ok := parNom[nom]
	switch {
	case !ok:
		return errors.New("aucun texte de ce nom dans _textes/ (ou rfc-N pour une RFC)")
	case s.pdf == "":
		return errors.New("pas de champ `pdf` : récupérer la source indiquée par `texte_source`")
	}
	data, err := telechargerPDF(o.Client, s.pdf)
	if err != nil {
		return err
	}
	rel := CacheDir + "/" + nom + ".pdf"
	full := filepath.Join(o.Root, filepath.FromSlash(rel))
	if _, err := os.Stat(full); err == nil {
		if err := os.Rename(full, filepath.Join(o.Root, CacheDir, nom+".ancien.pdf")); err != nil {
			return err
		}
	}
	if err := ecrire(o.Root, rel, data); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s : écrit dans %s (%s)\n", nom, rel, Empreinte(data))
	return nil
}

// numeroRFC reconnaît « rfc-N ».
func numeroRFC(nom string) (int, bool) {
	var n int
	if _, err := fmt.Sscanf(nom, "rfc-%d", &n); err != nil || n <= 0 || fmt.Sprintf("rfc-%d", n) != nom {
		return 0, false
	}
	return n, true
}
