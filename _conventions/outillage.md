# Outillage Go (`tools/`)

À lire pour lancer ou modifier les commandes `cyber` (lint, index, serveur MCP).

```mermaid
flowchart LR
    ENT[entrées .md<br/>dossiers numérotés] --> L[cyber lint]
    ENT --> I[cyber index]
    I --> CAT[catalogue.md<br/>lecture humaine]
    I --> J[index.json]
    ENT --> M[cyber mcp]
    TX[_textes/] --> M
    M --> IA[IA : rechercher, lire_entree,<br/>lire_texte]
```

## Commandes
Un seul binaire `cyber` :

| Commande | Rôle |
|---|---|
| `cyber lint` | valide le frontmatter (champs obligatoires, valeurs autorisées, dossier cohérent avec le type) et celui des textes de `_textes/` |
| `cyber index` | génère `index.json` à la racine (ignoré par git, pour une IA ou un script) et `catalogue.md` (versionné, lecture humaine) |
| `cyber mcp` | serveur MCP en lecture seule (outils `rechercher`, `lire_entree`, `lire_texte`), déclaré dans `.mcp.json` |

Dépendances externes : `gopkg.in/yaml.v3`, `github.com/modelcontextprotocol/go-sdk`.

Aucune commande ne vérifie les liens des entrées : `verifie_le` reste une vérification manuelle.

## Utilisation
Toutes les commandes se lancent depuis `tools/`. La racine du dépôt est trouvée automatiquement (premier dossier parent qui contient `architecture.md`) ; `--root <chemin>` permet d'en viser une autre.

```bash
cd tools
go run ./cmd/cyber lint                       # valide toutes les entrées ; code de sortie 1 en cas d'erreur
go run ./cmd/cyber index                      # écrit index.json et catalogue.md (--stdout)
go run ./cmd/cyber mcp                        # serveur MCP sur stdin/stdout (lancé par le client IA)
go vet ./... && go test ./...                 # vérifications et tests (sans réseau)
```

- `cyber lint` écrit une ligne par problème (`chemin: erreur: …` ou `chemin: avertissement: …`), puis le résumé `N entrées, E erreurs, A avertissements`. Un champ inconnu n'est qu'un avertissement.
- Les valeurs autorisées sont codées dans `tools/internal/schema`. Un test échoue si elles divergent des tableaux *Types*, *Domaines* et *Champs* de [frontmatter.md](frontmatter.md) : après un ajout là-bas, il faut mettre à jour le code.

## Feuille de route
- **Phase 0 — conception** : README, conventions, arborescence, templates. ✅
- **Phase 1 — contenu amorce** : premières entrées (gouvernance, hygiène, vulnérabilités) et 15 sources de veille. ✅
- **Phase 2** : `cyber lint` et `cyber veille`, premier digest. ✅
- **Phase 3** : `cyber index`, source NVD, serveur MCP `cyber mcp` ; premières entrées défensives (`detection`, `reponse-incident`, `durcissement`), pages de statut. ✅
- **Phase 4** : suppression de `cyber links` et `cyber refresh` (plus aucun appel à l'API GitHub), textes intégraux des PDF dans `_textes/` lus par le MCP (outillage ✅, conversion des PDF en cours).
- **Phase 5** : abandon d'Obsidian au profit du Markdown standard ; `catalogue.md` généré par `cyber index` ; diagrammes Mermaid. ✅
- **Phase 6** : conventions découpées par tâche dans `_conventions/`, `architecture.md` réduit à un index. ✅
- **Phase 7** : retrait de la veille automatique (`cyber veille`, digests, outil MCP `dernier_digest`) ; `60-veille/sources.md` reste une liste de flux à consulter soi-même. ✅
