// Package schema regroupe les valeurs autorisées définies dans _conventions/frontmatter.md.
// Elles sont codées en dur ; un test vérifie qu'elles restent synchronisées
// avec les tableaux Types, Domaines et Champs de _conventions/frontmatter.md.
package schema

import (
	"path"
	"strings"
)

// Types : valeurs autorisées du champ `type`.
var Types = []string{"guide", "referentiel", "style", "modele", "ouvrage"}

// Domains : valeurs autorisées du champ `domaines`.
var Domains = []string{
	"revue", "tests", "git", "versions", "documentation", "architecture",
	"api", "formats", "methode", "qualite", "accessibilite", "ecoconception",
	"observabilite", "langage-go", "langage-ts", "langage-python", "langage-rust",
}

// Usages : valeurs autorisées du champ `usage` (les trois usages de la base).
var Usages = []string{"code", "relecture", "bilan"}

// LicencesIntegral : liste blanche des licences qui autorisent l'import du
// texte intégral (décision D2), définie dans _conventions/licences.md.
var LicencesIntegral = []string{
	"CC-BY-3.0", "CC-BY-4.0",
	"CC-BY-SA-2.5", "CC-BY-SA-3.0", "CC-BY-SA-4.0",
	"CC-BY-NC-3.0", "CC-BY-NC-4.0",
	"CC-BY-NC-SA-3.0", "CC-BY-NC-SA-4.0",
	"CC-BY-NC-ND-3.0", "CC-BY-NC-ND-4.0",
	"CC0-1.0", "MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause",
	"etalab-2.0", "domaine-public", "ietf-trust",
}

// LicenceCopyright : valeur de `licence` d'une source non redistribuable
// (fiche seulement).
const LicenceCopyright = "copyright"

// Licences : valeurs autorisées du champ `licence`.
var Licences = append(append([]string{}, LicencesIntegral...), LicenceCopyright)

// SansModification indique si la licence interdit les modifications (ND) :
// le texte intégral n'est alors converti que dans sa forme.
func SansModification(licence string) bool {
	return strings.Contains(licence, "-ND-")
}

// Languages : valeurs autorisées du champ `langue`.
var Languages = []string{"fr", "en"}

// Sources : valeurs autorisées du champ `source`.
var Sources = []string{"officielle", "communautaire", "commerciale"}

// KnownFields : champs du tableau Champs de _conventions/frontmatter.md.
var KnownFields = []string{
	"titre", "type", "lien", "domaines", "usage", "licence", "langue",
	"source", "verifie_le", "organisme", "depot",
}

// RequiredFields : champs obligatoires pour toutes les entrées.
var RequiredFields = []string{
	"titre", "type", "lien", "domaines", "usage", "licence", "langue",
	"source", "verifie_le",
}

// folderTypes associe un dossier (chemin relatif à la racine) au type attendu.
var folderTypes = map[string]string{
	"10-referentiels": "referentiel",
	"20-guides":       "guide",
	"30-langages":     "style",
	"40-modeles":      "modele",
	"50-ouvrages":     "ouvrage",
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
