package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"writesource/tools/internal/repo"
)

// Jeu de requêtes de référence sur le vrai corpus : il protège le classement
// (poids, pénalités, dédoublonnage, synonymes) contre une régression
// silencieuse. Ignoré si le corpus n'est pas présent.

// maxReponse borne la taille d'une réponse JSON (en caractères) : Claude Code
// rejette une réponse d'outil au-delà d'environ 25 000 tokens.
const maxReponse = 100000

// corpus renvoie la racine du vrai dépôt, ou ignore le test.
func corpus(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	r, err := repo.FindRoot(wd)
	if err != nil {
		t.Skip("corpus absent :", err)
	}
	if tx, err := filepath.Glob(filepath.Join(r, "_textes", "*.md")); err != nil || len(tx) == 0 {
		t.Skip("corpus sans textes intégraux")
	}
	return r
}

// taille vérifie qu'une réponse reste sous maxReponse.
func taille(t *testing.T, nom string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > maxReponse {
		t.Errorf("%s : réponse de %d caractères (maximum %d)", nom, len(b), maxReponse)
	}
}

type attenduTexte struct {
	entree  string // entrée du texte attendu
	rang    int    // rang maximal dans Textes (1 = premier)
	section string // si non vide : fragment du titre d'une section renvoyée
	// premiere : si non vide, fragment du titre de la meilleure section.
	premiere string
	// sansBiblio : aucune section « References » parmi les sections renvoyées.
	sansBiblio bool
}

type casReference struct {
	nom     string
	q       Query
	entrees map[string]int // entrée attendue → rang maximal dans Resultats
	textes  []attenduTexte
	repli   bool // la recherche stricte ne trouve rien : repli signalé
}

// casReferences : au moins une requête par usage (code, relecture, bilan),
// enrichies à chaque import (étape 6.5 de plan.md).
var casReferences = []casReference{
	// Usage code : SemVer.
	{nom: "code : versionnage sémantique (synonyme)", q: Query{Texte: "versionnage sémantique"},
		entrees: map[string]int{"10-referentiels/semver.md": 1}},
	// La fiche de SemVer, courte, n'a pas tous les mots : repli sur les
	// entrées seulement, la section reste trouvée en recherche stricte.
	{nom: "code : version majeure (synonyme)", q: Query{Texte: "incompatible API version majeure", DansTextes: true}, repli: true,
		entrees: map[string]int{"10-referentiels/semver.md": 1},
		textes:  []attenduTexte{{entree: "10-referentiels/semver.md", rang: 1, section: "Summary"}}},
	{nom: "code : breaking change (synonyme)", q: Query{Texte: "breaking change", DansTextes: true},
		textes: []attenduTexte{{entree: "10-referentiels/semver.md", rang: 1, section: "backwards incompatible"}}},
	{nom: "code : dépréciation dans SemVer", q: Query{Texte: "deprecating", DansTextes: true},
		textes: []attenduTexte{{entree: "10-referentiels/semver.md", rang: 1, premiere: "deprecating functionality"}}},
	// Usage relecture : Google Code Review Guide.
	{nom: "relecture : code review", q: Query{Texte: "code review"},
		entrees: map[string]int{"20-guides/google-code-review-guide.md": 1}},
	{nom: "relecture : relecture de code (synonyme)", q: Query{Texte: "relecture de code"},
		entrees: map[string]int{"20-guides/google-code-review-guide.md": 1}},
	{nom: "relecture : petits changements", q: Query{Texte: "small CLs", DansTextes: true},
		textes: []attenduTexte{{entree: "20-guides/google-code-review-guide.md", rang: 1, section: "Small CLs"}}},
	{nom: "relecture : sévérité des commentaires", q: Query{Texte: "\"comment severity\"", DansTextes: true},
		textes: []attenduTexte{{entree: "20-guides/google-code-review-guide.md", rang: 1, premiere: "Label comment severity"}}},
	{nom: "relecture : demande de fusion (synonyme CL)", q: Query{Texte: "demande de fusion", DansTextes: true},
		textes: []attenduTexte{{entree: "20-guides/google-code-review-guide.md", rang: 1}}},
	{nom: "relecture : vitesse de relecture (synonymes)", q: Query{Texte: "vitesse de relecture", DansTextes: true},
		textes: []attenduTexte{{entree: "20-guides/google-code-review-guide.md", rang: 1, section: "Speed of Code Reviews"}}},
	{nom: "relecture : désaccord du développeur (repli)", q: Query{Texte: "pushback reviewer", DansTextes: true}, repli: true,
		textes: []attenduTexte{{entree: "20-guides/google-code-review-guide.md", rang: 1, premiere: "Handling pushback"}}},
	{nom: "relecture : relecture lente (repli)", q: Query{Texte: "relecture lente", DansTextes: true}, repli: true,
		entrees: map[string]int{"20-guides/google-code-review-guide.md": 1},
		textes:  []attenduTexte{{entree: "20-guides/google-code-review-guide.md", rang: 1}}},
	// Usage bilan : modèle de bilan d'étape.
	{nom: "bilan : bilan d'étape", q: Query{Texte: "bilan d'étape"},
		entrees: map[string]int{"40-modeles/bilan-etape.md": 1}},
	{nom: "bilan : filtre usage", q: Query{Usage: "bilan"},
		entrees: map[string]int{"40-modeles/bilan-etape.md": 2, "10-referentiels/semver.md": 2}},
	{nom: "must", q: Query{Texte: "must", DansTextes: true}},
	{nom: "sans filtre", q: Query{}},
	{nom: "page maximale", q: Query{Limite: LimiteMax}},
}

func TestReferenceRecherche(t *testing.T) {
	root := corpus(t)
	for _, c := range casReferences {
		t.Run(c.nom, func(t *testing.T) {
			r, err := Search(root, c.q)
			if err != nil {
				t.Fatal(err)
			}
			taille(t, c.nom, r)
			if (r.Repli != "") != c.repli {
				t.Errorf("repli = %q, attendu : %v", r.Repli, c.repli)
			}
			for chemin, max := range c.entrees {
				rang := 0
				for i, s := range r.Resultats {
					if s.Chemin == chemin {
						rang = i + 1
						break
					}
				}
				if rang == 0 || rang > max {
					t.Errorf("entrée %s : rang %d, attendu ≤ %d (rang 0 = absente de la page)", chemin, rang, max)
				}
			}
			for _, a := range c.textes {
				rang := 0
				var tr TexteResult
				for i, x := range r.Textes {
					if x.Entree == a.entree {
						rang, tr = i+1, x
						break
					}
				}
				if rang == 0 || rang > a.rang {
					t.Errorf("texte %s : rang %d, attendu ≤ %d", a.entree, rang, a.rang)
					continue
				}
				var titres []string
				for _, s := range tr.Sections {
					titres = append(titres, s.Titre)
				}
				if a.section != "" && !strings.Contains(strings.Join(titres, "\n"), a.section) {
					t.Errorf("texte %s : aucune section « %s » parmi %q", a.entree, a.section, titres)
				}
				if a.premiere != "" && (len(titres) == 0 || !strings.Contains(titres[0], a.premiere)) {
					t.Errorf("texte %s : meilleure section %q, attendu « %s »", a.entree, titres, a.premiere)
				}
				if a.sansBiblio {
					for _, ti := range titres {
						if strings.Contains(ti, "References") {
							t.Errorf("texte %s : liste de références renvoyée %q", a.entree, titres)
						}
					}
				}
			}
		})
	}
}
