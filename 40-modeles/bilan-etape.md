---
titre: "Bilan d'étape"
type: modele
organisme: WriteSource
lien: https://github.com/NL-Des/WriteSource/blob/main/40-modeles/bilan-etape.md
domaines: [methode, qualite, versions]
usage: [bilan]
licence: copyright
langue: fr
source: communautaire
verifie_le: 2026-12-11
---
Gabarit de compte rendu à rédiger à la fin d'une étape d'un plan de projet (ou d'une itération) : ce qui a été fait, comment c'est vérifié, ce qui s'écarte du plan, les décisions prises et ce qui reste ouvert. Il sert aussi de base à une rétrospective ou à une note de version. Il reprend le compte rendu de fin de tâche des règles de travail du projet, avec en plus les écarts au plan et la version publiée.

Sources :
- [Semantic Versioning 2.0.0](../10-referentiels/semver.md) : pour choisir le numéro de la version publiée à l'issue de l'étape (changement incompatible, ajout rétrocompatible ou correctif).
- [Google Code Review Developer Guide](../20-guides/google-code-review-guide.md) : pour la relecture des changements de l'étape (« The Standard of Code Review », « Small CLs »).

Les indicateurs de livraison (DORA) et de qualité (ISO/IEC 25010) seront ajoutés quand leurs fiches existeront (étape 6.8 du plan).

## Modèle

```markdown
# Bilan de l'étape <numéro> : <titre>

- **Date** : AAAA-MM-JJ
- **Période** : du AAAA-MM-JJ au AAAA-MM-JJ
- **Version publiée** : vX.Y.Z (ou « aucune »)

## 1. Objectif de l'étape
Ce que l'étape devait produire, et son critère « Terminé quand » tel qu'écrit dans le plan.

## 2. Fait
- Changement 1 (fichiers, comportement visible)
- Changement 2

## 3. Vérifié
| Contrôle | Commande ou méthode | Résultat |
|---|---|---|
| Tests | | réussi / échoué |
| Lint, typage | | |
| Vérification manuelle | | |

**Non vérifié** : ce qui n'a pas pu l'être, et pourquoi.

## 4. Écarts au plan
| Prévu | Réalisé | Raison | Suite |
|---|---|---|---|
| | | | |

## 5. Décisions prises
- Décision, contexte, option retenue et alternatives écartées (à reporter dans le fichier de décisions).

## 6. Relecture
- Changements relus : oui / non ; par qui.
- Points soulevés et suite donnée.

## 7. Documentation
- Mise à jour : fichiers `.md` modifiés.
- À mettre à jour : fichiers `.md` en retard sur le code.

## 8. Questions ouvertes
1. Question, options, recommandation.

## 9. Suggestions
| Suggestion | Intérêt | Coût (faible / moyen / élevé) | Priorité |
|---|---|---|---|
| | | | |

## 10. Suite
Prochaine étape du plan, et prérequis éventuels.
```
