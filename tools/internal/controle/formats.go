package controle

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Formats source reconnus, déduits de l'extension du fichier.
const (
	Markdown = "markdown"
	RST      = "rst"
	AsciiDoc = "asciidoc"
	HTML     = "html"
)

// formatDe renvoie le format d'un fichier source d'après son extension, ou
// "" si elle n'est pas reconnue.
func formatDe(chemin string) string {
	i := strings.LastIndexByte(chemin, '.')
	if i < 0 {
		return ""
	}
	switch strings.ToLower(chemin[i:]) {
	case ".md", ".markdown":
		return Markdown
	case ".rst":
		return RST
	case ".adoc", ".asciidoc":
		return AsciiDoc
	case ".html", ".htm":
		return HTML
	}
	return ""
}

// lignes découpe un contenu en lignes, sans retour chariot.
func lignes(contenu string) []string {
	return strings.Split(strings.ReplaceAll(contenu, "\r\n", "\n"), "\n")
}

// --- Markdown ---

var (
	atxRe    = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$`)
	setextRe = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	fenceRe  = regexp.MustCompile("^ {0,3}(```|~~~)")
	// attributRe : attribut de générateur en fin de titre (Kramdown, Pandoc :
	// « {#ancre} », « {.classe} », « {: …} »). La conversion le retire : il
	// ne fait pas partie du titre.
	attributRe = regexp.MustCompile(`[ \t]*\{[#.:][^{}]*\}$`)
)

// texteTitre nettoie le texte d'un titre Markdown : espaces, « # » de
// fermeture ATX et attribut de générateur.
func texteTitre(s string) string {
	s = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(s), "#"))
	return strings.TrimSpace(attributRe.ReplaceAllString(s, ""))
}

// titresMarkdown lit les titres ATX (« ## Titre ») et setext (titre souligné
// de « === » ou « --- ») hors blocs de code délimités et hors front matter
// d'un générateur de site (« --- » ou « +++ » en tête de fichier).
func titresMarkdown(contenu string) []Titre {
	ls := lignes(contenu)
	debut := finFrontMatter(ls)
	var out []Titre
	fence := ""
	for i := debut; i < len(ls); i++ {
		l := ls[i]
		if m := fenceRe.FindStringSubmatch(l); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case fence == m[1]:
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		if m := atxRe.FindStringSubmatch(l); m != nil {
			out = append(out, Titre{Niveau: len(m[1]), Texte: texteTitre(m[2])})
			continue
		}
		// Souligné setext : la ligne précédente est du texte (pas un titre ATX,
		// pas une ligne vide) ; « --- » après une ligne vide est un filet.
		if m := setextRe.FindStringSubmatch(l); m != nil && i > debut {
			prec := ls[i-1]
			if strings.TrimSpace(prec) != "" && atxRe.FindString(prec) == "" && !fenceRe.MatchString(prec) {
				niveau := 1
				if m[1][0] == '-' {
					niveau = 2
				}
				out = append(out, Titre{Niveau: niveau, Texte: texteTitre(prec)})
			}
		}
	}
	return out
}

// finFrontMatter renvoie l'indice de la première ligne après le front
// matter d'un générateur de site (YAML « --- » ou TOML « +++ »), 0 sans.
func finFrontMatter(ls []string) int {
	if len(ls) == 0 || (ls[0] != "---" && ls[0] != "+++") {
		return 0
	}
	for i := 1; i < len(ls); i++ {
		if ls[i] == ls[0] {
			return i + 1
		}
	}
	return 0
}

// --- reStructuredText ---

// ponctuationRST : caractères admis pour souligner un titre rST.
const ponctuationRST = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

// ornement renvoie le caractère d'une ligne faite d'un seul caractère de
// ponctuation répété (au moins deux fois), ou 0.
func ornement(l string) byte {
	l = strings.TrimRight(l, " \t")
	if len(l) < 2 || !strings.ContainsRune(ponctuationRST, rune(l[0])) {
		return 0
	}
	for i := 1; i < len(l); i++ {
		if l[i] != l[0] {
			return 0
		}
	}
	return l[0]
}

// titresRST lit les titres rST : une ligne de texte en colonne 0, soulignée
// (et éventuellement surlignée) d'un caractère de ponctuation répété au
// moins aussi long que le titre. Le niveau suit l'ordre d'apparition des
// styles d'ornement, comme dans docutils. Le texte indenté (blocs
// littéraux, directives) ne peut pas contenir de titre et n'est pas lu.
func titresRST(contenu string) []Titre {
	ls := lignes(contenu)
	var out []Titre
	niveaux := map[string]int{}
	ajoute := func(style, texte string) {
		if _, ok := niveaux[style]; !ok {
			niveaux[style] = len(niveaux) + 1
		}
		out = append(out, Titre{Niveau: niveaux[style], Texte: texte})
	}
	texteTitre := func(l string) bool {
		return strings.TrimSpace(l) != "" && l[0] != ' ' && l[0] != '\t' && ornement(l) == 0
	}
	for i := 0; i < len(ls); i++ {
		c := ornement(ls[i])
		// Titre souligné : texte en colonne 0, puis ornement assez long.
		if c != 0 && i > 0 && texteTitre(ls[i-1]) &&
			utf8.RuneCountInString(strings.TrimRight(ls[i], " \t")) >= utf8.RuneCountInString(strings.TrimSpace(ls[i-1])) &&
			(i < 2 || strings.TrimSpace(ls[i-2]) == "") {
			ajoute("sous"+string(c), strings.TrimSpace(ls[i-1]))
			continue
		}
		// Titre surligné : ornement, texte, même ornement.
		if c != 0 && i+2 < len(ls) && ornement(ls[i+2]) == c && strings.TrimSpace(ls[i+1]) != "" && ornement(ls[i+1]) == 0 {
			ajoute("sur"+string(c), strings.TrimSpace(ls[i+1]))
			i += 2
			continue
		}
	}
	return out
}

// --- AsciiDoc ---

var (
	adocTitreRe = regexp.MustCompile(`^(={1,6})[ \t]+(\S.*?)[ \t]*$`)
	// Délimiteur de bloc : au moins quatre fois le même caractère.
	adocBlocRe = regexp.MustCompile(`^(-{4,}|\.{4,}|={4,}|\+{4,}|/{4,}|\*{4,}|_{4,})[ \t]*$`)
)

// titresAsciiDoc lit les titres AsciiDoc (« = » à « ====== » suivis d'une
// espace), hors blocs délimités (code, littéral, exemple, passthrough,
// commentaire, encadré, citation) et hors commentaires « // ». Le titre du
// document (« = ») est de niveau 1.
func titresAsciiDoc(contenu string) []Titre {
	var out []Titre
	bloc := ""
	for _, l := range lignes(contenu) {
		if m := adocBlocRe.FindStringSubmatch(l); m != nil {
			switch {
			case bloc == "":
				bloc = m[1]
			case bloc == m[1]:
				bloc = ""
			}
			continue
		}
		if bloc != "" || strings.HasPrefix(l, "//") {
			continue
		}
		if m := adocTitreRe.FindStringSubmatch(l); m != nil {
			out = append(out, Titre{Niveau: len(m[1]), Texte: m[2]})
		}
	}
	return out
}

// --- HTML ---

var (
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlIgnoreRe  = regexp.MustCompile(`(?is)<(script|style|template)\b.*?</(?:script|style|template)\s*>`)
	htmlMainRe    = regexp.MustCompile(`(?is)<main\b[^>]*>(.*)</main\s*>`)
	htmlTitreRe   = regexp.MustCompile(`(?is)<h([1-6])\b[^>]*>(.*?)</h[1-6]\s*>`)
	htmlBaliseRe  = regexp.MustCompile(`(?s)<[^>]*>`)
	espacesRe     = regexp.MustCompile(`\s+`)
)

// titresHTML lit les balises <h1> à <h6>. Si la page a un élément <main>,
// seuls ses titres comptent : les menus et pieds de page du site, que la
// conversion retire, en sont exclus.
func titresHTML(contenu string) []Titre {
	contenu = htmlIgnoreRe.ReplaceAllString(htmlCommentRe.ReplaceAllString(contenu, ""), "")
	if m := htmlMainRe.FindStringSubmatch(contenu); m != nil {
		contenu = m[1]
	}
	var out []Titre
	for _, m := range htmlTitreRe.FindAllStringSubmatch(contenu, -1) {
		texte := html.UnescapeString(htmlBaliseRe.ReplaceAllString(m[2], ""))
		out = append(out, Titre{Niveau: int(m[1][0] - '0'), Texte: strings.TrimSpace(espacesRe.ReplaceAllString(texte, " "))})
	}
	return out
}
