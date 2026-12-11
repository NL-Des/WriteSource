package controle

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	depotTest   = "testdata/repo"
	sourcesTest = "testdata/sources"
)

// titresAttendus : titres de l'exemple, identiques dans les quatre formats
// (le titre du document en tête, puis les sections).
var titresAttendus = []string{"Guide d'exemple", "Introduction", "Règles", "Règle 1 : nommer clairement", "Règle 2 : tester", "Annexe"}

// TestTitresSource : chaque format lit les mêmes titres, malgré ses pièges
// (blocs de code, front matter, commentaires, menus hors de <main>).
func TestTitresSource(t *testing.T) {
	for _, f := range []string{"exemple.md", "exemple.rst", "exemple.adoc", "exemple.html"} {
		data, err := os.ReadFile(filepath.Join(sourcesTest, f))
		if err != nil {
			t.Fatal(err)
		}
		ts, err := TitresSource(f, string(data))
		if err != nil {
			t.Fatalf("%s : %v", f, err)
		}
		var got []string
		for _, ti := range ts {
			got = append(got, ti.Texte)
		}
		if !slices.Equal(got, titresAttendus) {
			t.Errorf("%s : titres %q, attendu %q", f, got, titresAttendus)
		}
		if ts[0].Niveau != 1 || ts[1].Niveau != 2 || ts[3].Niveau != 3 {
			t.Errorf("%s : niveaux %v", f, ts)
		}
	}
}

func TestFormatInconnu(t *testing.T) {
	if _, err := TitresSource("guide.txt", "Titre\n====="); err == nil {
		t.Error("extension .txt acceptée")
	}
}

// TestVerifier : le texte converti est conforme à chaque source ; un texte
// qui a perdu un titre ne l'est pas, et l'écart est situé.
func TestVerifier(t *testing.T) {
	for _, f := range []string{"exemple.md", "exemple.rst", "exemple.adoc", "exemple.html"} {
		r, err := Verifier(depotTest, "exemple", []string{filepath.Join(sourcesTest, f)})
		if err != nil {
			t.Fatalf("%s : %v", f, err)
		}
		if !r.Conforme() || r.Divergence != 0 || r.TitreDocument != "Guide d'exemple" {
			t.Errorf("%s : %+v", f, r)
		}
	}

	r, err := Verifier(depotTest, "incomplet.md", []string{filepath.Join(sourcesTest, "exemple.md")})
	if err != nil {
		t.Fatal(err)
	}
	if r.Conforme() || r.Divergence != 4 {
		t.Errorf("texte incomplet : %+v", r)
	}
	var buf bytes.Buffer
	r.Ecrire(&buf, "incomplet")
	for _, frag := range []string{"5 titres dans la source, 4 dans le texte : NON CONFORME", "titre n° 4 : source « Règle 2 : tester » (niveau 3), texte « Annexe » (niveau 2)"} {
		if !strings.Contains(buf.String(), frag) {
			t.Errorf("sortie sans %q :\n%s", frag, buf.String())
		}
	}
}

func TestVerifierErreurs(t *testing.T) {
	src := []string{filepath.Join(sourcesTest, "exemple.md")}
	for _, c := range []struct {
		nom     string
		sources []string
	}{
		{"../exemple", src},
		{"sous/exemple", src},
		{"", src},
		{"absent", src},
		{"exemple", nil},
		{"exemple", []string{filepath.Join(sourcesTest, "absent.md")}},
	} {
		if _, err := Verifier(depotTest, c.nom, c.sources); err == nil {
			t.Errorf("%q %v : erreur attendue", c.nom, c.sources)
		}
	}
}

// TestComparer : le titre du document n'est écarté que s'il est l'unique
// titre de niveau 1 et le premier ; numérotation, casse, accents et
// ponctuation ne comptent pas dans la comparaison des titres.
func TestComparer(t *testing.T) {
	pages := []Titre{{1, "Page A"}, {2, "A.1"}, {1, "Page B"}}
	if r := Comparer(pages, pages); r.TitreDocument != "" || !r.Conforme() {
		t.Errorf("plusieurs niveaux 1 : %+v", r)
	}
	src := []Titre{{1, "Doc"}, {2, "Why use `semver`?"}, {3, "Écarts"}}
	tx := []Titre{{2, "1. Why Use SemVer"}, {3, "3.1 ecarts"}}
	if r := Comparer(src, tx); r.TitreDocument != "Doc" || !r.Conforme() || r.Divergence != 0 {
		t.Errorf("normalisation : %+v", r)
	}
	if r := Comparer(src, []Titre{{2, "Autre"}, {3, "Écarts"}}); !r.Conforme() || r.Divergence != 1 {
		t.Errorf("titre différent, même nombre : %+v", r)
	}
}
