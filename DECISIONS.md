# Décisions

Décisions structurantes de WriteSource. Chacune donne son contexte, l'option retenue et les alternatives écartées. Une décision n'est jamais réécrite : si elle change, on en ajoute une nouvelle qui la remplace, et on le signale dans l'ancienne.

## D1 — Langages couverts par des guides de style
- **Contexte** : les guides de style servent à l'IA quand elle code et à la relecture ; couvrir tous les langages disperserait l'effort.
- **Décision** : Go, TypeScript/JavaScript, Python et Rust.
- **Alternatives écartées** : se limiter aux pratiques transverses.

## D2 — Politique de licence
- **Contexte** : le dépôt est traité comme public (D5) ; tout texte importé est donc redistribué.
- **Décision** : le texte intégral n'est importé que si la licence autorise **la redistribution**, y compris à usage non commercial : CC BY, CC BY-SA, CC BY-NC, CC BY-NC-SA, CC BY-NC-ND, MIT, Apache 2.0, BSD, Licence Ouverte Etalab, domaine public. Les licences Creative Commons autorisent les modifications techniques nécessaires pour changer de format, et précisent qu'elles ne créent pas d'œuvre dérivée (CC 4.0 §2(a)(4), CC 3.0 §3) : la conversion en Markdown est donc permise, même sous ND. Un texte ND est converti **sans aucune retouche du texte** ; on peut en extraire des chapitres. Pour une licence hors CC (W3C par exemple), on vérifie au cas par cas que la conversion est permise. Pour le reste (copyright, redistribution interdite), on écrit une fiche avec le lien et un court résumé rédigé à la main, sans paraphrase du texte.
- **Alternatives écartées** : tout importer, même sous copyright ; seulement des fiches, sans texte intégral ; exclure les licences NC et ND ; paraphraser les œuvres protégées (une paraphrase suivie est une œuvre dérivée).
- **Mise en œuvre** : liste blanche dans [_conventions/licences.md](_conventions/licences.md), contrôlée par `write lint`.

## D3 — Recouvrement avec CyberSource
- **Contexte** : le développement sécurisé est déjà couvert par CyberSource.
- **Décision** : OWASP ASVS, OWASP Top 10, NIST SSDF et OpenSSF restent dans CyberSource ; WriteSource y renvoie. Les RFC font exception (D9).
- **Alternatives écartées** : dupliquer ces sources dans WriteSource.

## D4 — Outillage
- **Contexte** : CyberSource dispose d'un outillage Go éprouvé (lint, index, conversion des RFC, serveur MCP).
- **Décision** : reprendre la structure et l'outillage Go de CyberSource, puis l'adapter. On factorisera un module commun plus tard, si les deux outillages restent proches (Q6 de [plan.md](plan.md)).
- **Alternatives écartées** : un module Go commun dès le départ ; un seul serveur MCP pour les deux bases.

## D5 — Visibilité du dépôt
- **Contexte** : le dépôt est public, ou pourra l'être.
- **Décision** : tout contenu importé est considéré comme redistribué. Chaque texte intégral porte l'attribution, le lien vers sa licence et la mention des modifications (pour un texte ND : « format uniquement »). Un texte converti reste sous sa licence : CC BY-SA reste CC BY-SA, une licence NC reste NC. Un fichier `NOTICE` à la racine sépare la licence de l'outillage de celles des contenus.
- **Alternatives écartées** : un dépôt privé.

## D6 — Démarrage
- **Contexte** : l'IA connaît déjà beaucoup de ces sources ; l'utilité de la base reste à prouver.
- **Décision** : un **MVP vertical** de trois sources, une par usage, de l'import au serveur MCP, suivi d'une évaluation de l'utilité réelle avant d'étendre (étape 6.4 du plan).
- **Alternatives écartées** : importer tout le lot 1 d'emblée ; commencer par les modèles.

## D7 — Conversion des textes
- **Contexte** : les sources sont en Markdown, reStructuredText, AsciiDoc ou HTML.
- **Décision** : Claude convertit en suivant [_conventions/textes-integraux.md](_conventions/textes-integraux.md), avec une règle par format source. L'outillage Go contrôle le résultat, il ne convertit pas. Les RFC font exception : elles sont converties par `write rfc`, repris de CyberSource (D9).
- **Alternatives écartées** : un convertisseur Go HTML vers Markdown (nouvelle dépendance, rST et AsciiDoc mal couverts) ; Pandoc en dépendance système.

## D8 — Branches git
- **Contexte** : projet mené seul, par petites étapes.
- **Décision** : tout le travail se fait directement sur `main`, sans branche par étape.
- **Alternatives écartées** : une branche par étape (`feat/…`, `docs/…`), fusionnée ensuite dans `main`.

## D9 — RFC
- **Contexte** : les RFC sont des références importantes pour bien écrire du code (HTTP, JSON, URI, dates, UUID, Problem Details). CyberSource en contient déjà 231, dont la plupart de celles utiles au développement. Le plan prévoyait de simples renvois.
- **Décision** : WriteSource est **autonome**. Les RFC utiles au développement y sont importées en intégral (une entrée `10-referentiels/rfc-N.md` et un texte `_textes/rfc-N.md`, selon la convention de CyberSource), même celles déjà présentes dans CyberSource. L'outillage garde le paquet `rfc` (conversion) et l'outil MCP `exigences`. D3 reste valable pour les sources de sécurité.
- **Alternatives écartées** : importer seulement les RFC absentes de CyberSource, sans doublon ; se limiter à des renvois, sans paquet `rfc`.
- **Conséquences** : chaque RFC présente dans les deux bases est suivie deux fois (`write maj` et `cyber maj`). La licence IETF Trust a été vérifiée le 2026-12-11 (voir [_conventions/licences.md](_conventions/licences.md#rfc)).
