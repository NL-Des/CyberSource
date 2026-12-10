package maj

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"cybersource/tools/internal/frontmatter"
	"cybersource/tools/internal/textes"
)

// Empreinte renvoie l'empreinte d'un document au format de `empreinte_pdf`.
func Empreinte(data []byte) string {
	h := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(h[:])
}

// telechargerPDF télécharge un PDF et refuse une réponse qui n'en est pas
// un (page HTML d'erreur ou de redirection).
func telechargerPDF(c *http.Client, url string) ([]byte, error) {
	data, err := telecharger(c, url)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, errors.New("la réponse n'est pas un PDF (lien déplacé ?)")
	}
	return data, nil
}

func verifierPDF(o Options, srcs []source, b *Bilan, w io.Writer) {
	for _, s := range srcs {
		if s.pdf == "" {
			continue
		}
		data, err := telechargerPDF(o.Client, s.pdf)
		switch {
		case err != nil:
			fmt.Fprintf(w, "pdf     %s : erreur : %v (%s)\n", s.nom, err, s.pdf)
			b.Erreurs++
		case s.empreinte == "":
			fmt.Fprintf(w, "pdf     %s : sans empreinte : lancer cyber maj --initialiser\n", s.nom)
			b.SansEmpreinte++
		case Empreinte(data) != s.empreinte:
			fmt.Fprintf(w, "pdf     %s : modifié en ligne (%s, %d octets)\n", s.nom, Empreinte(data)[:19]+"…", len(data))
			b.Modifies++
		default:
			if o.Verbeux {
				fmt.Fprintf(w, "pdf     %s : à jour\n", s.nom)
			}
			b.AJour++
		}
	}
}

// Initialiser écrit `empreinte_pdf` d'après la copie locale
// `_cache/<nom>.pdf`. Sans noms, seulement dans les textes PDF qui n'en ont
// pas ; avec des noms, dans ces textes, en remplaçant la valeur existante
// (après une reconversion).
func Initialiser(root string, noms []string, w io.Writer) error {
	srcs, err := sources(root)
	if err != nil {
		return err
	}
	connus := map[string]bool{}
	var echecs []string
	for _, s := range srcs {
		connus[s.nom] = true
		if s.pdf == "" {
			continue
		}
		if len(noms) > 0 && !slices.Contains(noms, s.nom) || len(noms) == 0 && s.empreinte != "" {
			continue
		}
		if err := initialiserUn(root, s, w); err != nil {
			fmt.Fprintf(w, "%s : %v\n", s.nom, err)
			echecs = append(echecs, s.nom)
		}
	}
	for _, n := range noms {
		if !connus[n] {
			fmt.Fprintf(w, "%s : aucun texte de ce nom dans _textes/\n", n)
			echecs = append(echecs, n)
		}
	}
	if len(echecs) > 0 {
		return fmt.Errorf("échec pour %s", strings.Join(echecs, ", "))
	}
	return nil
}

func initialiserUn(root string, s source, w io.Writer) error {
	data, err := os.ReadFile(filepath.Join(root, CacheDir, s.nom+".pdf"))
	if err != nil {
		return fmt.Errorf("copie locale illisible : %w", err)
	}
	full := filepath.Join(root, filepath.FromSlash(s.chemin))
	content, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	e := Empreinte(data)
	nouveau, err := ecrireEmpreinte(string(content), e)
	if err != nil {
		return err
	}
	if err := os.WriteFile(full, []byte(nouveau), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s : %s = %s\n", s.chemin, textes.FieldEmpreintePDF, e)
	return nil
}

// ecrireEmpreinte place `empreinte_pdf: <e>` dans le frontmatter : à la
// place de la ligne existante, sinon juste avant `converti_le`, sinon en
// fin de bloc. Le reste du fichier est inchangé.
func ecrireEmpreinte(content, e string) (string, error) {
	block, body, err := frontmatter.Split(content)
	if err != nil {
		return "", err
	}
	ligne := textes.FieldEmpreintePDF + ": " + e
	lignes := strings.Split(strings.TrimSuffix(block, "\n"), "\n")
	pos, remplace := len(lignes), false
	for i, l := range lignes {
		if strings.HasPrefix(l, textes.FieldEmpreintePDF+":") {
			pos, remplace = i, true
			break
		}
		if strings.HasPrefix(l, textes.FieldConvertiLe+":") {
			pos = i
		}
	}
	if remplace {
		lignes[pos] = ligne
	} else {
		lignes = slices.Insert(lignes, pos, ligne)
	}
	return "---\n" + strings.Join(lignes, "\n") + "\n---\n" + body, nil
}
