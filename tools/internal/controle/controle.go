// Package controle compare un texte intégral converti à sa source : même
// nombre de titres (décision D7 : Claude convertit, l'outillage contrôle).
// Il lit la source dans son format d'origine (Markdown, reStructuredText,
// AsciiDoc, HTML) sans la convertir et sans accès réseau.
package controle

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"writesource/tools/internal/textes"
)

// Titre est un titre de la source ou du texte converti.
type Titre struct {
	Niveau int
	Texte  string
}

// Resultat est le bilan de la comparaison.
type Resultat struct {
	// TitreDocument est le titre du document, retiré des titres de la
	// source ("" s'il n'y en a pas) : la convention en fait le titre de
	// l'entrée, pas une section.
	TitreDocument string
	Source        []Titre
	Texte         []Titre
	// Divergence est la position (à partir de 1) du premier titre qui
	// diffère entre source et texte, 0 si les deux listes concordent.
	Divergence int
}

// Conforme indique si le texte a autant de titres que la source.
func (r Resultat) Conforme() bool { return len(r.Source) == len(r.Texte) }

// TitresSource lit les titres d'un fichier source selon son format, déduit
// de l'extension.
func TitresSource(chemin, contenu string) ([]Titre, error) {
	switch formatDe(chemin) {
	case Markdown:
		return titresMarkdown(contenu), nil
	case RST:
		return titresRST(contenu), nil
	case AsciiDoc:
		return titresAsciiDoc(contenu), nil
	case HTML:
		return titresHTML(contenu), nil
	}
	return nil, fmt.Errorf("%s : format non reconnu (extensions acceptées : .md, .rst, .adoc, .html)", chemin)
}

// TitresTexte renvoie les titres d'un texte converti, sans la section
// « Préambule » que le découpage ajoute pour le texte avant le premier titre.
func TitresTexte(t textes.Texte) []Titre {
	var out []Titre
	for _, s := range t.Sections {
		if s.Niveau > 0 {
			out = append(out, Titre{Niveau: s.Niveau, Texte: s.Titre})
		}
	}
	return out
}

// Comparer confronte les titres de la source (tous fichiers réunis, dans
// l'ordre) à ceux du texte. Si la source n'a qu'un seul titre de niveau 1
// et qu'il vient en premier, c'est le titre du document : il n'est pas
// compté.
func Comparer(source, texte []Titre) Resultat {
	r := Resultat{Texte: texte, Source: source}
	if n1 := compteNiveau(source, 1); n1 == 1 && source[0].Niveau == 1 {
		r.TitreDocument = source[0].Texte
		r.Source = source[1:]
	}
	n := min(len(r.Source), len(r.Texte))
	for i := 0; i < n; i++ {
		if normal(r.Source[i].Texte) != normal(r.Texte[i].Texte) {
			r.Divergence = i + 1
			return r
		}
	}
	if len(r.Source) != len(r.Texte) {
		r.Divergence = n + 1
	}
	return r
}

func compteNiveau(ts []Titre, niveau int) int {
	n := 0
	for _, t := range ts {
		if t.Niveau == niveau {
			n++
		}
	}
	return n
}

var (
	// numeroRe : numérotation en tête de titre (« 3.1. », « Appendix A. »),
	// que la conversion peut ajouter ou que la source peut générer.
	numeroRe = regexp.MustCompile(`^(?:appendix [a-z]\.?|[0-9]+(?:\.[0-9]+)*\.?)\s+`)
	nonMotRe = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// normal ramène un titre à une forme comparable : sans casse, accents,
// numérotation, ponctuation ni balisage (`code`, *emphase*, apostrophes).
func normal(s string) string {
	s = numeroRe.ReplaceAllString(textes.Fold(strings.TrimSpace(s)), "")
	return strings.TrimSpace(nonMotRe.ReplaceAllString(s, " "))
}

// Verifier lit le texte `_textes/<nom>.md` de root et les fichiers source,
// puis les compare.
func Verifier(root, nom string, sources []string) (Resultat, error) {
	nom = strings.TrimSuffix(nom, ".md")
	if nom == "" || strings.ContainsAny(nom, `/\`) || strings.Contains(nom, "..") {
		return Resultat{}, fmt.Errorf("nom de texte invalide %q : attendu le nom de l'entrée, sans dossier", nom)
	}
	if len(sources) == 0 {
		return Resultat{}, fmt.Errorf("aucun fichier source")
	}
	t, err := textes.Read(root, textes.Dir+"/"+nom+".md")
	if err != nil {
		return Resultat{}, err
	}
	var source []Titre
	for _, chemin := range sources {
		data, err := os.ReadFile(chemin)
		if err != nil {
			return Resultat{}, err
		}
		ts, err := TitresSource(filepath.Base(chemin), string(data))
		if err != nil {
			return Resultat{}, err
		}
		source = append(source, ts...)
	}
	return Comparer(source, TitresTexte(t)), nil
}

// Ecrire présente le résultat : décomptes, titre du document écarté et, en
// cas d'écart, le premier titre qui diverge.
func (r Resultat) Ecrire(w io.Writer, nom string) {
	etat := "conforme"
	if !r.Conforme() {
		etat = "NON CONFORME"
	}
	fmt.Fprintf(w, "%s : %d titres dans la source, %d dans le texte : %s\n", nom, len(r.Source), len(r.Texte), etat)
	if r.TitreDocument != "" {
		fmt.Fprintf(w, "  titre du document, non compté : « %s »\n", r.TitreDocument)
	}
	if r.Divergence == 0 {
		return
	}
	i := r.Divergence - 1
	fmt.Fprintf(w, "  premier écart, titre n° %d : source %s, texte %s\n", r.Divergence, decrire(r.Source, i), decrire(r.Texte, i))
}

func decrire(ts []Titre, i int) string {
	if i >= len(ts) {
		return "(aucun)"
	}
	return fmt.Sprintf("« %s » (niveau %d)", ts[i].Texte, ts[i].Niveau)
}
