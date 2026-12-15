# Outillage Go (`tools/`)

À lire pour lancer ou modifier les commandes `write` (lint, index, conversion des RFC, contrôle des textes convertis, détection des mises à jour, serveur MCP), ou pour connaître les écarts avec l'outillage de CyberSource.

```mermaid
flowchart LR
    ENT[entrées .md<br/>dossiers numérotés] --> L[write lint]
    ENT --> I[write index]
    I --> CAT[catalogue.md<br/>lecture humaine]
    ENT --> M[write mcp]
    SRC[rfcN.txt<br/>+ rfc-index.txt] --> R[write rfc]
    ENT --> R
    R --> TX
    CACHE[_cache/<br/>copie de la source] --> C[write controle]
    TX --> C
    WEB[sites officiels] --> MJ[write maj]
    TX --> MJ
    TX[_textes/] --> M
    M --> IA[IA : rechercher, lire_entree,<br/>lire_texte, exigences]
```

## Origine
L'outillage est une copie de celui de CyberSource (décision D4), renommée (module `writesource/tools`, commande `cmd/write`) puis adaptée. Les dépendances sont les mêmes : `gopkg.in/yaml.v3` et `github.com/modelcontextprotocol/go-sdk`.

## Commandes
Un seul binaire `write` :

| Commande | Rôle |
|---|---|
| `write lint` | valide le frontmatter des entrées (champs obligatoires, valeurs autorisées, dossier cohérent avec le type, nom unique dans la base) et celui des textes de `_textes/` (mentions de licence, licence de l'entrée en liste blanche, `format uniquement` pour une licence ND) ; avertit d'une vérification de plus de 12 mois et d'une section géante (titres avalés) |
| `write index` | génère `catalogue.md` (versionné, lecture humaine) ; une IA passe par le serveur MCP |
| `write rfc` | convertit les RFC (`rfcN.txt`) des entrées `10-referentiels/rfc-N.md` en textes `_textes/rfc-N.md`, avec les mentions de licence, l'annexe d'exigences BCP 14 et les relations figées ; `--statut` vérifie le corpus d'après un `rfc-index.txt` récent ; règles : [textes-integraux.md](textes-integraux.md#rfc) |
| `write controle` | compare les titres d'un texte converti par Claude (`_textes/<nom>.md`) à ceux de sa source (Markdown, reStructuredText, AsciiDoc ou HTML, lue dans `_cache/`) : même nombre attendu, sans compter le titre du document ; code 1 en cas d'écart, avec le premier titre qui diffère ; règles : [textes-integraux.md](textes-integraux.md#conversion-et-contrôle) |
| `write maj` | signale les documents officiels modifiés depuis leur conversion (PDF par empreinte, statut des RFC, tags GitHub) ; télécharge sur demande ; ne modifie aucun texte. Repris tel quel de CyberSource : sa réécriture pour suivre les commits des dépôts sources est prévue à l'étape 6.9 du plan |
| `write mcp` | serveur MCP `writesource` en lecture seule (outils `rechercher`, `lire_entree`, `lire_texte`, `exigences`), déclaré dans `.mcp.json` |

`write maj` est la seule commande qui accède au réseau, et seulement quand on la lance : ni les tests ni le serveur MCP n'y accèdent.

## Utilisation
Toutes les commandes se lancent depuis `tools/`. La racine du dépôt est trouvée automatiquement (premier dossier parent qui contient `architecture.md`) ; `--root <chemin>` permet d'en viser une autre.

```bash
cd tools
go run ./cmd/write lint                       # valide toutes les entrées ; code de sortie 1 en cas d'erreur
go run ./cmd/write index                      # écrit catalogue.md
go run ./cmd/write rfc --source <dossier>     # convertit les entrées RFC sans texte (--force, --sortie, numéros)
go run ./cmd/write rfc --statut --source <dossier>  # RFC de la base plus en vigueur
go run ./cmd/write controle <nom> <fichier source>…  # titres du texte converti comparés à la source
go run ./cmd/write maj [-v] [--seulement pdf|rfc|github]  # documents modifiés depuis leur conversion (réseau)
go run ./cmd/write mcp                        # serveur MCP sur stdin/stdout (lancé par le client IA)
gofmt -l . && go vet ./... && go test -race ./...   # vérifications et tests (sans réseau)
```

- `write lint` écrit une ligne par problème (`chemin: erreur: …` ou `chemin: avertissement: …`), puis le résumé `N entrées, E erreurs, A avertissements`. Un champ inconnu n'est qu'un avertissement.
- Les valeurs autorisées sont codées dans `tools/internal/schema`. Un test échoue si elles divergent des tableaux *Types*, *Domaines*, *Usages* et *Champs* de [frontmatter.md](frontmatter.md), ou de la *Liste blanche* de [licences.md](licences.md) : après un ajout là-bas, il faut mettre à jour le code.
- Les synonymes de recherche (`tools/internal/textes/synonymes.go`) doivent figurer dans la section 3 de [lexique.md](lexique.md) : un test le vérifie.
- **Intégration continue** : `.github/workflows/ci.yml` lance `gofmt`, `go vet`, `go test -race`, `write lint` et vérifie que `catalogue.md` est à jour, à chaque push et à chaque pull request.
- **Jeu de requêtes de référence** (`tools/internal/mcpserver/reference_test.go`) : recherches sur le vrai corpus, avec les documents attendus dans les premiers rangs et la taille maximale des réponses. Il s'ignore tant que `_textes/` ne contient aucun texte ; depuis l'import de SemVer, il tourne sur le vrai corpus avec ses requêtes génériques, et sera rempli au MVP (étape 6.4), avec au moins une requête par usage.

## Serveur MCP
- `rechercher` : recherche classée par pertinence (BM25), paginée ; filtres `domaines`, `type`, `usage`, `licence`, `source`, `langue` ; `dans_textes` cherche aussi dans les textes intégraux ; synonymes français-anglais. Tous les mots doivent être présents ; si aucune entrée (ou aucune section) ne les contient tous, la liste est remplacée par celle des résultats qui en contiennent au moins un, et le champ `repli` le signale (pas de repli avec un seul terme).
- `lire_entree` : une entrée complète (frontmatter, dont `usage` et `licence`, et texte).
- `lire_texte` : sommaire puis section d'un texte intégral, avec `attribution`, `licence_lien` et `modifications`.
- `exigences` : phrases MUST, SHOULD… de l'annexe d'exigences d'une RFC.

## Écarts avec CyberSource
| Élément | CyberSource | WriteSource |
|---|---|---|
| Commande, module, serveur | `cyber`, `cybersource/tools`, `cybersource` | `write`, `writesource/tools`, `writesource` |
| Types | `guide`, `referentiel`, `outil`, `depot`, `statut` | `guide`, `referentiel`, `style`, `modele`, `ouvrage` |
| Champs obligatoires | — | `usage` et `licence` en plus |
| Textes intégraux | — | `attribution`, `licence_lien`, `modifications` obligatoires ; licence de l'entrée en liste blanche ; `format uniquement` pour une licence ND |
| Noms d'entrée | uniques par convention | uniques dans toute la base, vérifié par `write lint` (sous-dossiers de `30-langages/`) |
| Liste de veille | `60-veille/sources.md`, ignorée par le lint | supprimée |
| Annexe des RFC | « Annexe CyberSource — Exigences BCP 14 » | « Annexe WriteSource — Exigences BCP 14 » |
| Synonymes | vocabulaire de la sécurité | vocabulaire du métier de développeur |
| Recherche sans résultat | liste vide (tous les mots doivent être présents) | repli sur les résultats qui contiennent au moins un mot, signalé par `repli` (porte de décision du MVP, étape 6.4) |
| Contrôle des textes convertis | — (seuls des PDF et des RFC) | `write controle` |
| Jeu de référence | une vingtaine de requêtes sur le corpus | requêtes du MVP, au moins une par usage, enrichies à chaque import |
| Intégration continue | `.github/workflows/ci.yml` | même fichier, adapté à `write` |

## Feuille de route
- **Étape 6.2** : copie et adaptation de l'outillage, contrôle de licence, filtres `usage` et `licence`. ✅
- **Étape 6.3** : contrôle de la conversion (`write controle`), `version_document` obligatoire, premier texte converti (SemVer 2.0.0). ✅
- **Étape 6.4** : jeu de requêtes de référence (au moins une par usage) ; `write controle` ignore les attributs de générateur en fin de titre Markdown (`{#ancre}`). ✅
- **Porte de décision 6.4** : repli de `rechercher` quand aucun résultat ne contient tous les mots ; synonymes du versionnage (version majeure, changement incompatible) et de la rapidité. ✅
- **Étape 6.9** : `write maj` centré sur les commits des dépôts sources, et skill `maj-docs`.
