# Architecture et conventions

## Arborescence
```
CyberSource/
├── README.md                     # objectifs, périmètre, navigation
├── Accueil.md                    # page d'accueil Obsidian (veille, catalogue)
├── architecture.md               # ce fichier : conventions, schéma, taxonomie
├── CLAUDE.md                     # index pour les IA
├── how_to_install_and_launch.md  # installation d'Obsidian
├── 10-referentiels/              # type referentiel : normes, réglementations, méthodes, bases (ISO 27001, RGPD, NIS2, EBIOS RM, CVE…)
├── 20-guides/                    # type guide : guides et recommandations (ANSSI, CNIL, NIST…)
├── 30-outils/                    # type outil : logiciels et services en ligne
├── 40-depots/                    # type depot : dépôts GitHub
├── 50-statuts/                   # type statut : liens vers les pages d'état des services critiques
├── 60-veille/
│   ├── sources.md                # flux RSS/Atom/JSON suivis
│   └── digests/                  # type digest : un digest par semaine, AAAA-Sxx.md
├── _templates/                   # modèles Obsidian
├── _vues/                        # vues Obsidian Bases (.base) : catalogue, veille
├── _cache/                       # copies locales de PDF (ignoré par git)
└── tools/                        # code Go
```

## Rangement
- **Le dossier correspond au type** : une entrée de `type: guide` va dans `20-guides/`, etc. `cyber lint` vérifie cette correspondance.
- **La thématique est portée uniquement par les tags `domaines`** : on filtre par domaine (Dataview, recherche, scripts), jamais par dossier.
- Le nom de l'organisme ou de l'éditeur va dans le champ `organisme`.

## Interface Obsidian
- `Accueil.md` est la page d'entrée. Elle contient le dernier digest (Dataview) et le catalogue.
- `_vues/catalogue.base` propose une vue par type et une vue « Sources officielles ». On filtre par domaine avec le filtre de Bases sur `domaines`.
- La mise en forme vient du thème Minimal et du snippet `.obsidian/snippets/cybersource.css`. `tools/` et `_cache/` sont exclus de la recherche.
- `cyber lint` ne lit que les dossiers numérotés : l'interface n'est pas une entrée et n'a pas de frontmatter.

## Nommage des fichiers
- `kebab-case`, sans accents ni espaces : `guide-hygiene-anssi.md`, `iso-27001.md`.
- Digests : `60-veille/digests/2026-S46.md` (année ISO + numéro de semaine).

## Frontmatter
Chaque entrée des dossiers numérotés commence par un bloc YAML. Les modèles de [_templates/](_templates/) le pré-remplissent.

**Exception :** `60-veille/sources.md` est une liste de flux, pas une entrée. Il n'a pas de frontmatter, et `cyber lint` l'ignore, de même que les fichiers à la racine.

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
| `lien` | oui (sauf `digest`) | URL |
| `domaines` | oui | liste, voir *Domaines* |
| `langue` | oui | `fr` · `en` |
| `source` | oui | `officielle` · `communautaire` · `commerciale` |
| `verifie_le` | oui | `AAAA-MM-JJ` : date de la dernière vérification manuelle |
| `organisme` | non | organisme ou éditeur |
| `depot` | non | `proprietaire/nom` pour un dépôt GitHub (sert à `cyber refresh`) |
| `derniere_maj` | **script** | rempli par `cyber refresh`, ne pas saisir à la main |
| `version` | **script** | rempli par `cyber refresh`, ne pas saisir à la main |
| `periode` | **script** | digest uniquement, rempli par script (`cyber veille`) : `AAAA-MM-JJ → AAAA-MM-JJ` |

### Types
`guide` · `referentiel` (norme, réglementation, cadre, méthode) · `outil` (logiciel) · `depot` (dépôt GitHub) · `statut` (page d'état d'un service) · `digest` (synthèse de veille hebdomadaire)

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
| `offensif` | techniques d'attaque (documentation uniquement) |
| `osint` | renseignement en sources ouvertes : personnes, sites, infrastructures, certificats |
| `reverse` | rétro-ingénierie, analyse de binaires et de logiciels malveillants |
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
| 1 | `cyber lint` | valide le frontmatter (champs obligatoires, valeurs autorisées, dossier cohérent avec le type) |
| 2 | `cyber links` | détecte les liens morts |
| 3 | `cyber veille` | lit `60-veille/sources.md` et génère le digest de la semaine |
| 4 | `cyber refresh` | met à jour `derniere_maj` et `version` |
| 5 | `cyber index` | génère `index.json` pour un usage IA (RAG, MCP) |

Dépendances externes : `gopkg.in/yaml.v3`, `github.com/mmcdole/gofeed`.

## Utilisation des outils
Toutes les commandes se lancent depuis `tools/`. La racine du dépôt est trouvée automatiquement (premier dossier parent qui contient `architecture.md`) ; `--root <chemin>` permet d'en viser une autre.

```bash
cd tools
go run ./cmd/cyber lint                       # valide toutes les entrées ; code de sortie 1 en cas d'erreur
go run ./cmd/cyber veille                     # digest de la dernière semaine ISO complète
go run ./cmd/cyber veille --semaine 2026-S45  # digest d'une semaine précise
go run ./cmd/cyber veille --dry-run           # affiche le digest sans écrire de fichier
go run ./cmd/cyber veille --force             # écrase un digest existant (attention aux annotations manuelles)
go vet ./... && go test ./...                 # vérifications et tests (sans réseau)
```

- `cyber lint` écrit une ligne par problème (`chemin: erreur: …` ou `chemin: avertissement: …`), puis le résumé `N entrées, E erreurs, A avertissements`. Un champ inconnu n'est qu'un avertissement.
- `cyber veille` classe chaque source dans la première section correspondant à ses domaines (Alertes et vulnérabilités, Réglementation et gouvernance, Défensif, Actualités). Une source injoignable n'empêche pas la génération du digest : elle apparaît dans « Sources en échec ». Certains flux ne gardent que quelques jours d'historique : mieux vaut lancer la commande en début de semaine.
- Les valeurs autorisées sont codées dans `tools/internal/schema`. Un test échoue si elles divergent des tableaux *Types*, *Domaines* et *Champs* ci-dessus : après un ajout ici, il faut mettre à jour le code.

## Feuille de route
- **Phase 0 — conception** : README, conventions, arborescence, templates. ✅
- **Phase 1 — contenu amorce** : premières entrées (gouvernance, hygiène, vulnérabilités) et 15 sources de veille. ✅
- **Phase 2** : `cyber lint` et `cyber veille`, premier digest. ✅
- **Phase 3** : `cyber refresh` et `cyber index`, premières entrées défensives (`detection`, `reponse-incident`, `durcissement`) et offensives (`offensif`).
- **Plus tard** : choisir l'usage IA (serveur MCP en Go ou RAG).
