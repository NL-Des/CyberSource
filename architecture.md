# Architecture et conventions

## Arborescence
```
CyberSource/
├── README.md                 # vision, objectifs, navigation
├── architecture.md           # ce fichier : conventions, schéma, taxonomie
├── CLAUDE.md                 # index pour les IA
├── 00-parcours/              # roadmap d'apprentissage
├── 10-fondamentaux/          # réseau, systèmes, crypto, identité…
├── 20-gouvernance/           # ISO 27001/27005, RGPD, NIS2, DORA, EBIOS RM, PSSI
├── 30-defensif/              # SOC, journalisation, détection, réponse à incident, durcissement
├── 40-offensif-connaissance/ # MITRE ATT&CK, OWASP Top 10, mécanismes d'attaque (théorie)
├── 50-ressources/
│   ├── hygiene-perso/        # se protéger simplement (HIBP, gestionnaires de mots de passe…)
│   ├── organismes/           # ANSSI, CNIL, ENISA, CISA, NIST, Cybermalveillance.gouv
│   ├── vulnerabilites/       # CVE, NVD, CERT-FR, CISA KEV, EPSS
│   ├── outils/               # logiciels et dépôts GitHub
│   ├── statuts/              # liens vers les pages de statut des services critiques
│   └── formations/           # MOOC, labs, certifications
├── 60-veille/
│   ├── sources.md            # flux RSS/Atom suivis
│   └── digests/              # un digest par semaine : AAAA-Sxx.md
├── _templates/               # modèles Obsidian
├── _cache/                   # copies locales de PDF (ignoré par git)
└── tools/                    # code Go
```

## Nommage des fichiers
- `kebab-case`, sans accents ni espaces : `guide-hygiene-anssi.md`, `iso-27001.md`.
- Digests : `60-veille/digests/2026-S46.md` (année ISO + numéro de semaine).

## Frontmatter
Chaque entrée commence par un bloc YAML. Les modèles de [_templates/](_templates/) le pré-remplissent.

**Exception — fichiers d'index :** `00-parcours/roadmap.md` et `60-veille/sources.md` organisent ou listent des entrées. Ce ne sont pas des entrées : ils n'ont pas de frontmatter, et `cyber lint` doit les ignorer.

```yaml
---
titre: Guide d'hygiène informatique
type: guide
organisme: ANSSI
lien: https://messervices.cyber.gouv.fr/documents-guides/guide_hygiene_informatique_anssi.pdf
domaines: [gouvernance, hygiene]
niveau: debutant
langue: fr
source: officielle
confiance: haute
verifie_le: 2026-11-10
---
```

### Champs
| Champ | Obligatoire | Valeurs / format |
|---|---|---|
| `titre` | oui | texte libre |
| `type` | oui | voir *Types* |
| `lien` | oui (sauf `notion`, `digest`) | URL |
| `domaines` | oui | liste, voir *Domaines* |
| `niveau` | oui | `debutant` · `intermediaire` · `avance` |
| `langue` | oui | `fr` · `en` |
| `source` | oui | `officielle` · `communautaire` · `commerciale` |
| `confiance` | oui | `haute` · `moyenne` · `faible` |
| `verifie_le` | oui | `AAAA-MM-JJ` : date de la dernière vérification manuelle |
| `organisme` | non | organisme ou éditeur |
| `depot` | non | `proprietaire/nom` pour un dépôt GitHub (sert à `cyber refresh`) |
| `derniere_maj` | **script** | rempli par `cyber refresh`, ne pas saisir à la main |
| `version` | **script** | rempli par `cyber refresh`, ne pas saisir à la main |

### Types
`guide` · `referentiel` (norme, réglementation, cadre) · `outil` (logiciel) · `depot` (dépôt GitHub) · `formation` (MOOC, lab, certification) · `flux` (source de veille) · `statut` (page d'état d'un service) · `notion` (fiche explicative) · `digest` (synthèse de veille hebdomadaire)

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
| `cloud` | AWS, Azure, GCP, sécurité du cloud |
| `detection` | journalisation, SIEM, règles de détection |
| `reponse-incident` | gestion de crise, forensic, remédiation |
| `durcissement` | configuration sécurisée, benchmarks CIS, guides ANSSI |
| `vulnerabilites` | CVE, gestion des correctifs, scoring |
| `offensif` | techniques d'attaque (connaissance seulement) |
| `veille` | actualité, alertes |

Pour ajouter un domaine, on le déclare d'abord dans ce tableau : `cyber lint` refusera les valeurs inconnues.

## Données dynamiques
- **Statuts de services** : on stocke seulement le lien vers la page de statut officielle, jamais l'état.
- **Versions et dates de mise à jour** (outils, dépôts) : elles sont remplies par `cyber refresh` (API GitHub, pages de release).
- **PDF** : on garde le lien officiel dans `lien`, et une copie locale éventuelle va dans `_cache/`.

## Outillage Go (`tools/`)
Construit par étapes, sous un seul binaire `cyber` :

| Étape | Commande | Rôle |
|---|---|---|
| 1 | `cyber lint` | valide le frontmatter (champs obligatoires, valeurs autorisées) |
| 2 | `cyber links` | détecte les liens morts |
| 3 | `cyber veille` | lit `60-veille/sources.md` et génère le digest de la semaine |
| 4 | `cyber refresh` | met à jour `derniere_maj` et `version` |
| 5 | `cyber index` | génère `index.json` pour un usage IA (RAG, MCP) |

Bibliothèques pressenties : `gopkg.in/yaml.v3`, `github.com/mmcdole/gofeed`.

## Feuille de route
- **Phase 0 — conception** : README, conventions, arborescence, templates. ✅
- **Phase 1 — contenu amorce** : migrer les premiers exemples, roadmap GRC débutant, 10 à 15 sources de veille. ✅
- **Phase 2** : `cyber lint` et `cyber veille`, premier digest.
- **Phase 3** : branche défensive dans la roadmap, `cyber refresh` et `cyber index`.
- **Plus tard** : choisir l'usage IA (serveur MCP en Go ou RAG).
