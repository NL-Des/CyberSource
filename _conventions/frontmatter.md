# Frontmatter des entrées

À lire pour créer ou modifier une entrée : champs, types et domaines autorisés. Le code Go vérifie que les tableaux *Types*, *Domaines* et *Champs* ci-dessous restent identiques à `tools/internal/schema`.

## Bloc YAML
Chaque entrée des dossiers numérotés commence par un bloc YAML. Les modèles de [_templates/](../_templates/) le pré-remplissent.

**Exception :** `60-veille/sources.md` est une liste de flux à consulter, pas une entrée. Il n'a pas de frontmatter, et `cyber lint` l'ignore, de même que les fichiers à la racine.

```yaml
---
titre: Guide d'hygiène informatique
type: guide
organisme: ANSSI
lien: https://messervices.cyber.gouv.fr/documents-guides/guide_hygiene_informatique_anssi.pdf
domaines: [gouvernance, hygiene]
langue: fr
source: officielle
verifie_le: 2026-11-10
---
```

### Champs
| Champ | Obligatoire | Valeurs / format |
|---|---|---|
| `titre` | oui | texte libre |
| `type` | oui | voir *Types* |
| `lien` | oui | URL |
| `domaines` | oui | liste, voir *Domaines* |
| `langue` | oui | `fr` · `en` |
| `source` | oui | `officielle` · `communautaire` · `commerciale` |
| `verifie_le` | oui | `AAAA-MM-JJ` : date de la dernière vérification manuelle |
| `organisme` | non | organisme ou éditeur |
| `depot` | non | `proprietaire/nom` du dépôt GitHub (information statique) |

### Types
`guide` · `referentiel` (norme, réglementation, cadre, méthode) · `outil` (service utilisable en ligne) · `depot` (dépôt GitHub ou site de téléchargement) · `statut` (page d'état d'un service)

### Domaines
| Tag | Périmètre |
|---|---|
| `gouvernance` | politique de sécurité, organisation, gestion des risques |
| `conformite` | normes et réglementations (ISO, RGPD, NIS2, DORA) |
| `hygiene` | bonnes pratiques de base, utilisateurs et organisations |
| `reseau` | protocoles, segmentation, pare-feu |
| `systeme` | Windows, Linux, Active Directory |
| `crypto` | chiffrement, PKI, signatures |
| `identite` | authentification, IAM, MFA |
| `web` | applications web, API |
| `dev-securise` | cycle de développement sécurisé, exigences de sécurité applicative, revue de code |
| `cloud` | AWS, Azure, GCP, sécurité du cloud |
| `detection` | journalisation, SIEM, règles de détection |
| `reponse-incident` | gestion de crise, forensic, remédiation |
| `durcissement` | configuration sécurisée, benchmarks CIS, guides ANSSI |
| `vulnerabilites` | CVE, gestion des correctifs, scoring |
| `offensif` | techniques d'attaque (documentation uniquement) |
| `osint` | renseignement en sources ouvertes : personnes, sites, infrastructures, certificats |
| `reverse` | rétro-ingénierie, analyse de binaires et de logiciels malveillants |
| `veille` | actualité, alertes |

**Ordre** : le premier domaine de la liste est le domaine principal de l'entrée, celui de son objet. Les suivants sont des domaines secondaires, par ordre d'importance (ex. RFC 9325, recommandations TLS : `[crypto, reseau, durcissement]` ; RFC 4251, architecture SSH : `[reseau, systeme]`). Un document qui porte sur le choix ou l'abandon d'algorithmes commence par `crypto`, quel que soit le protocole (RFC 8709, Ed25519 dans SSH : `[crypto, reseau, systeme]`). Le filtrage sur `domaines` ne dépend pas de l'ordre.

Pour ajouter un domaine, on le déclare d'abord dans ce tableau : `cyber lint` refusera les valeurs inconnues. Il faut ensuite l'ajouter dans `tools/internal/schema`, sinon `go test` échoue.

## Données dynamiques
- **Statuts de services** : on stocke seulement le lien vers la page de statut officielle, jamais l'état.
- **Versions et dates de mise à jour** (outils, dépôts) : elles ne sont pas stockées, car elles deviendraient vite fausses. On les consulte sur le `lien`.
- **PDF** : on garde le lien officiel dans `lien`, et une copie locale éventuelle va dans `_cache/`. Voir [textes-integraux.md](textes-integraux.md).
