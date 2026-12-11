# Rangement et nommage

À lire pour savoir où ranger une entrée, comment nommer un fichier ou comment la base se consulte.

## Arborescence
```
WriteSource/
├── README.md              # objectif, périmètre, navigation
├── DECISIONS.md           # décisions structurantes (D1…)
├── plan.md                # plan du projet et étapes
├── catalogue.md           # catalogue généré par write index (par type et par domaine)
├── architecture.md        # index des conventions (et repère de la racine pour write)
├── NOTICE                 # licence de l'outillage et licences des contenus
├── CLAUDE.md              # règles de travail pour Claude
├── .mcp.json              # déclaration du serveur MCP writesource
├── 10-referentiels/       # type referentiel : spécifications, normes, RFC (rfc-N.md)
├── 20-guides/             # type guide : guides de pratiques
├── 30-langages/           # type style : guides de style, un sous-dossier par langage
│   ├── go/
│   ├── ts/
│   ├── python/
│   └── rust/
├── 40-modeles/            # type modele : gabarits prêts à l'emploi
├── 50-ouvrages/           # type ouvrage : fiches de livres, sites et normes non redistribuables
├── _conventions/          # conventions détaillées, un fichier par tâche
├── _templates/            # modèles pour créer une entrée
├── _textes/               # textes intégraux convertis en Markdown (lus par le MCP)
├── _cache/                # copies locales des sources (ignoré par git)
└── tools/                 # code Go (commande write)
```

Les sous-dossiers de `30-langages/` sont créés avec leur première entrée.

## Rangement
- **Le dossier correspond au type** : une entrée de `type: guide` va dans `20-guides/`, etc. `write lint` vérifie cette correspondance, sous-dossiers compris.
- **La thématique est portée uniquement par les tags `domaines`**, et l'usage par le champ `usage` : on filtre par domaine ou par usage (`catalogue.md`, MCP), jamais par dossier.
- **Guide ou style** : un guide de style ou de conception propre à un langage (Effective Go, PEP 8, Rust API Guidelines) est un `style`, dans `30-langages/<langage>/`. Un guide transverse (Google Code Review Guide, Zalando RESTful API Guidelines) est un `guide`. Un recueil qui couvre plusieurs langages (Google Style Guides) a une entrée par langage.
- **Référentiel** : une spécification ou une norme que l'on cite (SemVer, Conventional Commits, OpenAPI, WCAG, RFC). Une RFC a une entrée `10-referentiels/rfc-N.md` (voir [textes-integraux.md](textes-integraux.md#rfc)).
- **Modèle** : un gabarit rédigé pour WriteSource, à copier tel quel (ADR, rétrospective, bilan d'étape, postmortem, checklist de relecture). Il cite ses sources dans son texte.
- **Ouvrage** : une fiche de livre, de site ou de norme dont le texte n'est pas redistribuable (`licence: copyright`). Pas de texte intégral.
- Le champ `organisme` indique l'éditeur de la page pointée par `lien` (ex. `IETF`, `Google`, `DINUM`).

```mermaid
flowchart LR
    T[_templates/] -->|modèle| E{type}
    E -->|referentiel| R[10-referentiels/]
    E -->|guide| G[20-guides/]
    E -->|style| S[30-langages/langage/]
    E -->|modele| M[40-modeles/]
    E -->|ouvrage| O[50-ouvrages/]
    X[_textes/] -.->|texte intégral, même nom| R
    X -.-> G
    X -.-> S
    DOM([domaines et usage : tags transverses]) -.-> E
```

## Consultation
- Tout est en **Markdown standard**, sans syntaxe propre à un éditeur : les liens sont des liens Markdown relatifs. Lecture dans VS Code, sur GitHub ou dans tout lecteur Markdown.
- **Lecture humaine** : [catalogue.md](../catalogue.md), généré par `write index`, liste les entrées par type puis par domaine. Il est versionné et ne se modifie pas à la main.
- **Lecture par une IA** : serveur MCP `writesource`.
- Les diagrammes sont en Mermaid, dans les documents de structure (README, `_conventions/`) seulement, pas dans les entrées.
- `write lint` ne lit que les dossiers numérotés : les fichiers de la racine et des dossiers `_…` ne sont pas des entrées et n'ont pas de frontmatter (sauf `_textes/`, voir [textes-integraux.md](textes-integraux.md)).

## Nommage des fichiers
- `kebab-case`, sans accents ni espaces : `semver.md`, `google-code-review-guide.md`, `rfc-9110.md`.
- **Le nom d'une entrée est unique dans toute la base**, sous-dossiers compris : un texte intégral porte le même nom que son entrée (`_textes/semver.md` pour `10-referentiels/semver.md`), et c'est ce nom seul qui les relie. `write lint` refuse deux entrées de même nom.
- Un guide de style garde le nom de la source : `30-langages/go/effective-go.md`, `30-langages/python/pep-8.md`. Quand une même collection couvre plusieurs langages, le nom contient le langage : `30-langages/go/google-go-style-guide.md`, `30-langages/python/google-python-style-guide.md`.
