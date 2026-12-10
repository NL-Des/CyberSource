# Outillage Go (`tools/`)

À lire pour lancer ou modifier les commandes `cyber` (lint, index, conversion des RFC, détection des mises à jour, serveur MCP).

```mermaid
flowchart LR
    ENT[entrées .md<br/>dossiers numérotés] --> L[cyber lint]
    ENT --> I[cyber index]
    I --> CAT[catalogue.md<br/>lecture humaine]
    ENT --> M[cyber mcp]
    SRC[rfcN.txt<br/>+ rfc-index.txt] --> R[cyber rfc]
    ENT --> R
    R --> TX
    WEB[sites officiels] --> MJ[cyber maj]
    TX --> MJ
    MJ --> CACHE[_cache/<br/>sur accord]
    TX[_textes/] --> M
    M --> IA[IA : rechercher, lire_entree,<br/>lire_texte, exigences]
```

## Commandes
Un seul binaire `cyber` :

| Commande | Rôle |
|---|---|
| `cyber lint` | valide le frontmatter (champs obligatoires, valeurs autorisées, dossier cohérent avec le type) et celui des textes de `_textes/` ; avertit d'une vérification de plus de 12 mois et d'une section géante (titres avalés) |
| `cyber index` | génère `catalogue.md` (versionné, lecture humaine) ; une IA passe par le serveur MCP |
| `cyber rfc` | convertit les RFC (`rfcN.txt`) des entrées `10-referentiels/rfc-N.md` (organisme IETF) en textes `_textes/rfc-N.md`, avec l'annexe d'exigences BCP 14 et les relations figées (`met_a_jour`, `remplace`) ; `--statut` vérifie le corpus d'après un `rfc-index.txt` récent ; règles : [textes-integraux.md](textes-integraux.md#rfc) |
| `cyber maj` | signale les documents officiels modifiés depuis leur conversion : PDF dont l'empreinte `empreinte_pdf` a changé en ligne, RFC de la base qui ne sont plus en vigueur (`rfc-index.txt` téléchargé, puis `rfc --statut`), nouveau tag d'un dépôt GitHub de `texte_source` ; télécharge sur demande ; ne modifie aucun texte |
| `cyber mcp` | serveur MCP en lecture seule (outils `rechercher`, `lire_entree`, `lire_texte`, `exigences`), déclaré dans `.mcp.json` |

Dépendances externes : `gopkg.in/yaml.v3`, `github.com/modelcontextprotocol/go-sdk`.

Aucune commande ne vérifie les liens des entrées : `verifie_le` reste une vérification manuelle. `cyber maj` ne regarde que les sources des textes intégraux (`pdf`, `texte_source`), et seulement quand on le lance : c'est la seule commande qui accède au réseau, elle n'est ni lancée par la CI ni par les tests, et n'utilise pas l'API GitHub.

## Utilisation
Toutes les commandes se lancent depuis `tools/`. La racine du dépôt est trouvée automatiquement (premier dossier parent qui contient `architecture.md`) ; `--root <chemin>` permet d'en viser une autre.

```bash
cd tools
go run ./cmd/cyber lint                       # valide toutes les entrées ; code de sortie 1 en cas d'erreur
go run ./cmd/cyber index                      # écrit catalogue.md
go run ./cmd/cyber rfc --source <dossier>     # convertit les entrées RFC sans texte (--force, --sortie, numéros)
go run ./cmd/cyber rfc --statut --source <dossier>  # RFC de la base plus en vigueur, ou mises à jour hors de la base
go run ./cmd/cyber maj [-v] [--seulement pdf|rfc|github]  # documents modifiés depuis leur conversion (réseau) ; code 1 s'il y en a
go run ./cmd/cyber maj --initialiser [nom…]  # écrit empreinte_pdf d'après _cache/<nom>.pdf
go run ./cmd/cyber maj --telecharger nom|rfc-N…  # _cache/<nom>.pdf (ancien en .ancien.pdf) ou _cache/rfc/rfcN.txt
go run ./cmd/cyber mcp                        # serveur MCP sur stdin/stdout (lancé par le client IA)
go vet ./... && go test -race ./...           # vérifications et tests (sans réseau), dont le jeu de référence
```

- `cyber rfc --source <dossier> [--force] [--sortie <dossier>] [N…]` lit `<dossier>/rfcN.txt`. Sans numéro, il traite toutes les entrées RFC qui n'ont pas encore de texte ; avec des numéros, seulement celles-ci. Si `<dossier>/rfc-index.txt` existe, il refuse une RFC « Obsoleted by » ou Historic et en tire la catégorie et la date de `version_document`. `--force` reconvertit les textes existants et lève ce refus. `--sortie` écrit dans un autre dossier pour un aperçu (numéros obligatoires, entrée non exigée). Le code est dans `tools/internal/rfc`, testé sur des extraits de `testdata/`.
- `cyber rfc --statut --source <dossier>` ne convertit rien : il relit `<dossier>/rfc-index.txt` et liste les RFC de la base devenues obsolètes ou historiques (code de sortie 1 s'il y en a), puis celles mises à jour par des RFC en vigueur absentes de la base.
- `cyber maj` vérifie trois familles, une ligne par document à signaler puis un bilan (`-v` ajoute les documents à jour et les pistes d'ajout de RFC) :
  - **PDF** (textes avec `pdf`) : télécharge le PDF et compare son SHA-256 à `empreinte_pdf`. Une réponse qui n'est pas un PDF (page HTML d'un lien déplacé) est une erreur. Une empreinte différente peut ne venir que des métadonnées du PDF : la comparaison du texte (`pdftotext`) tranche.
  - **RFC** : télécharge `rfc-index.txt` dans `_cache/rfc/`, puis applique `cyber rfc --statut`.
  - **GitHub** (`texte_source` en `https://github.com/<o>/<r>/tree/<réf>/…`) : lit les tags du dépôt par le protocole HTTP de Git (`<dépôt>.git/info/refs`, pas l'API) et compare leur numéro de version à celui de `<réf>` (`v5.0.0` < `v5.1.0_release` ; les tags sans numéro comme `latest` sont ignorés).
  Le code est dans `tools/internal/maj`, testé avec des serveurs HTTP locaux. La procédure complète, avec l'accord de l'utilisateur, est la skill Claude Code `/maj-docs` (`.claude/skills/maj-docs/SKILL.md`).
- **Jeu de requêtes de référence** (`tools/internal/mcpserver/reference_test.go`) : une vingtaine de recherches sur le vrai corpus, avec les documents attendus dans les premiers rangs, la taille maximale des réponses, le découpage de la RFC 4949, les relations et les exigences. Il protège le classement (poids, pénalités, synonymes) : après une retouche du classement ou un ajout de contenu, il doit passer ; un échec signale une régression ou une attente à revoir. Il s'ignore si le corpus est absent.
- **Intégration continue** : `.github/workflows/ci.yml` lance `gofmt`, `go vet`, `go test -race`, `cyber lint` et vérifie que `catalogue.md` est à jour, à chaque push.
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
- **Phase 10** : clôture des pistes de la vérification de novembre 2026 : jeu de requêtes de référence, découpage des blocs de code ouverts dans une liste (glossaire de la RFC 4949), paramètre `numero` de `lire_texte`, synonymes français-anglais, mots vides, extraits centrés, relations entre RFC, outil `exigences`, `cyber rfc --statut`, avertissements du lint, tests directs des commandes, intégration continue ; serveur MCP 0.6.0. ✅
- **Phase 11** : vérification de CyberSource par son propre serveur MCP ; domaine `dev-securise`, NIST SSDF et texte intégral d'OWASP ASVS ; README aligné sur le contenu de la base. ✅
- **Phase 12** : `cyber maj` (PDF par empreinte `empreinte_pdf`, statut des RFC, tags GitHub) et skill `/maj-docs` qui demande l'accord avant toute mise à jour ; pas de Docker (le serveur MCP en `go run` sur stdio suffit). ✅
