// Package schema regroupe les valeurs autorisées définies dans _conventions/frontmatter.md.
// Elles sont codées en dur ; un test vérifie qu'elles restent synchronisées
// avec les tableaux Types, Domaines et Champs de _conventions/frontmatter.md.
package schema

import (
	"path"
	"strings"
)

// Types : valeurs autorisées du champ `type`.
var Types = []string{"guide", "referentiel", "outil", "depot", "statut", "digest"}

// Domains : valeurs autorisées du champ `domaines`.
var Domains = []string{
	"gouvernance", "conformite", "hygiene", "reseau", "systeme", "crypto",
	"identite", "web", "cloud", "detection", "reponse-incident",
	"durcissement", "vulnerabilites", "offensif", "osint", "reverse", "veille",
}

// Languages : valeurs autorisées du champ `langue`.
var Languages = []string{"fr", "en"}

// Sources : valeurs autorisées du champ `source`.
var Sources = []string{"officielle", "communautaire", "commerciale"}

// KnownFields : champs du tableau Champs de _conventions/frontmatter.md.
var KnownFields = []string{
	"titre", "type", "lien", "domaines", "langue", "source", "verifie_le",
	"organisme", "depot", "periode",
}

// RequiredFields : champs obligatoires pour toutes les entrées.
// `lien` s'y ajoute sauf pour le type digest.
var RequiredFields = []string{"titre", "type", "domaines", "langue", "source", "verifie_le"}

// folderTypes associe un dossier (chemin relatif à la racine) au type attendu.
var folderTypes = map[string]string{
	"10-referentiels":   "referentiel",
	"20-guides":         "guide",
	"30-outils":         "outil",
	"40-depots":         "depot",
	"50-statuts":        "statut",
	"60-veille/digests": "digest",
}

// FolderType renvoie le type attendu pour un fichier, d'après son chemin
// relatif (séparateurs `/`). Le second résultat vaut false si le dossier
// ne correspond à aucun type.
func FolderType(relPath string) (string, bool) {
	dir := path.Dir(relPath)
	for {
		if t, ok := folderTypes[dir]; ok {
			return t, true
		}
		if dir == "." || dir == "/" {
			return "", false
		}
		dir = path.Dir(dir)
	}
}

// Contains indique si v fait partie de list.
func Contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Join formate une liste pour les messages : `a`, `b`, `c`.
func Join(list []string) string {
	return "`" + strings.Join(list, "`, `") + "`"
}
