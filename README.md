# WriteSource

Base de connaissances **locale** sur les bonnes pratiques du métier de développeur, écrite en **Markdown standard** et interrogée par un serveur MCP. Elle suit le modèle de [CyberSource](https://github.com/NL-Des/CyberSource).

Les sources sont importées et converties en Markdown **une fois pour toutes**. On les consulte ensuite hors ligne, sans appel réseau. Le réseau ne sert plus qu'à vérifier, de temps en temps, si une source a été mise à jour.

> **État** : MVP terminé et porte de décision passée (étape 6.4 de [plan.md](plan.md)) ; prochaine étape : lot d'import 1 (6.5). Trois entrées : Semantic Versioning 2.0.0, Google Code Review Developer Guide et un modèle de bilan d'étape.

## Usages
| Usage | Valeur du champ `usage` | Exemples de sources |
|---|---|---|
| Aide à l'IA quand elle code | `code` | guides de style (Go, TypeScript, Python, Rust), conception d'API, Twelve-Factor, RFC (HTTP, JSON, URI, dates) |
| Relecture de code | `relecture` | Google Code Review Guide, guides de style, Conventional Commits, Clippy |
| Bilans d'étape | `bilan` | Scrum Guide, Kanban Guide, MADR, Keep a Changelog, SemVer, postmortems SRE |

## Périmètre
- **Dans WriteSource** : pratiques transverses (relecture, commits, versions, documentation, décisions), conception d'API, méthode, qualité, accessibilité, écoconception, tests, observabilité, guides de style par langage, et les RFC utiles au développement (décision D9).
- **Hors WriteSource** : le développement sécurisé (OWASP ASVS, Top 10, NIST SSDF, OpenSSF) reste dans CyberSource ; les fiches de WriteSource y renvoient (décision D3).
- **Licences** : le texte intégral n'est importé que si sa licence autorise la redistribution ; sinon, on écrit une fiche avec le lien et un court résumé (décisions D2 et D5, détail dans [_conventions/licences.md](_conventions/licences.md)).

## Vue d'ensemble
```mermaid
flowchart LR
    E[Entrées .md<br/>frontmatter typé] --> L[write lint]
    E --> I[write index]
    I --> CAT[catalogue.md]
    E --> M[serveur MCP writesource]
    T[_textes/<br/>textes intégraux] --> M
    M --> IA((IA : code, relecture,<br/>bilans d'étape))
```

## Navigation
| Fichier | Contenu |
|---|---|
| [plan.md](plan.md) | Plan du projet : objectif, sources retenues, étapes |
| [DECISIONS.md](DECISIONS.md) | Décisions structurantes (D1 à D9), avec contexte et alternatives écartées |
| [architecture.md](architecture.md) | Index des conventions (`_conventions/`) |
| [catalogue.md](catalogue.md) | Catalogue des entrées, généré par `write index` |
| [NOTICE](NOTICE) | Licence de l'outillage et licences des contenus |

## Arborescence
| Dossier | Type d'entrée | Contenu |
|---|---|---|
| `10-referentiels/` | `referentiel` | Spécifications et normes (SemVer, OpenAPI, RFC…) |
| `20-guides/` | `guide` | Guides de pratiques (relecture, API, méthode, SRE…) |
| `30-langages/` | `style` | Guides de style et de conception, par langage |
| `40-modeles/` | `modele` | Gabarits : ADR, rétrospective, bilan d'étape, postmortem, checklist de relecture |
| `50-ouvrages/` | `ouvrage` | Fiches de livres, de sites et de normes non redistribuables |
| `_textes/` | — | Textes intégraux convertis en Markdown |

## Démarrage rapide
Prérequis : Go 1.26. Toutes les commandes se lancent depuis `tools/` :

```bash
cd tools
go run ./cmd/write lint     # valide les entrées et les textes intégraux
go run ./cmd/write index    # régénère catalogue.md
go vet ./... && go test ./...
```

Le serveur MCP est déclaré dans [.mcp.json](.mcp.json) : ouvert dans ce dépôt, Claude Code le lance lui-même (`go run ./cmd/write mcp`). Il expose quatre outils en lecture seule : `rechercher` (filtres par domaines, type, **usage**, **licence**, source et langue), `lire_entree`, `lire_texte` et `exigences`. Le détail des commandes est dans [_conventions/outillage.md](_conventions/outillage.md).
