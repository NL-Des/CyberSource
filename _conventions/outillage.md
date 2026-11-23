# Outillage Go (`tools/`)

À lire pour lancer ou modifier les commandes `cyber` (lint, index, conversion des RFC, serveur MCP).

```mermaid
flowchart LR
    ENT[entrées .md<br/>dossiers numérotés] --> L[cyber lint]
    ENT --> I[cyber index]
    I --> CAT[catalogue.md<br/>lecture humaine]
    ENT --> M[cyber mcp]
    SRC[rfcN.txt<br/>+ rfc-index.txt] --> R[cyber rfc]
    ENT --> R
    R --> TX
    TX[_textes/] --> M
    M --> IA[IA : rechercher, lire_entree,<br/>lire_texte]
```

## Commandes
Un seul binaire `cyber` :

| Commande | Rôle |
|---|---|
| `cyber lint` | valide le frontmatter (champs obligatoires, valeurs autorisées, dossier cohérent avec le type) et celui des textes de `_textes/` |
| `cyber index` | génère `catalogue.md` (versionné, lecture humaine) ; une IA passe par le serveur MCP |
| `cyber rfc` | convertit les RFC (`rfcN.txt`) des entrées `10-referentiels/rfc-N.md` (organisme IETF) en textes `_textes/rfc-N.md`, avec l'annexe d'exigences BCP 14 ; règles : [textes-integraux.md](textes-integraux.md#rfc) |
| `cyber mcp` | serveur MCP en lecture seule (outils `rechercher`, `lire_entree`, `lire_texte`), déclaré dans `.mcp.json` |

Dépendances externes : `gopkg.in/yaml.v3`, `github.com/modelcontextprotocol/go-sdk`.

Aucune commande ne vérifie les liens des entrées : `verifie_le` reste une vérification manuelle.

## Utilisation
Toutes les commandes se lancent depuis `tools/`. La racine du dépôt est trouvée automatiquement (premier dossier parent qui contient `architecture.md`) ; `--root <chemin>` permet d'en viser une autre.

```bash
cd tools
go run ./cmd/cyber lint                       # valide toutes les entrées ; code de sortie 1 en cas d'erreur
go run ./cmd/cyber index                      # écrit catalogue.md
go run ./cmd/cyber rfc --source <dossier>     # convertit les entrées RFC sans texte (--force, --sortie, numéros)
go run ./cmd/cyber mcp                        # serveur MCP sur stdin/stdout (lancé par le client IA)
go vet ./... && go test ./...                 # vérifications et tests (sans réseau)
```

- `cyber rfc --source <dossier> [--force] [--sortie <dossier>] [N…]` lit `<dossier>/rfcN.txt`. Sans numéro, il traite toutes les entrées RFC qui n'ont pas encore de texte ; avec des numéros, seulement celles-ci. Si `<dossier>/rfc-index.txt` existe, il refuse une RFC « Obsoleted by » ou Historic et en tire la catégorie et la date de `version_document`. `--force` reconvertit les textes existants et lève ce refus. `--sortie` écrit dans un autre dossier pour un aperçu (numéros obligatoires, entrée non exigée). Le code est dans `tools/internal/rfc`, testé sur des extraits de `testdata/`.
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
- **Phase 8** : corpus de 231 RFC en vigueur (une entrée et un texte par RFC) ; commande `cyber rfc`, champ `texte_source` des textes, annexe « Exigences BCP 14 » ; serveur MCP 0.4.0. ✅
- **Phase 9** : vérification du serveur MCP ; réponses classées (BM25) et paginées, sommaires condensés, normalisation de « œ » et « æ » et des identifiants collés, recherche d'expressions exactes entre guillemets (pluriel en « s » toléré), annotations d'outils complètes ; suppression d'`index.json` ; serveur MCP 0.5.0. ✅
