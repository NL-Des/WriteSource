# Frontmatter des entrées

À lire pour créer ou modifier une entrée : champs, types, domaines et usages autorisés. Le code Go vérifie que les tableaux *Types*, *Domaines*, *Usages* et *Champs* ci-dessous restent identiques à `tools/internal/schema`.

## Bloc YAML
Chaque entrée des dossiers numérotés commence par un bloc YAML. Les modèles de [_templates/](../_templates/) le pré-remplissent.

```yaml
---
titre: Semantic Versioning 2.0.0
type: referentiel
organisme: semver.org
lien: https://semver.org/lang/fr/
domaines: [versions, git]
usage: [code, bilan]
licence: CC-BY-3.0
langue: fr
source: officielle
verifie_le: 2026-12-11
---
```

### Champs
| Champ | Obligatoire | Valeurs / format |
|---|---|---|
| `titre` | oui | texte libre |
| `type` | oui | voir *Types* |
| `lien` | oui | URL de la source (page officielle, dépôt, page du livre) |
| `domaines` | oui | liste, voir *Domaines* |
| `usage` | oui | liste, voir *Usages* |
| `licence` | oui | identifiant de la liste blanche de [licences.md](licences.md), ou `copyright` pour une source non redistribuable |
| `langue` | oui | `fr` · `en` |
| `source` | oui | `officielle` · `communautaire` · `commerciale` |
| `verifie_le` | oui | `AAAA-MM-JJ` : date de la dernière vérification manuelle du lien, du contenu et de la licence |
| `organisme` | non | organisme, éditeur ou auteur |
| `depot` | non | `proprietaire/nom` du dépôt GitHub de la source (information statique) |

### Types
`guide` (guide de pratiques) · `referentiel` (spécification, norme, RFC, méthode) · `style` (guide de style ou de conception d'un langage) · `modele` (gabarit prêt à l'emploi) · `ouvrage` (livre, site ou norme non redistribuable : fiche seulement)

### Usages
`code` (aide à l'IA quand elle code) · `relecture` (relecture de code) · `bilan` (bilans d'étape, rétrospectives, décisions)

### Domaines
| Tag | Périmètre |
|---|---|
| `revue` | relecture de code, commentaires de relecture, checklists |
| `tests` | stratégie de test, tests unitaires, d'intégration, de bout en bout |
| `git` | commits, branches, messages, flux de travail |
| `versions` | versionnage, journal des modifications, publication |
| `documentation` | rédaction et organisation de la documentation |
| `architecture` | architecture d'application, décisions d'architecture |
| `api` | conception d'API, HTTP, contrats (OpenAPI) |
| `formats` | formats de données et identifiants : JSON, CSV, dates, URI, UUID, encodages |
| `methode` | méthodes de travail : Scrum, Kanban, rétrospectives, postmortems |
| `qualite` | qualité logicielle, indicateurs, modèles de qualité |
| `accessibilite` | accessibilité numérique (WCAG, RGAA) |
| `ecoconception` | écoconception de services numériques (RGESN) |
| `observabilite` | journaux, métriques, traces |
| `langage-go` | Go |
| `langage-ts` | TypeScript et JavaScript |
| `langage-python` | Python |
| `langage-rust` | Rust |

**Ordre** : le premier domaine de la liste est le domaine principal de l'entrée, celui de son objet. Les suivants sont des domaines secondaires, par ordre d'importance (ex. Conventional Commits : `[git, versions]` ; RFC 9457, Problem Details : `[api, formats]`). Le filtrage sur `domaines` ne dépend pas de l'ordre.

Pour ajouter un domaine, on le déclare d'abord dans ce tableau : `write lint` refusera les valeurs inconnues. Il faut ensuite l'ajouter dans `tools/internal/schema`, sinon `go test` échoue.

## Licence
- Le champ `licence` décrit **la source**, qu'elle ait un texte intégral ou non.
- Une source sous double licence (ex. Rust : MIT ou Apache 2.0) déclare celle dont on respecte les conditions.
- Une entrée de type `ouvrage` a normalement `licence: copyright`. Une entrée qui a un texte intégral doit avoir une licence de la liste blanche : `write lint` le vérifie.
- Règles complètes : [licences.md](licences.md).

## Renvoi vers CyberSource
Une source de sécurité (décision D3) n'est pas importée : une entrée de WriteSource peut y renvoyer, avec pour `lien` l'URL officielle de la source, et dans son texte le chemin de l'entrée dans CyberSource (ex. `CyberSource : 10-referentiels/owasp-asvs.md`).

## Données dynamiques
- **Versions et dates de mise à jour** des sources : elles ne sont pas stockées dans l'entrée, car elles deviendraient vite fausses. La version importée d'un texte intégral est notée dans son propre frontmatter (`version_document`, voir [textes-integraux.md](textes-integraux.md)).
