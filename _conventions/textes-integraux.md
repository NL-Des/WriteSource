# Textes intégraux (`_textes/`)

À lire pour convertir une source ou une RFC en Markdown, ou pour comprendre comment le MCP lit ces textes.

Les sources dont la licence le permet ([licences.md](licences.md)) sont converties en Markdown pour que le serveur MCP puisse les consulter section par section. Conformément à la décision D7, **Claude convertit** en suivant les règles ci-dessous ; l'outillage Go **contrôle** le résultat, il ne convertit pas. Les RFC ont leur propre procédure, automatique : voir [§ RFC](#rfc).

## Fichiers
- **Source** : on part d'un **clone local du dépôt source** (ou d'une copie du fichier officiel) plutôt que d'un aspirateur de site : une seule récupération, et la mise à jour se fait par `git pull`. Les copies locales vont dans `_cache/` (non versionné).
- **Texte converti** : `_textes/<nom-de-l-entree>.md`, avec le même nom de fichier que l'entrée. C'est ce nom qui fait le lien : le MCP ajoute `texte_integral` aux entrées qui ont un texte.
- **Extraits** : pour une source volumineuse (MDN, WCAG), on importe une sélection de chapitres entiers, listés dans `version_document` ou dans le texte de l'entrée.

## Frontmatter
Vérifié par `write lint` :

```yaml
---
entree: 10-referentiels/semver.md                     # obligatoire : chemin de l'entrée
texte_source: https://github.com/semver/semver/blob/v2.0.0/semver.md   # URL du texte officiel (ou pdf)
version_document: "2.0.0, commit 1a2b3c4"             # obligatoire : version ou commit importé
attribution: "Tom Preston-Werner, Semantic Versioning 2.0.0"   # obligatoire
licence_lien: https://creativecommons.org/licenses/by/3.0/     # obligatoire
modifications: "converti en Markdown ; traduction française officielle"  # obligatoire
converti_le: 2026-12-11                               # obligatoire : date de conversion
---
```

- **`pdf` ou `texte_source`** : un texte a **exactement un** des deux champs, avec une URL `http(s)`. `texte_source` désigne le texte officiel (fichier d'un dépôt au tag ou au commit importé, page HTML, `rfcN.txt`) ; `pdf` un PDF officiel. Une source Markdown officielle est préférée à un PDF ou à du HTML généré.
- **`version_document`** (obligatoire) : version publiée et, pour une source tirée d'un dépôt, commit importé ; commit seul quand la source n'a pas de version (guides de style). C'est ce qui permet à `write maj` de signaler un texte en retard (étape 6.9 du plan).
- **`empreinte_pdf`** : SHA-256 du PDF converti, seulement avec `pdf` ; calculé par `write maj --initialiser <nom>`, jamais écrit à la main.
- **Mentions de licence** (décision D5) :
  - `attribution` : auteurs et titre, tels que la source demande à être cités ;
  - `licence_lien` : URL du texte de la licence ;
  - `modifications` : ce que la conversion a changé. Pour une licence **ND**, exactement `format uniquement`.
- `write lint` refuse un texte dont l'entrée a une licence hors de la liste blanche de [licences.md](licences.md).

## Corps
Il suit la structure du document. Les chapitres deviennent des titres `##`, les sous-parties `###`, et ainsi de suite jusqu'à `######`. Le texte avant le premier titre devient la section « Préambule », sauf si le document a déjà son propre préambule ou sa propre introduction.

Le **titre du document** (« Semantic Versioning 2.0.0 ») n'est pas repris comme titre : il devient le `titre` de l'entrée. Les autres titres sont **tous** gardés, et il n'en est ajouté aucun : `write controle` vérifie que le texte en a autant que la source (voir [Conversion et contrôle](#conversion-et-contrôle)).

## Règles communes
- **Mot pour mot** : le texte est repris tel quel, fautes du document original comprises. On ne reformule pas, on ne résume pas.
- **Licence ND** : aucune retouche du texte, ni coupe à l'intérieur d'une section ; seule la forme change (voir [licences.md](licences.md#licences-nd)).
- **Titres** : ils gardent leur numérotation quand la source en a une (`## 3. Titre`, `### 3.1 Titre`).
- **Règles identifiées** : un guide qui numérote ou nomme ses règles (« Do / Don't », identifiants) garde ses identifiants, chacun dans son propre titre, pour que `lire_texte` puisse renvoyer une règle seule. Les schémas d'identifiants sont listés dans [lexique.md](lexique.md).
- **Apostrophes** : `’` et `ʼ` sont remplacées par `'`, pour que la recherche fonctionne.
- **Code** : blocs de code délimités, avec le langage quand la source l'indique.
- **Liens internes** : un lien vers une autre page de la même source devient un lien vers la section correspondante quand elle est importée, sinon l'URL absolue de la source.
- **Figures** : à la place de la figure, une ligne `*Figure – légende*` avec le texte utile qu'elle contient.
- **Langue** : un texte reste dans sa langue. Une traduction officielle est un texte distinct, avec sa propre entrée (Q3 de [plan.md](../plan.md)).

## Règles par format source
Chaque format a son exemple de référence : la même petite source dans les quatre formats (`tools/internal/controle/testdata/sources/exemple.*`), et le texte converti attendu (`tools/internal/controle/testdata/repo/_textes/exemple.md`). Le premier texte réel, `_textes/semver.md`, sert d'exemple complet pour le Markdown.

### Markdown
Sources : SemVer, Keep a Changelog, Rust, TypeScript Handbook, Google Code Review Guide.
- **Titres** : un titre souligné (`===` ou `---` sous le texte, style setext) devient un titre `##`, au niveau qu'impose la règle du [Corps](#corps). Les titres `#` sont décalés d'autant.
- **À retirer** : le front matter du générateur de site (`---` ou `+++` en tête), les inclusions et balises du générateur (`{% include %}`, `{{< shortcode >}}`), les attributs Kramdown ou Pandoc en fin de titre (`## Introduction {#intro}` devient `## Introduction` ; `write controle` les ignore aussi dans la source), les ancres HTML d'anciens permaliens (`<a id="…"></a>`), les menus et liens de navigation (« Next », « Back to top »).
- **Source en plusieurs pages** (Code Review Guide) : les pages sont réunies en un seul texte, dans l'ordre de lecture. Le titre de chaque page est décalé selon sa place dans la source (une page d'index devient `##`, ses pages `###`), et ses sous-titres d'autant. Les liens entre pages deviennent des liens vers la section correspondante du texte. Le second exemple complet est `_textes/google-code-review-guide.md`.
- **Listes numérotées** : une liste écrite `1.`, `1.`, `1.` est numérotée explicitement (`1.`, `2.`, `3.`). Le rendu est le même, et la règle devient citable par son numéro.
- **À garder tel quel** : les retours à la ligne des paragraphes, les liens externes, le HTML inclus quand il porte du contenu (tableaux, `<details>`).
- Espaces de fin de ligne retirées.

```markdown
Summary                         →   ## Summary
-------
1. MAJOR version …              →   1. MAJOR version …
1. MINOR version …              →   2. MINOR version …
```

### reStructuredText
Sources : PEP.
- **Titres** : le niveau suit l'ordre d'apparition des styles d'ornement (souligné seul, ou surligné et souligné), comme dans docutils. Le premier style rencontré donne `##`, sauf s'il ne sert qu'au titre du document.
- **En-tête des PEP** (`PEP:`, `Title:`, `Author:`…) : retiré. Le numéro et le titre vont dans l'entrée, la version dans `version_document`. Les noms et adresses des auteurs ne sont pas repris (données personnelles, comme pour les RFC) ; `attribution` nomme les auteurs tels que la PEP demande à être citée.
- **Directives** :
  - `.. code-block:: python` et un paragraphe terminé par `::` deviennent un bloc de code délimité, avec le langage quand il est connu ;
  - `.. note::`, `.. warning::` et les autres encadrés deviennent une citation `> **Note** : …` ;
  - `.. contents::` et `.. sectnum::` sont retirés (le sommaire vient de `lire_texte`).
- **Rôles** : `:pep:`8`` devient `PEP 8`, avec un lien si la PEP est dans la base ; `:func:`len`` et les autres rôles de code deviennent `` `len` ``.
- **Tableaux** (simples `===` ou en grille `+---+`) : un tableau Markdown, ou un bloc de code si une cellule contient plusieurs paragraphes.
- **Liens** : `` `texte <url>`_ `` et les cibles `.. _nom: url` deviennent des liens Markdown en ligne.

```rst
Code Lay-out                    →   ## Code Lay-out
============
Indentation                     →   ### Indentation
-----------
.. code-block:: python          →   ```python
                                    …
                                    ```
```

### AsciiDoc
Sources : Zalando RESTful API Guidelines.
- **Titres** : `=` est le titre du document, `==` devient `##`, `===` devient `###`, et ainsi de suite.
- **Inclusions** : les fichiers inclus (`include::chapitre.adoc[]`) sont convertis à leur place, dans l'ordre. À `write controle`, on passe le fichier principal puis chaque fichier inclus, dans l'ordre de lecture.
- **Attributs** : les déclarations (`:toc:`, `:nom: valeur`) sont retirées, et chaque référence `{nom}` est remplacée par sa valeur.
- **Blocs délimités** : `----` (code) et `....` (littéral) deviennent des blocs de code, avec le langage de `[source,json]`. `====` (exemple) et `****` (encadré) deviennent une citation, et `____` une citation. Les commentaires `//` et `////` sont retirés.
- **Encadrés** `NOTE:`, `TIP:`, `WARNING:` : une citation `> **Note** : …`.
- **Identifiants de règles** : une règle numérotée (`[#118]` devant un titre, ou un titre `== {MUST} … [#118]`) garde son numéro en tête de titre (`### 118 — MUST use lowercase…`), pour que `lire_texte` la renvoie seule. Le schéma d'identifiant est noté dans [lexique.md](lexique.md).
- **Ancres et renvois** : `<<ancre,texte>>` devient un lien vers la section du texte.

```asciidoc
[#118]                          →   ### 118 — MUST use snake_case for property names
=== {MUST} use snake_case …
```

### HTML
Sources : WCAG, Google AIP, guides publiés seulement en HTML.
- **Contenu principal seulement** : on part de l'élément `<main>` (ou, à défaut, de l'article). L'en-tête, les menus, la barre latérale, le pied de page, les scripts et les styles sont retirés. `write controle` ne compte que les titres de `<main>` quand la page en a un.
- **Titres** : `<h1>` est le titre du document, `<h2>` devient `##`, et ainsi de suite. Le texte du titre est repris sans ses balises internes, et les entités sont décodées (`&#39;` donne `'`).
- **Ancres** : l'`id` d'un titre qui sert d'identifiant (critère WCAG `1.4.3`, AIP-121) est repris en tête du titre (`### 1.4.3 Contrast (Minimum)`).
- **Tableaux** : un tableau Markdown ; un tableau à cellules fusionnées ou imbriquées reste en HTML.
- **Encadrés** (`<aside>`, `class="note"`) : une citation `> **Note** : …`.
- **Code** : `<pre><code class="language-x">` devient un bloc délimité ```` ```x ````.
- **Liens** : les liens relatifs deviennent des URL absolues de la source (voir [Règles communes](#règles-communes)).

```html
<main>                          →   (le contenu de main seulement)
<h2 id="intro">Introduction</h2> →  ## Introduction
<pre><code class="language-json">   ```json
```

## Conversion et contrôle
- **Contrôle des titres** : `write controle <nom> <fichier source>…` compare les titres de `_textes/<nom>.md` à ceux des fichiers source (copie locale dans `_cache/`), lus dans l'ordre donné. Le format est déduit de l'extension (`.md`, `.rst`, `.adoc`, `.html`). Les titres placés dans un bloc de code ou un commentaire ne comptent pas, ni, en HTML, ceux qui sont hors de `<main>`. Le titre du document n'est pas compté quand c'est le seul titre de niveau 1 et qu'il vient en premier. Les deux nombres doivent être égaux, sinon la commande sort avec le code 1 et désigne le premier titre qui diffère. La comparaison des titres ignore la casse, les accents, la ponctuation et la numérotation. Une source découpée en pages (Code Review Guide) se contrôle en passant toutes ses pages, dans l'ordre.

  ```bash
  cd tools
  go run ./cmd/write controle semver ../_cache/semver/semver.md
  # semver : 17 titres dans la source, 17 dans le texte : conforme
  ```

- **Contrôle après conversion** : `write controle` et `write lint` doivent passer sans erreur, et `lire_texte` doit renvoyer un sommaire conforme à la table des matières de la source.
- **Mise à jour** : `write maj` signale les textes en retard sur leur source ; rien n'est téléchargé ni reconverti sans accord.

## RFC
Les RFC de l'IETF utiles au développement (décision D9) ont une entrée `10-referentiels/rfc-N.md` (`type: referentiel`, `organisme: IETF`, `langue: en`, `lien: https://www.rfc-editor.org/rfc/rfcN`) et un texte `_textes/rfc-N.md`. Le titre de l'entrée reprend le titre officiel, suivi de la série quand elle existe : `"RFC 9325 — Recommendations for Secure Use of … (BCP 195)"`.

### Seules les RFC en vigueur
On n'intègre que des RFC **en vigueur à la date de conversion** : ni « Obsoleted by », ni Historic. La vérification se fait avec `rfc-index.txt` (index officiel du RFC Editor, non versionné). Aucun statut n'est stocké (pas de champ « obsolète », « remplacée par » ni « mise à jour par ») : il deviendrait faux. Une RFC remplacée plus tard est remplacée dans la base par son successeur ; `write rfc --statut --source <dossier>` relit un `rfc-index.txt` récent et liste les RFC de la base qui ne sont plus en vigueur, ainsi que celles mises à jour par des RFC absentes de la base (pistes d'ajout).

Seules les relations **figées**, déclarées par la RFC elle-même dans son en-tête, sont stockées dans le texte : `met_a_jour` (« Updates ») et `remplace` (« Obsoletes »). Elles ne changent jamais. Le serveur MCP en déduit l'inverse à chaque appel, parmi les RFC de la base : `mise_a_jour_par` et `remplacee_par` (RFC 9325 → mise à jour par RFC 9852 et RFC 10015, qui la citent dans leur `met_a_jour`). Les exemples de cette section (RFC 9325 et suivantes) viennent du corpus de CyberSource, dont la procédure est reprise telle quelle.

### Conversion par `write rfc`
La conversion n'est **pas** faite par l'IA mais par la commande `write rfc` (détails : [outillage.md](outillage.md)), à partir des fichiers officiels `rfcN.txt` :

```bash
cd tools
go run ./cmd/write rfc --source "<dossier des rfcN.txt>"          # toutes les entrées RFC sans texte
go run ./cmd/write rfc --source "<dossier>" --force 9325           # reconvertir une RFC existante
go run ./cmd/write rfc --source "<dossier>" --sortie /tmp/x 9325   # aperçu hors de _textes/
```

Pour ajouter une RFC : créer l'entrée, lancer `write rfc`, puis `write lint` et `write index`. Si `rfc-index.txt` est dans le dossier source, la commande refuse une RFC obsolète ou historique, sauf avec `--force`.

Frontmatter produit :

```yaml
---
entree: 10-referentiels/rfc-9325.md
texte_source: https://www.rfc-editor.org/rfc/rfc9325.txt
version_document: "BCP 195 (2022-11), RFC 9325"
met_a_jour: [RFC 5288, RFC 6066]
remplace: [RFC 7525]
attribution: "IETF Trust et les auteurs du document, RFC 9325"
licence_lien: https://trustee.ietf.org/license-info
modifications: "converti en Markdown ; retirés : …"
converti_le: 2026-12-10
---
```

`met_a_jour` et `remplace` ne sont écrits que s'ils sont non vides ; ils viennent de `rfc-index.txt` (« Updates », « Obsoletes ») ou, à défaut, des lignes `Updates:` et `Obsoletes:` de l'en-tête. `write lint` vérifie leur forme (liste de `RFC N`).

`version_document` a la forme `"<catégorie> (<AAAA-MM>), RFC N"`. La catégorie est la série (`BCP 195`, `STD 13`) ou, à défaut, le statut de l'index (`Proposed Standard`, `Draft Standard`, `Informational`…).

### Éléments retirés
- Bloc d'en-tête, Status of This Memo, Copyright Notice, Table of Contents.
- En-têtes et pieds de page (`RFC 9325 … November 2022`, `… [Page 5]`) et sauts de page.
- **Données personnelles** : Authors' Addresses, remerciements et contributeurs, noms des auteurs des références (en tête, et devant chaque document d'une référence de série `[BCP195]`). Une adresse e-mail ou un nom de personne restant dans le texte est remplacé par `[données personnelles retirées]`.

### Mise en forme
- `## Abstract`, puis les sections avec leur ponctuation (`## 3. Title`, `### 3.1. Title`), les annexes (`## Appendix A. Title`) et les références (`## 8. References`, `### 8.1. Normative References`).
- Références en liste `- [RFC2119] …`. Quand la RFC citée est dans la base, la ligne se termine par `Entrée de la base : [RFC 2119](../10-referentiels/rfc-2119.md)`. Une référence de série (`[BCP195]`, `[STD13]`) renvoie à chaque RFC de la base qu'elle cite (`Entrées de la base : [RFC 8996](…), [RFC 9325](…)`).
- Paragraphes recollés sur une ligne, y compris à travers un saut de page ; puces et listes numérotées en listes Markdown.
- Glossaires (`$ terme`, RFC 4949 et 6973) : un titre par terme, un niveau sous la section (`### 3DES`), suivi de la définition. Des synonymes présentés ensemble partagent un titre (`### Diffie-Hellman / Diffie-Hellman-Merkle`). `lire_texte` renvoie ainsi une définition seule.
- Figures, ABNF, code et art ASCII dans des blocs de code, avec le texte exact. Les tableaux du format v3 (`+===+`) deviennent des tableaux Markdown quand l'analyse réussit, sinon ils restent en bloc de code.

### Annexe d'exigences BCP 14
Si la RFC cite BCP 14 (RFC 2119 ou RFC 8174), le texte se termine par une annexe générée, `## Annexe WriteSource — Exigences BCP 14`. Elle reprend **mot pour mot** chaque phrase qui contient un mot-clé normatif, regroupée par section :

```markdown
### §3.1.1 SSL/TLS Protocol Versions

- **E1** · MUST NOT · §3.1.1 — Implementations MUST NOT negotiate SSL version 2.
```

- Mots-clés retenus, en majuscules uniquement : MUST, MUST NOT, REQUIRED, SHALL, SHALL NOT, SHOULD, SHOULD NOT, RECOMMENDED, NOT RECOMMENDED. MAY et OPTIONAL sont exclus (permissifs, ils ajoutent du bruit).
- Ne comptent pas : un mot-clé entre guillemets (phrase type de la section Terminology, citation) ou suivi d'un trait d'union (« MUST-level »).
- Dans un tableau, une cellule qui ne contient que le niveau (`MUST`, `SHOULD+`, `MUST-` : RFC 8221, 8247) est aussi retenue.
- Les identifiants `E1`, `E2`… sont séquentiels et uniques **dans leur texte** seulement. Lecture et citation : [lexique.md](lexique.md).

### Contrôle
`write lint` doit passer sans erreur ni avertissement, et `lire_texte` doit renvoyer un sommaire conforme à la Table of Contents de la RFC. `write lint` avertit quand le texte propre d'une section dépasse 50 000 caractères hors blocs de code : des titres ont probablement été avalés (le code et les vecteurs de test ne comptent pas). Pour une reconversion, comparer le nombre de phrases normatives du texte source et de l'annexe, et vérifier qu'aucune ligne `[Page n]` ne subsiste.

## Lecture par le MCP
`lire_texte` sans `numero` ni `section` renvoie le sommaire (numero, niveau, titre, taille). Une section se demande de deux façons, exclusives :
- `numero` : sa position dans le sommaire (champ `numero` du sommaire et des résultats de `rechercher`) ;
- `section` : son titre, son identifiant ou son numéro de chapitre, cherché en quatre passes : titre exact, puis identifiant exact (partie avant « — », ex. `R1` ne renvoie pas `R10`, `Fiche 2` ne renvoie pas `Fiche 20`), puis numéro de chapitre en tête du titre (`4` renvoie « 4. Definitions », `3.1` renvoie « 3.1. Title », pas « 3.1.1. Title »), puis correspondance partielle.

La section est renvoyée avec ses sous-sections. Si une passe trouve plusieurs sections (titre répété comme « Examples » dans chaque chapitre, ou identifiant répété dans la source), aucune n'est choisie : `lire_texte` liste les candidates avec leur numero et leur section parente, et on redemande la bonne avec `numero`. Les titres en double restent donc fidèles à la source. Un sommaire de plus de 150 sections est condensé aux niveaux de titre les plus hauts, chacun avec son nombre de `sous_sections` ; `numero` + `sommaire: true` renvoie le sommaire d'une section, paginé par 150 si besoin (glossaire plat de la RFC 4949). Un contenu de plus de 30 000 caractères est paginé (`decalage`, `tronque`, `suite`).

Le découpage en sections ignore les titres placés dans un bloc de code, y compris un bloc ouvert en tête d'un élément de liste (`2. ```` : du CommonMark valide, produit par `write rfc` quand une définition commence par du texte préformaté).

`rechercher` avec `dans_textes: true` renvoie, pour chaque texte, ses 3 sections les plus pertinentes qui contiennent tous les mots, avec un extrait placé sur le passage qui réunit le plus de termes cherchés, et le nombre total de sections trouvées. Une liste de références n'est renvoyée que si le texte ne correspond nulle part ailleurs (son score reste alors pénalisé), et la reprise d'une section dans l'annexe d'exigences (« §3.1.1 ») n'est pas renvoyée en plus de la section elle-même. La recherche ignore la casse et les accents. Un mot seul est cherché comme fragment ; les mots vides hors guillemets (« de », « la »…) sont ignorés et listés dans `ignores`. Une expression entre guillemets (`"dette technique"`) est cherchée telle quelle, en mots entiers, même coupée par un retour à la ligne, en tolérant le pluriel en « s » de chaque mot (`"dette technique"` trouve aussi « dettes techniques », et inversement). Les termes de la section 3 de [lexique.md](lexique.md#3-termes-et-variantes) sont étendus à leurs variantes (« relecture de code » cherche aussi « code review »), avec un poids moindre, et listés dans `synonymes` ; `sans_synonymes` désactive l'extension.

`exigences` lit l'annexe « Exigences BCP 14 » d'une RFC et renvoie ses phrases sous forme compacte (`id`, `niveaux`, `section`, `phrase`), filtrées par `niveau` (exact), par `section` (sous-sections comprises : `3.1` couvre `3.1.1`, pas `3.10`) et par `texte` (mêmes règles que `rechercher`), paginées par 100.
