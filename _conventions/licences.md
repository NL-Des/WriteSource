# Licences

À lire pour décider si une source est importée en texte intégral ou décrite par une fiche, et pour renseigner les mentions de licence. Ce fichier met en œuvre les décisions D2 et D5 de [DECISIONS.md](../DECISIONS.md). Le code Go vérifie que le tableau *Liste blanche* reste identique à `tools/internal/schema`.

## Principe
- Le dépôt est traité comme **public** : tout texte importé est redistribué.
- **Texte intégral** seulement si la licence autorise la redistribution, y compris à usage non commercial. Sinon, une **fiche** : lien et court résumé rédigé à la main, sans recopier ni paraphraser le texte.
- **En cas de doute, fiche seulement.** La licence est vérifiée sur la page de licence de la source, à l'import, puis consignée dans le champ `licence` de l'entrée et datée par `verifie_le`.

## Valeurs du champ `licence`

### Liste blanche
Valeurs du champ `licence` qui permettent un texte intégral. Les identifiants sont ceux de [SPDX](https://spdx.org/licenses/) quand ils existent.

| Identifiant | Licence | Remarque |
|---|---|---|
| `CC-BY-3.0` | Creative Commons Attribution 3.0 | — |
| `CC-BY-4.0` | Creative Commons Attribution 4.0 | — |
| `CC-BY-SA-2.5` | Creative Commons Attribution, partage dans les mêmes conditions 2.5 | le texte converti reste sous CC BY-SA |
| `CC-BY-SA-3.0` | Creative Commons Attribution, partage dans les mêmes conditions 3.0 | idem |
| `CC-BY-SA-4.0` | Creative Commons Attribution, partage dans les mêmes conditions 4.0 | idem |
| `CC-BY-NC-3.0` | Creative Commons Attribution, pas d'utilisation commerciale 3.0 | usage non commercial seulement |
| `CC-BY-NC-4.0` | Creative Commons Attribution, pas d'utilisation commerciale 4.0 | idem |
| `CC-BY-NC-SA-3.0` | Creative Commons Attribution, pas d'utilisation commerciale, partage dans les mêmes conditions 3.0 | idem |
| `CC-BY-NC-SA-4.0` | Creative Commons Attribution, pas d'utilisation commerciale, partage dans les mêmes conditions 4.0 | idem |
| `CC-BY-NC-ND-3.0` | Creative Commons Attribution, pas d'utilisation commerciale, pas de modification 3.0 | conversion de format seulement, voir *Licences ND* |
| `CC-BY-NC-ND-4.0` | Creative Commons Attribution, pas d'utilisation commerciale, pas de modification 4.0 | idem |
| `CC0-1.0` | Creative Commons Zero (domaine public) | — |
| `MIT` | Licence MIT | — |
| `Apache-2.0` | Apache License 2.0 | — |
| `BSD-2-Clause` | BSD à 2 clauses | — |
| `BSD-3-Clause` | BSD à 3 clauses | — |
| `etalab-2.0` | Licence Ouverte 2.0 (Etalab) | — |
| `domaine-public` | œuvre placée dans le domaine public sans licence formelle (ex. PEP de Python) | identifiant propre à WriteSource |
| `ietf-trust` | dispositions juridiques de l'IETF Trust pour les RFC | vérifiée le 2026-12-11, voir *RFC* ; identifiant propre à WriteSource |

Toute autre licence (ex. W3C Software and Document License) est ajoutée ici après vérification que la conversion en Markdown et la redistribution sont permises, puis dans `tools/internal/schema`.

### Sources non redistribuables
`licence: copyright` : livres, sites et normes dont la redistribution est interdite ou non accordée. Seule une fiche est permise ; `write lint` refuse un texte intégral rattaché à une telle entrée.

## Licences ND
Les licences Creative Commons autorisent les modifications techniques nécessaires pour changer de format, et précisent qu'elles ne créent pas d'œuvre dérivée (CC 4.0 §2(a)(4), CC 3.0 §3). Pour un texte sous licence ND :
- **aucune retouche du texte** : ni reformulation, ni correction, ni coupe à l'intérieur d'une section ;
- on peut extraire des chapitres entiers, que la licence permet de partager « en tout ou en partie » ;
- le champ `modifications` du texte vaut exactement `format uniquement` (`write lint` le vérifie).

## Licences NC
Un texte sous licence NC reste NC une fois converti : le dépôt n'a pas d'usage commercial (Q5 de [plan.md](../plan.md)), et [NOTICE](../NOTICE) le rappelle.

## Mentions obligatoires
Chaque texte intégral porte dans son frontmatter (détail : [textes-integraux.md](textes-integraux.md)) :
- `attribution` : auteurs et titre de l'œuvre, tels que la source demande à être cités ;
- `licence_lien` : URL du texte de la licence ;
- `modifications` : ce que la conversion a changé (`format uniquement` pour une licence ND).

## RFC
Les RFC sont publiées sous les dispositions juridiques de l'IETF Trust (<https://trustee.ietf.org/license-info>). Le propriétaire du projet a vérifié le 2026-12-11 sur cette page que la reproduction intégrale et la redistribution d'une RFC sont permises, ainsi que la conversion faite par `write rfc` : retrait de la mention de copyright, du statut du mémo et des adresses des auteurs, et ajout de l'annexe d'exigences. Ces retraits et cet ajout sont déclarés dans le champ `modifications` de chaque texte.

Si ces dispositions changent, il faut refaire cette vérification avant d'importer de nouvelles RFC.
