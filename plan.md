# Plan de WriteSource

Ce document définit le cadre de WriteSource : objectif, décisions déjà prises, sources retenues et étapes de développement. Il fait foi tant que `README.md`, `architecture.md` et `_conventions/` ne sont pas rédigés ; ces documents le remplaceront au fil des étapes.

## Sommaire
1. [Objectif](#1-objectif)
2. [Décisions prises](#2-décisions-prises)
3. [Sources retenues](#3-sources-retenues)
4. [Couverture par usage](#4-couverture-par-usage)
5. [Architecture cible](#5-architecture-cible)
6. [Étapes de développement](#6-étapes-de-développement)
7. [Vérification](#7-vérification)
8. [Questions ouvertes](#8-questions-ouvertes)
9. [Risques](#9-risques)
10. [Suggestions](#10-suggestions)

## 1. Objectif
WriteSource est une base de connaissances **locale** (consultée hors ligne ; le dépôt est traité comme public, voir D5) sur les bonnes pratiques du métier de développeur. Elle est écrite en Markdown standard et interrogée par un serveur MCP, sur le modèle de [CyberSource](https://github.com/NL-Des/CyberSource).

Elle sert trois usages :
- **Aide à l'IA quand elle code** : conventions de langage, conception d'API, architecture d'application.
- **Relecture de code** : guides de relecture, guides de style, règles de lint, conventions de commit.
- **Bilans d'étape** : méthodes (rétrospective, postmortem), traçabilité des décisions, versionnage, indicateurs de livraison et de qualité.

Les sources sont importées et converties en `.md` **une fois pour toutes**. On les consulte ensuite en local, sans appel réseau, pour ne pas solliciter les API à l'excès ni consommer de bande passante inutilement. Le réseau ne sert plus qu'à vérifier, de temps en temps, si une source a été mise à jour.

## 2. Décisions prises
Ces décisions sont à reporter dans `DECISIONS.md` (étape 6.0), avec leur contexte et les alternatives écartées.

| # | Sujet | Option retenue | Alternatives écartées |
|---|---|---|---|
| D1 | Langages couverts par des guides de style | Go, TypeScript/JavaScript, Python, Rust | Pratiques transverses seulement |
| D2 | Politique de licence | Texte intégral uniquement si la licence autorise **la redistribution**, y compris à usage non commercial : CC BY, CC BY-SA, CC BY-NC, CC BY-NC-SA, CC BY-NC-ND, MIT, Apache 2.0, BSD, Licence Ouverte Etalab, domaine public. Les licences Creative Commons autorisent les modifications techniques nécessaires pour changer de format, et précisent qu'elles ne créent pas d'œuvre dérivée (CC 4.0 §2(a)(4), CC 3.0 §3) : convertir en Markdown est donc permis, même sous ND. Un texte **ND** est converti **sans aucune retouche du texte** ; on peut en extraire des chapitres, que la licence permet de partager « en tout ou en partie ». Pour une licence hors CC (W3C par exemple), vérifier au cas par cas que la conversion est permise. Pour le reste (copyright, redistribution interdite) : une fiche avec le lien et un court résumé rédigé à la main, sans paraphrase du texte | Tout importer, même sous copyright ; fiches seulement, sans texte intégral ; exclure les licences NC et ND ; paraphraser les œuvres protégées (une paraphrase suivie est une œuvre dérivée) |
| D3 | Recouvrement avec CyberSource | Le développement sécurisé (OWASP ASVS, Top 10, NIST SSDF, OpenSSF) reste dans CyberSource ; WriteSource y renvoie | Dupliquer ces sources dans WriteSource |
| D4 | Outillage | Reprendre la structure et l'outillage Go de CyberSource, puis l'adapter. Factoriser un module commun plus tard, si les deux outillages restent proches (voir Q6) | Module Go commun dès le départ ; un seul serveur MCP pour les deux bases |
| D5 | Visibilité du dépôt | Le dépôt est traité comme **public** (il l'est ou pourra l'être) : tout contenu importé est considéré comme redistribué. Chaque texte intégral porte l'attribution, le lien vers sa licence et la mention des modifications (« converti en Markdown ; modifications : … » ; pour un texte ND, uniquement « converti en Markdown, format uniquement »). Un texte converti reste sous sa licence : CC BY-SA reste CC BY-SA, une licence NC reste NC. Un fichier `NOTICE` à la racine sépare la licence de l'outillage de celles des contenus | Dépôt privé |
| D6 | Démarrage | Un **MVP vertical** de trois sources, une par usage, de l'import au serveur MCP, puis une évaluation de l'utilité réelle avant d'étendre (étape 6.4) | Importer le lot 1 complet d'emblée ; commencer par les modèles |
| D7 | Conversion des textes | Claude convertit en suivant `_conventions/textes-integraux.md`, avec une règle par format source (Markdown, reStructuredText, AsciiDoc, HTML), comme pour les PDF de CyberSource. L'outillage Go contrôle le résultat, il ne convertit pas | Convertisseur Go HTML vers Markdown (nouvelle dépendance, rST et AsciiDoc mal couverts) ; Pandoc en dépendance système |
| D8 | Branches git | Tout le travail se fait directement sur `main`, sans branche par étape ; le §7 de `CLAUDE.md` est adapté en conséquence | Une branche par étape (`feat/…`, `docs/…`), fusionnée ensuite dans `main` |
| D9 | RFC | WriteSource est **autonome** : les RFC utiles au développement y sont importées en intégral (une entrée `10-referentiels/rfc-N.md` et un texte `_textes/rfc-N.md`, comme dans CyberSource), même celles déjà présentes dans CyberSource. L'outillage garde le paquet `rfc` et l'outil MCP `exigences`. D3 reste valable pour les sources de sécurité | Importer seulement les RFC absentes de CyberSource (pas de doublon) ; renvois seulement, sans paquet `rfc` |

## 3. Sources retenues
**Avertissement** : les licences indiquées sont **présumées** et n'ont pas encore été vérifiées en ligne. On vérifie chacune à l'import (étapes 6.4 et 6.5), sur la page de licence de la source, et on la consigne dans le champ `licence` de l'entrée. ⚠ signale une licence à confirmer en priorité ; si elle n'est pas ouverte, la source passe en *fiche seulement*.

Légende des modes d'import :
- **Intégral** : texte converti en Markdown dans `_textes/`, consultable section par section.
- **Fiche** : entrée avec frontmatter, lien et résumé rédigé à la main, sans copie du texte.
- **Renvoi** : la source de sécurité est dans CyberSource (D3) ; la fiche WriteSource pointe vers elle. Les RFC ne sont pas concernées (D9).

### 3.1 Pratiques transverses (lot 1, priorité haute)
| Thème | Source | Lien | Licence présumée | Mode |
|---|---|---|---|---|
| Relecture de code | Google Engineering Practices : *Code Review Developer Guide* | https://github.com/google/eng-practices | CC BY 3.0 | Intégral |
| Commits | Conventional Commits 1.0.0 | https://www.conventionalcommits.org/fr/v1.0.0/ | CC BY 3.0 | Intégral |
| Versions | Semantic Versioning 2.0.0 | https://semver.org/lang/fr/ | CC BY 3.0 | Intégral |
| Changelog | Keep a Changelog 1.1.0 | https://keepachangelog.com/fr/1.1.0/ | MIT | Intégral |
| Décisions | MADR (Markdown Architectural Decision Records) | https://adr.github.io/madr/ | MIT / CC0 ⚠ | Intégral |
| Documentation | Diátaxis | https://diataxis.fr/ | CC BY-SA 4.0 | Intégral |
| Architecture d'application | The Twelve-Factor App | https://12factor.net/ | ⚠ | Intégral ou fiche |
| Vocabulaire normatif | RFC 2119 et RFC 8174 (MUST, SHOULD…) | https://www.rfc-editor.org/rfc/rfc2119 | IETF Trust | Intégral (RFC, D9) |

### 3.1 bis RFC utiles au développement (lot 1, D9)
Liste initiale, à valider à l'import ; chaque RFC est vérifiée comme étant en vigueur (`write rfc --statut`). Licence : IETF Trust (voir `_conventions/licences.md`).

| Thème | RFC |
|---|---|
| Vocabulaire normatif | 2119, 8174 |
| HTTP et API | 9110 (sémantique HTTP), 9457 (Problem Details), 9205 (BCP 56, conception d'API HTTP), 8288 (Web Linking), 8820 (conception d'URI) |
| Formats de données | 8259 (JSON), 6901 (JSON Pointer), 6902 (JSON Patch), 7396 (JSON Merge Patch), 9535 (JSONPath), 4180 (CSV), 3339 (dates), 9562 (UUID) |
| Identifiants et encodages | 3986 (URI), 3629 (UTF-8), 4648 (Base64), 5234 (ABNF) |

### 3.2 Conception d'API (lot 1)
| Source | Lien | Licence présumée | Mode |
|---|---|---|---|
| Zalando RESTful API Guidelines | https://opensource.zalando.com/restful-api-guidelines/ | CC BY 4.0 | Intégral |
| Google API Improvement Proposals (AIP) | https://google.aip.dev/ | ⚠ | Intégral ou fiche |
| Microsoft REST API Guidelines | https://github.com/microsoft/api-guidelines | ⚠ | Intégral ou fiche |
| OpenAPI Specification 3.1 | https://spec.openapis.org/oas/v3.1.0 | Apache 2.0 | Intégral |
| RFC 9457 (Problem Details for HTTP APIs) et RFC 9110 (sémantique HTTP) | https://www.rfc-editor.org/rfc/rfc9457 | IETF Trust | Intégral (RFC, D9) |

### 3.3 Méthode et bilans d'étape (lot 1)
| Source | Lien | Licence présumée | Mode |
|---|---|---|---|
| Scrum Guide 2020 | https://scrumguides.org/ | CC BY-SA 4.0 | Intégral |
| The Kanban Guide | https://kanbanguides.org/ | CC BY-SA 4.0 ⚠ | Intégral |
| Manifeste agile et ses 12 principes | https://agilemanifesto.org/iso/fr/manifesto.html | reproduction libre avec mention | Intégral |

### 3.4 Qualité, accessibilité, écoconception (lot 1)
| Source | Lien | Licence présumée | Mode |
|---|---|---|---|
| WCAG 2.2 (W3C) | https://www.w3.org/TR/WCAG22/ | W3C Document License ⚠ (l'ancienne version interdit les œuvres dérivées ; la *W3C Software and Document License* les autorise) | Intégral si les œuvres dérivées sont autorisées, sinon fiche avec liens vers les critères |
| RGAA 4.1 (DINUM) | https://accessibilite.numerique.gouv.fr/ | Licence Ouverte 2.0 | Intégral |
| RGESN : référentiel général d'écoconception de services numériques (Arcom, DINUM) | https://ecoresponsable.numerique.gouv.fr/publications/referentiel-general-ecoconception/ | Licence Ouverte 2.0 | Intégral |
| Critères du badge OpenSSF Best Practices | https://www.bestpractices.dev/ | ⚠ | Fiche (lien et résumé) : absente de CyberSource, et le texte intégral irait contre D3 |
| Métriques CHAOSS (santé des projets open source) | https://chaoss.community/ | ⚠ | Intégral ou fiche |

### 3.5 Guides de style par langage (lot 2)
| Langage | Source | Lien | Licence présumée | Mode |
|---|---|---|---|---|
| Transverse | Google Style Guides | https://google.github.io/styleguide/ | CC BY 3.0 | Intégral |
| Go | Effective Go | https://go.dev/doc/effective_go | CC BY 4.0 (doc) / BSD (code) ⚠ | Intégral |
| Go | Go Code Review Comments | https://go.dev/wiki/CodeReviewComments | ⚠ | Intégral |
| Go | Google Go Style Guide | https://google.github.io/styleguide/go/ | CC BY 3.0 | Intégral |
| Go | Go Proverbs | https://go-proverbs.github.io/ | ⚠ | Fiche |
| TS/JS | TypeScript Handbook | https://www.typescriptlang.org/docs/handbook/ | CC BY 4.0 ⚠ | Intégral |
| TS/JS | Google TypeScript Style Guide | https://google.github.io/styleguide/tsguide.html | CC BY 3.0 | Intégral |
| TS/JS | MDN, guide JavaScript | https://developer.mozilla.org/fr/docs/Web/JavaScript/Guide | CC BY-SA 2.5 | Intégral (sélection de chapitres) |
| Python | PEP 8, PEP 20, PEP 257, PEP 484 | https://peps.python.org/pep-0008/ | domaine public | Intégral |
| Python | Google Python Style Guide | https://google.github.io/styleguide/pyguide.html | CC BY 3.0 | Intégral |
| Rust | Rust API Guidelines | https://rust-lang.github.io/api-guidelines/ | MIT / Apache 2.0 | Intégral |
| Rust | Rust Style Guide | https://doc.rust-lang.org/style-guide/ | MIT / Apache 2.0 | Intégral |
| Rust | Clippy, liste des lints | https://rust-lang.github.io/rust-clippy/ | MIT / Apache 2.0 | Intégral (index des lints) |

### 3.6 Licences non commerciales ou sans modification (lot 3)
Ces textes sont libres d'accès, mais leurs licences interdisent l'usage commercial et, pour certaines, la modification. Les licences CC autorisent la conversion de format (D2) : les textes CC sont donc importés en **intégral**, à usage non commercial, avec attribution. Un texte ND est converti **sans aucune retouche du texte** (Q1 et Q5 tranchées). SWEBOK, dont la redistribution est interdite, reste en fiche.

| Source | Lien | Licence présumée | Intérêt principal | Mode |
|---|---|---|---|---|
| *Software Engineering at Google* | https://abseil.io/resources/swe-book | CC BY-NC-ND 4.0 | Tests, relecture, dette technique, culture d'équipe | Intégral (verbatim) |
| *Site Reliability Engineering* et *The Site Reliability Workbook* | https://sre.google/books/ | CC BY-NC-ND 4.0 | Postmortems, release engineering : utile pour les bilans | Intégral (verbatim) |
| SWEBOK v4 (IEEE) | https://www.computer.org/education/bodies-of-knowledge/software-engineering | usage personnel, pas de redistribution | Référentiel des connaissances en génie logiciel | Fiche |
| *Pro Git* | https://git-scm.com/book/fr/v2 | CC BY-NC-SA 3.0 | Git | Intégral |

### 3.7 Sous copyright : fiche seulement (lot 3)
| Catégorie | Sources |
|---|---|
| Livres | *Clean Code* (R. Martin) ; *The Pragmatic Programmer* (Hunt, Thomas) ; *Refactoring* (M. Fowler) ; *A Philosophy of Software Design* (J. Ousterhout) ; *Accelerate* (Forsgren, Humble, Kim) ; *Working Effectively with Legacy Code* (M. Feathers) |
| Sites | martinfowler.com, le *bliki* (https://martinfowler.com/bliki/) : Refactoring, TestPyramid, TechnicalDebtQuadrant ; Google Testing Blog ; DORA, les quatre indicateurs de livraison (https://dora.dev/) ; Conventional Comments (https://conventionalcomments.org/) ⚠ ; Retromat, formats de rétrospective (https://retromat.org/) ⚠ |
| Normes payantes | ISO/IEC 25010 (modèle de qualité logicielle) ; ISO/IEC/IEEE 29148 (ingénierie des exigences) : une fiche qui résume les caractéristiques suffit |

Les sources marquées ⚠ dans ce tableau peuvent s'avérer sous licence ouverte ; elles passeraient alors en import intégral.

### 3.8 Exclus de WriteSource (décision D3)
OWASP ASVS, OWASP Top 10, NIST SSDF, guides OpenSSF de développement sécurisé : ils restent dans CyberSource. WriteSource y renvoie depuis ses fiches de relecture.

### 3.9 Tests et observabilité (à ajouter au lot 1 après le MVP)
Aucune source du plan initial ne couvrait les tests, alors qu'ils servent aux trois usages, ni le domaine `observabilite`. Sources candidates, toutes à vérifier :

| Thème | Source | Lien | Licence présumée | Mode |
|---|---|---|---|---|
| Tests (Go) | Documentation du paquet `testing` et articles du blog Go sur les tests | https://pkg.go.dev/testing | BSD (code) / CC BY 4.0 (doc) ⚠ | Intégral |
| Tests (Python) | Documentation pytest, « Good Integration Practices » | https://docs.pytest.org/ | MIT ⚠ | Intégral (sélection) |
| Tests (Rust) | *The Rust Programming Language*, chapitre 11 | https://doc.rust-lang.org/book/ch11-00-testing.html | MIT / Apache 2.0 | Intégral (chapitre) |
| Observabilité | Documentation OpenTelemetry (concepts, conventions sémantiques) | https://opentelemetry.io/docs/ | CC BY 4.0 ⚠ | Intégral (sélection) |

CI, conteneurs (Dockerfile) et SQL restent à arbitrer (Q7).

## 4. Couverture par usage
| Usage | Sources principales |
|---|---|
| IA qui code | Guides de style (3.5), Twelve-Factor, guides d'API (3.2), RFC 9457, OpenAPI, tests et observabilité (3.9) |
| Relecture de code | Google Code Review Guide, Conventional Comments, guides de style, Clippy, Go Code Review Comments, Conventional Commits ; CyberSource pour la sécurité |
| Bilans d'étape | Scrum Guide, Kanban Guide, DORA, SRE (postmortems), MADR, Keep a Changelog, SemVer, CHAOSS, ISO/IEC 25010 (fiche) |

## 5. Architecture cible
### 5.1 Arborescence
Elle reprend celle de CyberSource. Les dossiers propres à la cybersécurité (`50-statuts/`, `60-veille/`) disparaissent, et ceux du métier de développeur apparaissent.

| Dossier | Contenu |
|---|---|
| `10-referentiels/` | Spécifications et normes : SemVer, Conventional Commits, OpenAPI, WCAG, RGAA, RGESN, ISO 25010 (fiche) |
| `20-guides/` | Guides de pratiques : relecture, API, documentation, méthode, SRE |
| `30-langages/` | Guides de style et de conception, rangés par langage (`go-…`, `ts-…`, `python-…`, `rust-…`) |
| `40-modeles/` | Gabarits prêts à l'emploi : fiche de décision (ADR), rétrospective, bilan d'étape, postmortem, checklist de relecture |
| `50-ouvrages/` | Fiches de livres, de sites et de normes non redistribuables (SWEBOK et 3.7) |
| `_textes/` | Textes intégraux convertis en Markdown ; les RFC y sont nommées `rfc-N.md`, leur entrée étant `10-referentiels/rfc-N.md` (convention de CyberSource, D9) |
| `_templates/` | Modèles d'entrée (frontmatter pré-rempli) |
| `_conventions/` | Conventions, un fichier par tâche : `rangement.md`, `frontmatter.md`, `textes-integraux.md`, `lexique.md`, `outillage.md`, `licences.md` |
| `tools/` | Outillage Go (lint, index, conversion, détection des mises à jour, serveur MCP) |
| `catalogue.md` | Index généré de toutes les entrées |
| `NOTICE` | Licence de l'outillage, et rappel que chaque texte de `_textes/` garde la licence indiquée dans son frontmatter (D5) |
| `architecture.md` | Index des conventions ; il sert aussi de repère à l'outil pour trouver la racine du dépôt (comme dans CyberSource) |

### 5.2 Frontmatter
On part de celui de CyberSource (`titre`, `type`, `organisme`, `lien`, `domaines`, `langue`, `source`, `verifie_le`, `depot`) et on ajoute deux champs :

| Champ | Obligatoire | Valeurs |
|---|---|---|
| `licence` | oui | identifiant SPDX quand il existe (`CC-BY-3.0`, `CC-BY-SA-4.0`, `MIT`, `Apache-2.0`, `etalab-2.0`…), sinon `copyright` |
| `usage` | oui | liste parmi `code` · `relecture` · `bilan` |

**Types** : `guide` · `referentiel` · `style` (guide de style d'un langage) · `modele` (gabarit) · `ouvrage` (livre ou site sous copyright).

**Domaines** (liste initiale, à figer dans `_conventions/frontmatter.md`) : `revue`, `tests`, `git`, `versions`, `documentation`, `architecture`, `api`, `formats` (formats de données des RFC : JSON, CSV, dates, URI, UUID), `methode`, `qualite`, `accessibilite`, `ecoconception`, `observabilite`, `langage-go`, `langage-ts`, `langage-python`, `langage-rust`.

Règles de lint :
- une entrée qui a un texte intégral doit avoir une licence figurant dans la liste blanche définie dans `_conventions/licences.md` (licences qui autorisent la redistribution, éventuellement non commerciale, D2) ;
- un texte intégral doit renseigner l'attribution (auteurs, titre, lien vers la licence) et la mention des modifications (D5) ;
- un texte intégral sous licence ND doit déclarer `format uniquement` comme seule modification.

### 5.3 Serveur MCP `writesource`
Il reprend les outils de CyberSource, renommés côté commande (`write` au lieu de `cyber`) :
- `rechercher` : recherche classée par pertinence (BM25), filtres par domaines, type, langue, **usage** et **licence**.
- `lire_entree` : une entrée complète.
- `lire_texte` : sommaire puis section d'un texte intégral.
- `exigences` : phrases MUST, SHOULD… des RFC importées dans WriteSource (D9) ; extension éventuelle aux règles des guides de style (voir la question Q2).
- Lexique de synonymes français-anglais adapté au métier : « relecture » ⇄ « code review », « dette technique » ⇄ « technical debt », « journal des modifications » ⇄ « changelog »…

## 6. Étapes de développement
Tout le travail se fait sur `main` (D8). Chaque étape se termine par une vérification (section 7) et donne lieu à des commits atomiques au format Conventional Commits. Rien n'est commité ni poussé sans demande explicite.

### 6.0 Cadrage documentaire
- Rédiger `README.md` (objectif, périmètre, navigation) et `DECISIONS.md` (D1 à D8).
- Ajouter un lien croisé dans le `README.md` de CyberSource. Cela touche un autre dépôt : à faire avec accord.
- **Terminé quand** : les deux fichiers existent et reprennent les sections 1 et 2 de ce plan.

### 6.1 Squelette
- Créer l'arborescence de la section 5.1 avec un `.gitkeep` par dossier vide.
- Écrire `architecture.md` et `_conventions/` en adaptant ceux de CyberSource : `rangement.md`, `frontmatter.md` avec les champs `licence` et `usage`, `licences.md` avec la liste blanche.
- Écrire `_templates/` : `ressource.md`, `style.md`, `modele.md`, `ouvrage.md`.
- **Terminé quand** : les conventions décrivent chaque champ, type et domaine, et les modèles les respectent.

### 6.2 Outillage
- Copier `CyberSource/tools/`, renommer le module Go (`writesource/tools`) et la commande (`cmd/write`).
- Adapter `internal/schema` : types, domaines, champs `licence` et `usage`.
- Ajouter au lint le contrôle de licence (règle de la section 5.2).
- Adapter `internal/mcpserver` : nom du serveur, instructions, filtres `usage` et `licence`.
- Adapter le lexique des synonymes.
- Retirer ce qui ne sert pas ici, si c'est confirmé à la lecture du code (par exemple les statuts).
- Déclarer le serveur dans `.mcp.json` pour Claude Code.
- **Terminé quand** : `go test ./...`, `go vet ./...` et `write lint` passent sur un dépôt vide ; le serveur répond à `initialize` et `tools/list`.

### 6.3 Conversion des textes
- Conformément à D7, la conversion est faite par Claude, comme celle des PDF de CyberSource ; seul `cyber rfc` y est automatisé. Rédiger `_conventions/textes-integraux.md` en partant de celui de CyberSource, avec une règle par format source : Markdown (Rust, TypeScript, SemVer), reStructuredText (PEP), AsciiDoc (Zalando), HTML (WCAG, AIP). Pour un texte sous licence ND : aucune retouche du texte (ni reformulation, ni correction, ni coupe à l'intérieur d'une section), seulement la conversion de format.
- Ajouter à l'outillage Go un **contrôle** de la conversion, sans convertisseur : nombre de titres et de sections comparé à la source, frontmatter complet (attribution, licence, version ou commit importé).
- Partir d'un **clone local du dépôt source** plutôt que d'un aspirateur de site : une seule récupération, et la mise à jour se fait par `git pull`.
- Aucune nouvelle dépendance.
- **Terminé quand** : un texte converti a un sommaire propre, passe le contrôle, et `lire_texte` en sort une section.
- **État : terminée le 2026-12-11.**
  - Règles par format rédigées dans `_conventions/textes-integraux.md`, avec un exemple de référence par format (`tools/internal/controle/testdata/`).
  - Contrôle : commande `write controle <nom> <fichier source>…`, qui compare les titres du texte à ceux de la source (Markdown, reStructuredText, AsciiDoc, HTML).
  - `version_document` obligatoire pour tout texte intégral (vérifié par `write lint`).
  - Premier texte converti : SemVer 2.0.0 (`_textes/semver.md`, 17 sections, conforme à la source).
  - Reste ouvert : faut-il donner un titre à chaque règle numérotée qui n'en a pas dans la source (les 11 règles de SemVer) ? `write controle` compterait alors des titres en trop.

### 6.4 MVP
- Conformément à D6, une source par usage, de bout en bout : SemVer (code), Google Code Review Guide (relecture), un modèle de bilan d'étape dans `40-modeles/` (bilan).
- SemVer est déjà importé (étape 6.3) : il reste à écrire les requêtes de référence qui le concernent.
- Écrire un jeu de requêtes de référence, sur le modèle de `tools/internal/mcpserver/reference_test.go` de CyberSource, avec au moins une requête par usage.
- **Porte de décision** : en session réelle, l'IA trouve-t-elle la bonne entrée et cite-t-elle la bonne section, mieux que sans la base ? Si non, revoir l'approche avant d'importer davantage.
- **Terminé quand** : les requêtes de référence passent, et l'essai en session est concluant.
- **État : terminée le 2026-12-11.**
  - Google Code Review Developer Guide importé (`20-guides/google-code-review-guide.md`, licence CC BY 3.0 vérifiée dans le `LICENSE` du dépôt) : les 13 pages de `review/` en un seul texte, 89 titres, conforme à la source.
  - Modèle `40-modeles/bilan-etape.md`, calé sur le compte rendu de fin de tâche de `CLAUDE.md`.
  - Requêtes de référence : 9 requêtes, au moins deux par usage, dans `tools/internal/mcpserver/reference_test.go`.
  - Lexique : « CL » et « changelist » ajoutés comme variantes de « demande de fusion » (terme du Code Review Guide).
  - `write controle` ignore les attributs de générateur en fin de titre (`{#ancre}`), présents dans les sources Jekyll.
  - Porte de décision (essai en session réelle, 2026-12-11) : un terme écrit avec les mots du texte fait remonter la bonne section en tête (« small CLs », « pushback », « incompatible ») ; en revanche, les requêtes naturelles ou mêlant français et anglais ne renvoyaient rien (« pushback reviewer », « relecture lente », « incompatible API version majeure »), parce que tous les mots devaient être présents dans une même section. Décision : corriger avant le lot 1.
  - Correction : si aucun résultat ne contient tous les mots, `rechercher` se replie sur ceux qui en contiennent au moins un, et le signale par le champ `repli` ; synonymes ajoutés (version majeure, mineure et corrective, changement incompatible, rapidité). Requêtes de référence portées à 14, dont les échecs constatés.

### 6.5 Lot d'import 1 : pratiques transverses, API, méthode, qualité, tests
- Pour chaque source des sections 3.1 à 3.4 et 3.9 : vérifier la licence, créer l'entrée, convertir le texte si la licence le permet, renseigner `verifie_le`.
- Enrichir les requêtes de référence au fil des imports.
- **Terminé quand** : toutes les sources du lot 1 ont une entrée, et chaque ⚠ est levée ou la source est passée en fiche.

### 6.6 Lot d'import 2 : guides de style (une sous-étape par langage)
- Ordre proposé : Go (la stack de l'outillage), puis Python, TypeScript et Rust.
- **Terminé quand** : chaque langage a au moins un guide de style et un guide de relecture ou de conception consultables section par section.

### 6.7 Lot d'import 3 : ouvrages
- Vérifier la licence exacte (version 3.0 ou 4.0) de chaque livre de la section 3.6, puis importer en intégral *Software Engineering at Google*, *SRE*, *The Site Reliability Workbook* et *Pro Git*, sans retouche du texte pour les licences ND.
- Rédiger les fiches de SWEBOK et de la section 3.7 : lien, court résumé personnel et chapitres utiles, sans recopier ni paraphraser le texte.
- **Terminé quand** : chaque texte intégral passe le contrôle de conversion et le lint avec sa licence NC ou ND ; chaque fiche passe le lint avec `licence: copyright` ou la licence correspondante.

### 6.8 Modèles de travail
- Le modèle de bilan d'étape est déjà rédigé au MVP (6.4) : c'est un **compte rendu** (fait, vérifié, écarts au plan, décisions). La rétrospective reste un modèle distinct, centré sur la façon de travailler (ce qui a marché, ce qui a coincé, actions) ; elle peut s'appuyer sur un bilan, sans le répéter.
- Rédiger dans `40-modeles/` les autres gabarits, chacun lié à ses sources :
  - fiche de décision (ADR), d'après MADR ;
  - rétrospective, d'après le Scrum Guide et Retromat, distincte du bilan d'étape (voir ci-dessus) ;
  - postmortem, d'après SRE ;
  - bilan d'étape : ajouter au modèle existant les indicateurs DORA et de qualité ISO 25010 ;
  - checklist de relecture, d'après le Google Code Review Guide et Conventional Comments.
- **Terminé quand** : chaque modèle est utilisable tel quel et cite ses sources.

### 6.9 Mises à jour
- Adapter `internal/maj` de CyberSource pour détecter les nouvelles versions des sources importées : nouveau commit du dépôt source, nouvelle version de la spécification. Celui de CyberSource suit surtout des PDF par empreinte, et les tags GitHub d'un seul dépôt : c'est une réécriture partielle plus qu'une adaptation.
- Écrire un skill `maj-docs` propre à WriteSource, en s'inspirant de `.claude/skills/maj-docs/SKILL.md` de CyberSource (même règle : rien n'est téléchargé ni reconverti sans accord), mais centré sur les dépôts git.
- **Terminé quand** : `write maj` signale qu'un texte est en retard sur sa source, sans rien télécharger d'autre que les métadonnées.

## 7. Vérification
| Contrôle | Commande ou méthode |
|---|---|
| Tests et analyse statique | `go test ./...` et `go vet ./...` dans `tools/` |
| Conformité des entrées | `write lint` : champs obligatoires, valeurs connues, licence de la liste blanche, attribution et mention des modifications pour tout texte intégral |
| Utilité | Requêtes de référence (au moins une par usage) qui renvoient la bonne entrée en tête ; essai en session réelle à la porte de décision du MVP (6.4) |
| Catalogue | `write index` régénère `catalogue.md` sans erreur ni différence inattendue |
| Serveur MCP | Dans Claude Code : `rechercher "code review"` renvoie le Google Code Review Guide ; `rechercher` avec `usage: bilan` renvoie les sources de méthode ; `lire_texte` sort une section de PEP 8 |
| Renvois vers CyberSource | Chaque renvoi (sources de sécurité, D3) pointe vers une entrée qui existe dans CyberSource |

## 8. Questions ouvertes
| # | Question | Option par défaut tant que ce n'est pas tranché |
|---|---|---|
| Q1 | ~~Importer en texte intégral les livres sous licence CC BY-NC-ND ?~~ **Tranchée** : oui, la conversion de format est permise par les licences CC (D2), sans retouche du texte | Intégral (verbatim) |
| Q2 | Étendre l'outil `exigences` aux règles des guides de style (« Do / Don't », « should / should not ») ? | Non : `exigences` reste limité aux RFC |
| Q3 | Faut-il des traductions françaises (SemVer, Conventional Commits et Keep a Changelog en ont), ou seulement la version originale ? | Version originale, plus la traduction officielle quand elle existe |
| Q4 | ~~Où placer les RFC utiles au développement ?~~ **Tranchée par D9** : importées en intégral dans WriteSource, même si CyberSource les contient déjà | Intégral |
| Q5 | ~~Les licences NC (non commerciales) entrent-elles dans la liste blanche ?~~ **Tranchée** : oui, le dépôt n'a pas d'usage commercial | Intégral |
| Q6 | Pour l'outillage (D4) : copier celui de CyberSource, ou garder un seul binaire paramétré par un fichier de configuration propre à chaque dépôt (deux serveurs MCP, un seul code) ? | Copie, comme le prévoit D4 |
| Q7 | Couvrir aussi la CI, les conteneurs (Dockerfile) et le SQL ? | Non, à revoir après le lot 1 |

## 9. Risques
| Risque | Effet | Parade |
|---|---|---|
| Licence mal identifiée | Redistribution de contenu protégé, le dépôt étant public | Contrôle de licence par le lint ; vérification manuelle consignée dans `verifie_le` ; fiche seulement en cas de doute |
| Sources qui évoluent (guides de style, MDN) | Textes locaux obsolètes | Version ou commit importé noté dans le frontmatter ; détection des mises à jour (étape 6.9) |
| Base peu utilisée par l'IA | Effort d'import sans bénéfice : l'IA connaît déjà beaucoup de ces sources | Porte de décision du MVP (6.4) ; requêtes de référence |
| Divergence entre l'outillage de WriteSource et celui de CyberSource | Double maintenance | Noter les écarts dans `_conventions/outillage.md` ; factoriser plus tard (suggestion S3) |
| Retouche involontaire d'un texte ND lors de la conversion | Œuvre dérivée, interdite par la licence | Règle « aucune retouche » dans `_conventions/textes-integraux.md` ; contrôle de conversion (6.3) ; lint sur la mention `format uniquement` |
| Textes RFC divergents entre WriteSource et CyberSource (D9) | Deux versions d'une même RFC, l'une obsolète | `write rfc --statut` et `write maj` dans WriteSource, `cyber maj` dans CyberSource ; même convention de conversion |
| Base trop volumineuse (MDN, WCAG) | Recherche bruitée, contexte de l'IA saturé | Importer une sélection de chapitres ; s'appuyer sur la lecture section par section |

## 10. Suggestions
| # | Suggestion | Intérêt | Coût | Priorité |
|---|---|---|---|---|
| S1 | Rendre le champ `licence` obligatoire et le faire contrôler par le lint dès l'étape 6.2 | Garantit le respect de la décision D2 | faible | haute |
| S2 | ~~Rédiger les modèles de `40-modeles/` tôt~~ **Intégrée** : le modèle de bilan d'étape fait partie du MVP (6.4) | WriteSource sert aux bilans dès le début | faible | — |
| S3 | Extraire un module Go commun à CyberSource et WriteSource (recherche, lecture de textes, serveur MCP) | Une seule implémentation à maintenir | moyen | basse, après stabilisation |
| S4 | Ajouter un outil MCP `checklist` qui assemble une liste de relecture selon le langage et le type de changement | Relectures plus systématiques | moyen | basse |
| S5 | Vérifier la même question de licence pour CyberSource, s'il est public (simple suggestion, aucune action prévue dans ce plan) | Cohérence avec D5 | faible | moyenne |
