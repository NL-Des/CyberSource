# Architecture et conventions

## Arborescence
```
CyberSource/
├── README.md                     # objectifs, périmètre, navigation
├── catalogue.md                  # catalogue généré par cyber index (par type et par domaine)
├── architecture.md               # ce fichier : conventions, schéma, taxonomie
├── CLAUDE.md                     # index pour les IA
├── .mcp.json                     # déclaration du serveur MCP cyber mcp
├── 10-referentiels/              # type referentiel : normes, réglementations, méthodes, bases (ISO 27001, RGPD, NIS2, EBIOS RM, CVE…)
├── 20-guides/                    # type guide : guides et recommandations (ANSSI, CNIL, NIST…)
├── 30-outils/                    # type outil : services utilisables directement en ligne
├── 40-depots/                    # type depot : dépôts GitHub et sites de téléchargement de logiciels
├── 50-statuts/                   # type statut : liens vers les pages d'état des services critiques
├── 60-veille/
│   ├── sources.md                # flux RSS/Atom/JSON suivis
│   └── digests/                  # type digest : un digest par semaine, AAAA-Sxx.md
├── _templates/                   # modèles pour créer une entrée
├── _cache/                       # PDF téléchargés, nommés comme leur entrée (ignoré par git)
├── _textes/                      # textes intégraux des PDF convertis en Markdown (lus par le MCP)
└── tools/                        # code Go
```

## Rangement
- **Le dossier correspond au type** : une entrée de `type: guide` va dans `20-guides/`, etc. `cyber lint` vérifie cette correspondance.
- **La thématique est portée uniquement par les tags `domaines`** : on filtre par domaine (`catalogue.md`, MCP, recherche, scripts), jamais par dossier.
- Le champ `organisme` indique l'éditeur de la page pointée par `lien` : pour un texte européen présenté par l'ANSSI ou la CNIL, c'est l'ANSSI ou la CNIL (ex. NIS 2, RGPD) ; pour un lien vers EUR-Lex, c'est l'Union européenne (ex. DORA).
- **Outil ou dépôt** : un `outil` est un site web qu'on utilise directement dans le navigateur (Have I Been Pwned, CertRadar). Un `depot` est un dépôt GitHub ou un site d'où l'on télécharge un logiciel à installer (Kali Linux, OpenVAS, dirsearch), y compris les collections de connaissances hébergées sur GitHub (Sigma, PayloadsAllTheThings). Si un logiciel a aussi une instance publique utilisable en ligne, c'est un `outil` : `lien` pointe vers l'instance et le champ `depot` indique le dépôt source (ex. Web-Check).

```mermaid
flowchart LR
    T[_templates/] -->|modèle| E{type}
    E -->|referentiel| R[10-referentiels/]
    E -->|guide| G[20-guides/]
    E -->|outil| O[30-outils/]
    E -->|depot| D[40-depots/]
    E -->|statut| S[50-statuts/]
    X[_textes/] -.->|texte intégral, même nom| R
    X -.-> G
    DOM([domaines : tags transverses]) -.-> E
```

## Consultation
- Tout est en **Markdown standard**, sans syntaxe propre à un éditeur (`[[...]]`, requêtes, vues) : les liens sont des liens Markdown relatifs. Lecture dans VS Code (prévisualisation), sur GitHub ou dans tout lecteur Markdown.
- **Lecture humaine** : [catalogue.md](catalogue.md), généré par `cyber index`, liste les entrées par type (tableaux) puis par domaine, et pointe vers le dernier digest. Il est versionné et ne se modifie pas à la main.
- **Lecture par une IA** : serveur MCP `cybersource` (ou `index.json`).
- Les diagrammes sont en Mermaid, dans les documents de structure (README, ce fichier) seulement, pas dans les entrées.
- `cyber lint` ne lit que les dossiers numérotés : les fichiers de la racine ne sont pas des entrées et n'ont pas de frontmatter.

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
| `depot` | non | `proprietaire/nom` du dépôt GitHub (information statique) |
| `periode` | **script** | digest uniquement, rempli par script (`cyber veille`) : `AAAA-MM-JJ → AAAA-MM-JJ` |

### Types
`guide` · `referentiel` (norme, réglementation, cadre, méthode) · `outil` (service utilisable en ligne) · `depot` (dépôt GitHub ou site de téléchargement) · `statut` (page d'état d'un service) · `digest` (synthèse de veille hebdomadaire)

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
- **Versions et dates de mise à jour** (outils, dépôts) : elles ne sont pas stockées, car elles deviendraient vite fausses. On les consulte sur le `lien`.
- **PDF** : on garde le lien officiel dans `lien`, et une copie locale éventuelle va dans `_cache/`. Voir *Textes intégraux*.

## Textes intégraux (`_textes/`)
Les PDF officiels sont convertis en Markdown pour que le serveur MCP puisse les consulter section par section. Les PDF ne sont jamais versionnés, alors que les textes convertis le sont.

- **PDF téléchargé** : `_cache/<nom-de-l-entree>.pdf` (ex. `_cache/recommandations-tls-anssi.pdf`). Un PDF qui n'a pas encore d'entrée prend un nom en kebab-case, et son entrée est créée au moment de la conversion.
- **Texte converti** : `_textes/<nom-de-l-entree>.md`, avec le même nom de fichier que l'entrée. C'est ce nom qui fait le lien : le MCP ajoute `texte_integral` aux entrées qui ont un texte.
- **Frontmatter** (vérifié par `cyber lint`) :

  ```yaml
  ---
  entree: 20-guides/recommandations-tls-anssi.md   # obligatoire : chemin de l'entrée
  pdf: https://messervices.cyber.gouv.fr/documents-guides/….pdf   # obligatoire : URL officielle du PDF
  version_document: v1.2                           # facultatif : version indiquée dans le PDF
  converti_le: 2026-11-12                          # obligatoire : date de conversion
  ---
  ```

- **Corps** : il suit la structure du document. Les chapitres deviennent des titres `##`, les sous-parties `###`. Les recommandations sont reprises mot pour mot, avec leur numéro (R1, R2…), et les tableaux sont convertis en Markdown. On retire la page de garde, le sommaire, les en-têtes, les pieds de page et les numéros de page. Le texte avant le premier titre devient la section « Préambule ». Si le document a déjà son propre préambule ou sa propre introduction, on n'écrit rien avant le premier titre, pour ne pas avoir deux préambules.
- **Règles de mise en forme** (exemple de référence : [_textes/politique-filtrage-pare-feu-anssi.md](_textes/politique-filtrage-pare-feu-anssi.md)) :
  - **Titres** : ils gardent leur numéro (`## 3. Titre`, `### 3.1 Titre`, `#### 3.3.1 Titre`). On descend jusqu'à `######` si besoin.
  - **Recommandations** : chacune a son propre titre, un niveau sous la section qui la contient : `R12`, ou `R12 — Titre` si le PDF lui donne un titre. La ligne suivante donne le texte, en commençant par `R12 : `. Les variantes gardent leur suffixe (`R12-`, `R12+`). Le MCP peut ainsi renvoyer une recommandation seule.
  - **Mot pour mot** : le texte est repris tel quel, fautes du document original comprises. On recolle seulement les mots coupés en fin de ligne, on développe les ligatures (ﬁ, ﬂ) et on reforme les paragraphes sur une seule ligne.
  - **Apostrophes** : `’` et `ʼ` sont remplacées par `'`, pour que la recherche fonctionne.
  - **Notes de bas de page** : notes Markdown `[^n]`, avec la définition à la fin de la section qui les appelle.
  - **Listes** : les puces deviennent des listes `-`, et les énumérations numérotées des listes `1.`.
  - **Figures** : à la place de la figure, une ligne `*Figure N – légende*`, avec le texte utile qu'elle contient. Une information seulement graphique, comme une couleur, est remplacée par une indication entre parenthèses.
  - **Annexes** : on retire la liste récapitulative des recommandations (doublon) et la bibliographie. On garde les acronymes, le glossaire et les autres annexes de contenu.
  - **Langue** : les documents en anglais (NIST…) restent en anglais. Leurs identifiants (GV.OC-01…) sont conservés tels quels.
  - **`version_document`** : version et date indiquées dans le PDF, avec la référence officielle si elle existe (ex. `"1.0 (30 mars 2013), DAT-NT-006/ANSSI/SDE/NP"`).
  - **`pdf`** : URL directe du PDF, trouvée sur la page indiquée par le `lien` de l'entrée. À défaut, on reprend le `lien`.
- **Contrôle après conversion** : `cyber lint` doit passer sans erreur, et le nombre de recommandations doit être le même dans le PDF et dans le Markdown. `lire_texte` doit renvoyer un sommaire conforme à la table des matières du PDF.
- **Conversion** : `pdftotext -layout _cache/x.pdf -` fournit le texte brut, que l'IA restructure en Markdown. Aucune commande Go n'est prévue pour cette étape.
- **Lecture par le MCP** : `lire_texte` sans `section` renvoie le sommaire (numéro, niveau, titre, taille). Avec `section` (numéro ou titre), il renvoie cette section et ses sous-sections. `rechercher` avec `dans_textes: true` renvoie, pour chaque texte, jusqu'à 5 sections qui contiennent tous les mots, avec un extrait. La recherche ignore la casse et les accents.

## Outillage Go (`tools/`)
```mermaid
flowchart LR
    SRC[60-veille/sources.md<br/>flux RSS/Atom, CISA KEV, NVD] --> V[cyber veille]
    V --> DG[60-veille/digests/]
    ENT[entrées .md<br/>dossiers numérotés] --> L[cyber lint]
    DG --> L
    ENT --> I[cyber index]
    DG --> I
    I --> CAT[catalogue.md<br/>lecture humaine]
    I --> J[index.json]
    ENT --> M[cyber mcp]
    TX[_textes/] --> M
    M --> IA[IA : rechercher, lire_entree,<br/>lire_texte, dernier_digest]
```

Un seul binaire `cyber` :

| Commande | Rôle |
|---|---|
| `cyber lint` | valide le frontmatter (champs obligatoires, valeurs autorisées, dossier cohérent avec le type) et celui des textes de `_textes/` |
| `cyber veille` | lit `60-veille/sources.md` (flux RSS/Atom, catalogue CISA KEV, API NVD) et génère le digest de la semaine |
| `cyber index` | génère `index.json` à la racine (ignoré par git, pour une IA ou un script) et `catalogue.md` (versionné, lecture humaine) |
| `cyber mcp` | serveur MCP en lecture seule (outils `rechercher`, `lire_entree`, `lire_texte`, `dernier_digest`), déclaré dans `.mcp.json` |

Dépendances externes : `gopkg.in/yaml.v3`, `github.com/mmcdole/gofeed`, `github.com/modelcontextprotocol/go-sdk`.

Variable d'environnement facultative : `NVD_API_KEY` pour la source NVD de `cyber veille`.

Aucune commande ne vérifie les liens des entrées : `verifie_le` reste une vérification manuelle.

## Utilisation des outils
Toutes les commandes se lancent depuis `tools/`. La racine du dépôt est trouvée automatiquement (premier dossier parent qui contient `architecture.md`) ; `--root <chemin>` permet d'en viser une autre.

```bash
cd tools
go run ./cmd/cyber lint                       # valide toutes les entrées ; code de sortie 1 en cas d'erreur
go run ./cmd/cyber veille                     # digest de la dernière semaine ISO complète
go run ./cmd/cyber veille --semaine 2026-S45  # digest d'une semaine précise
go run ./cmd/cyber veille --dry-run           # affiche le digest sans écrire de fichier
go run ./cmd/cyber veille --force             # écrase un digest existant (attention aux annotations manuelles)
go run ./cmd/cyber index                      # écrit index.json et catalogue.md (--avec-digests, --stdout)
go run ./cmd/cyber mcp                        # serveur MCP sur stdin/stdout (lancé par le client IA)
go vet ./... && go test ./...                 # vérifications et tests (sans réseau)
```

- `cyber lint` écrit une ligne par problème (`chemin: erreur: …` ou `chemin: avertissement: …`), puis le résumé `N entrées, E erreurs, A avertissements`. Un champ inconnu n'est qu'un avertissement.
- `cyber veille` classe chaque source dans la première section correspondant à ses domaines (Alertes et vulnérabilités, Réglementation et gouvernance, Défensif, Actualités). Une source injoignable n'empêche pas la génération du digest : elle apparaît dans « Sources en échec ». Dans la section Actualités, chaque source est plafonnée aux 10 articles les plus récents (suivis de « … et N autres articles ») ; les autres sections restent exhaustives. Certains flux ne gardent que quelques jours d'historique : mieux vaut lancer la commande en début de semaine.
- La source `nvd` de `sources.md` porte ses filtres dans l'URL (ex. `cvssV3Severity=CRITICAL`) ; `cyber veille` y ajoute les dates de la semaine et suit la pagination.
- Les valeurs autorisées sont codées dans `tools/internal/schema`. Un test échoue si elles divergent des tableaux *Types*, *Domaines* et *Champs* ci-dessus : après un ajout ici, il faut mettre à jour le code.

## Feuille de route
- **Phase 0 — conception** : README, conventions, arborescence, templates. ✅
- **Phase 1 — contenu amorce** : premières entrées (gouvernance, hygiène, vulnérabilités) et 15 sources de veille. ✅
- **Phase 2** : `cyber lint` et `cyber veille`, premier digest. ✅
- **Phase 3** : `cyber index`, source NVD, serveur MCP `cyber mcp` ; premières entrées défensives (`detection`, `reponse-incident`, `durcissement`), pages de statut. ✅
- **Phase 4** : suppression de `cyber links` et `cyber refresh` (plus aucun appel à l'API GitHub), textes intégraux des PDF dans `_textes/` lus par le MCP (outillage ✅, conversion des PDF en cours).
- **Phase 5** : abandon d'Obsidian au profit du Markdown standard ; `catalogue.md` généré par `cyber index` ; diagrammes Mermaid. ✅
