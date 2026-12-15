# Lexique des textes intégraux

À lire pour interpréter les identifiants, les niveaux et le vocabulaire des textes de `_textes/`, ou pour choisir les mots d'une recherche. Les textes sont repris mot pour mot : ce lexique ne les modifie pas, il dit comment les lire.

La recherche du MCP ignore la casse et les accents : `écoconception` et `ecoconception` sont donc déjà équivalents. Les synonymes français-anglais de la section 3 sont ajoutés automatiquement à la requête.

## 1. Identifiants

| Schéma | Documents | Lecture | Exemple |
|---|---|---|---|
| `§N.N` | RFC | Section de la RFC (numéro du titre, sans le point final). C'est la forme de citation à privilégier : « RFC 9110 §9.2.1 ». | `§9.2.1` |
| `En` | RFC (annexe WriteSource) | Exigence n de l'annexe « Exigences BCP 14 », générée à la conversion. Unique **seulement dans sa RFC** et renumérotée si la RFC est reconvertie : citer d'abord la section (« RFC 9110 §9.2.1, E4 »). | `E12` |
| `RFC N`, `BCP n`, `STD n` | RFC | Numéro de document, et série qui regroupe une ou plusieurs RFC (BCP = bonne pratique, STD = standard Internet). Une série survit aux remplacements de RFC. | `RFC 9110`, `BCP 56`, `STD 97` |
| `[RFCxxxx]`, `[Clé]` | RFC | Renvoi vers une référence listée dans `## N. References` ; la ligne donne le lien `Entrée de la base : …` quand la RFC citée est dans la base. | `[RFC2119]`, `[HTTP]` |
| `[^n]` | tous | Note de bas de page. | `[^12]` |

Les schémas propres aux autres sources (numéros de PEP, règles des guides de style, critères WCAG, identifiants de règles Zalando…) sont ajoutés ici à leur import.

## 2. Niveaux et échelles

| Échelle | Document | Valeurs (ordre croissant) | Où la lire |
|---|---|---|---|
| Exigence BCP 14 (RFC 2119, RFC 8174) | RFC, et toute spécification qui s'y réfère (SemVer, Conventional Commits, OpenAPI) | MAY = OPTIONAL (permis) < SHOULD = RECOMMENDED (attendu, sauf raison valable et comprise) < MUST = REQUIRED = SHALL (obligatoire). Formes négatives : SHOULD NOT = NOT RECOMMENDED < MUST NOT = SHALL NOT (interdit). | dans la phrase ; colonne `· MOT-CLÉ ·` de l'annexe des RFC |
| Statut de RFC | RFC | Informational, Experimental (pas des standards) ; Proposed Standard < Draft Standard < Internet Standard (STD) ; BCP = bonne pratique, de même force qu'un standard | `version_document` du texte |

**RFC** :
- Seuls les mots-clés **en majuscules** sont normatifs (RFC 8174) : « must » ou « should » en minuscules ont leur sens ordinaire en anglais, et ne figurent pas dans l'annexe d'exigences. MAY et OPTIONAL sont normatifs mais exclus de l'annexe.
- **Proposed Standard** est un vrai standard, et la plupart des protocoles en vigueur en restent à ce statut : il ne signifie pas « brouillon ». Les brouillons sont les Internet-Drafts, absents de la base.
- Une RFC n'est jamais modifiée : elle est mise à jour (« Updated by ») ou remplacée (« Obsoleted by »). La base ne contient que des RFC en vigueur à leur conversion.

## 3. Termes et variantes

Les textes emploient plusieurs formes pour une même notion, en français et en anglais. Le serveur MCP s'appuie sur ce tableau : `rechercher` cherche aussi les variantes d'un terme (« relecture de code » trouve « code review »), les liste dans `synonymes` et leur donne un poids moindre que la forme écrite ; `sans_synonymes` désactive l'extension. La table du code (`tools/internal/textes/synonymes.go`) ne contient que des formes présentes ici : `go test` le vérifie. Pour ajouter un synonyme, l'écrire d'abord dans ce tableau, puis dans la table du code.

| Terme | Sens | Variantes dans les textes | Lecture |
|---|---|---|---|
| relecture de code | examen d'un changement par un pair avant fusion | `revue de code`, `code review` | — |
| relecture | examen d'un changement ou d'un document | `revue`, `review` | Forme courte, étendue seulement quand elle n'est pas suivie de « de code ». |
| relecteur | personne qui relit | `reviewer` | — |
| rapidité | délai de réponse, d'une relecture par exemple | `vitesse`, `speed` | « vitesse de relecture » trouve *Speed of Code Reviews*. Les adjectifs (« lent », « rapide ») ne sont pas étendus : la recherche se replie sur les autres mots. |
| dette technique | coût futur des raccourcis pris aujourd'hui | `technical debt` | — |
| journal des modifications | liste des changements notables par version | `changelog` | — |
| versionnage sémantique | numérotation MAJEUR.MINEUR.CORRECTIF | `semantic versioning`, `SemVer` | — |
| version majeure | numéro qui change lors d'un changement incompatible | `major version` | — |
| version mineure | numéro qui change lors d'un ajout compatible | `minor version` | — |
| version corrective | numéro qui change lors d'une correction compatible | `patch version` | « patch » seul n'est pas étendu (JSON Patch, correctif de code). |
| changement incompatible | changement qui casse les utilisateurs d'une API | `rupture de compatibilité`, `breaking change`, `backwards incompatible` | SemVer emploie surtout « backwards incompatible ». |
| gestion de versions | suivi de l'historique du code | `contrôle de version`, `version control` | — |
| message de commit | description d'un commit | `commit message` | — |
| demande de fusion | proposition de changement à relire et fusionner | `pull request`, `merge request`, `changelist`, `CL` | « CL » (changelist) est le terme du Google Code Review Guide, qui l'emploie partout : il est étendu, en mot entier seulement. « PR » et « MR » ne sont pas étendus (trop courts). |
| test unitaire | test d'une unité isolée | `unit test` | — |
| test d'intégration | test de plusieurs composants ensemble | `integration test` | — |
| test de bout en bout | test du système complet, du point de vue de l'utilisateur | `end-to-end test` | « E2E » n'est pas étendu. |
| couverture de code | part du code exécutée par les tests | `code coverage` | — |
| intégration continue | intégration et vérification automatiques à chaque changement | `continuous integration` | « CI » n'est pas étendu (trop court). |
| livraison continue | code toujours prêt à être déployé | `continuous delivery` | « CD » est ambigu (livraison ou déploiement) : non étendu. |
| déploiement continu | déploiement automatique de chaque changement validé | `continuous deployment` | — |
| refactorisation | restructuration du code sans changer son comportement | `refactoring` | — |
| retour d'expérience | analyse d'un incident, sans recherche de coupable | `postmortem`, `post-mortem` | Les textes SRE emploient « postmortem ». |
| enregistrement de décision d'architecture | trace d'une décision structurante | `architecture decision record` | « ADR » n'est pas étendu. |
| guide de style | conventions d'écriture d'un langage | `style guide` | — |
| convention de nommage | règles de nommage des identifiants | `naming convention` | — |
| gestion des erreurs | traitement explicite des erreurs | `error handling` | — |
| journalisation, journaux | enregistrement des événements | `logging` | `log` seul n'est pas étendu (fragment trop fréquent). |
| observabilité | capacité à comprendre un système par ses journaux, métriques et traces | `observability` | — |
| accessibilité | utilisabilité par les personnes handicapées | `accessibility` | « a11y » n'est pas étendu. |
| écoconception | conception qui réduit l'impact environnemental | `éco-conception`, `ecodesign` | — |
| exigence | règle à respecter | `requirement` | Voir aussi les niveaux BCP 14 (§2). |
| code de statut | code numérique d'une réponse HTTP | `code d'état`, `status code` | — |
| en-tête | métadonnée d'une requête ou d'une réponse | `header` | — |
| mise en cache | conservation d'une réponse pour la réutiliser | `caching` | — |
