# Rangement et nommage

À lire pour savoir où ranger une entrée, comment nommer un fichier ou comment la base se consulte.

## Arborescence
```
CyberSource/
├── README.md                     # objectifs, périmètre, navigation
├── catalogue.md                  # catalogue généré par cyber index (par type et par domaine)
├── architecture.md               # index des conventions (et repère de la racine pour cyber)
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
├── _conventions/                 # conventions détaillées, un fichier par tâche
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
- **Lecture humaine** : [catalogue.md](../catalogue.md), généré par `cyber index`, liste les entrées par type (tableaux) puis par domaine, et pointe vers le dernier digest. Il est versionné et ne se modifie pas à la main.
- **Lecture par une IA** : serveur MCP `cybersource` (ou `index.json`).
- Les diagrammes sont en Mermaid, dans les documents de structure (README, `_conventions/`) seulement, pas dans les entrées.
- `cyber lint` ne lit que les dossiers numérotés : les fichiers de la racine et des dossiers `_…` ne sont pas des entrées et n'ont pas de frontmatter (sauf `_textes/`, voir [textes-integraux.md](textes-integraux.md)).

## Nommage des fichiers
- `kebab-case`, sans accents ni espaces : `guide-hygiene-anssi.md`, `iso-27001.md`.
- Digests : `60-veille/digests/2026-S46.md` (année ISO + numéro de semaine).
