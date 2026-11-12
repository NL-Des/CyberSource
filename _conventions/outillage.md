# Outillage Go (`tools/`)

À lire pour lancer ou modifier les commandes `cyber` (lint, veille, index, serveur MCP).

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

## Commandes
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

## Utilisation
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
- Les valeurs autorisées sont codées dans `tools/internal/schema`. Un test échoue si elles divergent des tableaux *Types*, *Domaines* et *Champs* de [frontmatter.md](frontmatter.md) : après un ajout là-bas, il faut mettre à jour le code.

## Feuille de route
- **Phase 0 — conception** : README, conventions, arborescence, templates. ✅
- **Phase 1 — contenu amorce** : premières entrées (gouvernance, hygiène, vulnérabilités) et 15 sources de veille. ✅
- **Phase 2** : `cyber lint` et `cyber veille`, premier digest. ✅
- **Phase 3** : `cyber index`, source NVD, serveur MCP `cyber mcp` ; premières entrées défensives (`detection`, `reponse-incident`, `durcissement`), pages de statut. ✅
- **Phase 4** : suppression de `cyber links` et `cyber refresh` (plus aucun appel à l'API GitHub), textes intégraux des PDF dans `_textes/` lus par le MCP (outillage ✅, conversion des PDF en cours).
- **Phase 5** : abandon d'Obsidian au profit du Markdown standard ; `catalogue.md` généré par `cyber index` ; diagrammes Mermaid. ✅
- **Phase 6** : conventions découpées par tâche dans `_conventions/`, `architecture.md` réduit à un index. ✅
