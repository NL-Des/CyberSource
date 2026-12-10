# Bilan du serveur MCP CyberSource

Bilan de la vérification du serveur MCP `cybersource` (novembre 2026) et de la clôture de ses pistes (décembre 2026). Serveur en **version 0.6.0**. Ce fichier n'est pas une entrée de la base : pas de frontmatter, et il n'est lu ni par `cyber lint` ni par le serveur MCP.

## Sommaire
1. [Vérification initiale](#1-vérification-initiale)
2. [Ce qui a été fait](#2-ce-qui-a-été-fait)
3. [Ce qui n'a pas été retenu](#3-ce-qui-na-pas-été-retenu)
4. [Limites qui demeurent](#4-limites-qui-demeurent)
5. [Mesures](#5-mesures)
6. [Pour reprendre](#6-pour-reprendre)

---

## 1. Vérification initiale

**But** : vérifier que le serveur MCP reposait sur de bonnes bases avant de poursuivre le projet : code Go, usage réel par une IA, architecture, conventions.

**Verdict** : bases saines (chemins confinés, erreurs exploitables, architecture claire), avec un défaut bloquant : la taille des réponses (« tls » avec `dans_textes` : ~42 000 tokens, rejeté par Claude Code). Corrigé en version 0.5.0 : classement BM25, pagination, sommaires condensés, expressions exactes entre guillemets, pluriel en « s », suppression d'`index.json`.

---

## 2. Ce qui a été fait

| Piste | Réalisation | Où |
|---|---|---|
| A1. Jeu de requêtes de référence | ~20 recherches sur le vrai corpus avec les documents attendus dans les premiers rangs, et une taille maximale de réponse. Le test échoue bien si la pénalité des bibliographies passe à 1 | `mcpserver/reference_test.go` |
| Limite « RFC 4949 » | **Cause trouvée** : un bloc de code ouvert en tête d'un élément de liste (`2. ````) n'était pas reconnu, alors que sa clôture l'était. L'état s'inversait et tous les titres suivants étaient avalés (12 textes touchés). Le découpage est corrigé, sans reconversion. « strength » passe de 174 000 à 909 caractères, et la RFC 4949 de 1 419 à 1 681 sections | `textes.fenceCode` |
| B1. Sections géantes | Avertissement de `cyber lint` au-delà de 50 000 caractères **hors code**. Après la correction, aucun cas. Les 7 sections de plus de 40 000 caractères qui restent sont de vrais vecteurs de test ou exemples (RFC 10073 annexe E, 6234 §8.5, 9881, 9882, 9935, 9964) | `lint.CheckTexte`, `textes.SectionsGeantes` |
| A2. Numéro de section | `lire_texte` sépare `numero` (position dans le sommaire) et `section` (titre, identifiant ou numéro de chapitre). `section: "4"` renvoie « 4. Definitions ». Les messages citent `numero` | `mcpserver.ReadTexte`, `textes.SectionNumero` |
| A6. Extraits | Centrés sur la fenêtre qui réunit le plus de termes distincts, puis le plus d'occurrences | `textes.extract` |
| Limite « mots seuls » | Mots vides hors guillemets (de, la, les…) ignorés, et signalés dans `ignores` | `textes.Analyser` |
| Limite « bibliographies » | Une liste de références n'est renvoyée que si le texte ne correspond nulle part ailleurs | `textes.sansBibliographie` |
| A3. Ponts français-anglais | 25 groupes de synonymes (mot de passe/password, pare-feu/firewall…) cherchés comme un seul terme. La forme ajoutée pèse 0,5. Les ajouts sont listés dans `synonymes`, et `sans_synonymes` désactive l'extension. Un test vérifie que chaque forme figure dans `lexique.md` §3 | `textes/synonymes.go`, `_conventions/lexique.md` |
| A4. Relations entre RFC | **Relations figées seulement** : `met_a_jour` et `remplace`, déclarées dans l'en-tête de la RFC, sont écrites par `cyber rfc` (122 textes reconvertis, corps identiques). L'inverse (`mise_a_jour_par`, `remplacee_par`) est calculé à chaque appel parmi les RFC de la base. La règle « aucun statut stocké » est respectée | `rfc/index.go`, `textes/relations.go` |
| B3. Statut des RFC | `cyber rfc --statut --source <dossier>` : RFC de la base devenues obsolètes ou historiques (0 au 2026-12-10), et RFC mises à jour par des RFC en vigueur absentes de la base (50, des pistes d'ajout) | `rfc.Statut` |
| A5. Exigences BCP 14 | Outil `exigences` : filtre par `niveau` (exact), par `section` (sous-sections comprises) et par `texte`. Sortie compacte, paginée par 100 | `textes/exigences.go`, `mcpserver.Exigences` |
| B2. Vérifications à refaire | Avertissement quand `verifie_le` a plus de 12 mois | `lint.MoisReverification` |
| C2. Tests | Tests directs de `repo` (90 %), `schema` (100 %) et `cmd/cyber` (70 % : chaîne rfc → lint → index → statut, arguments invalides). Défaut trouvé et corrigé : `cyber rfc` ne créait pas `_textes/` | `*_test.go` |
| C1. Intégration continue | `gofmt`, `go vet`, `go test -race`, `cyber lint` et `catalogue.md` à jour, à chaque push | `.github/workflows/ci.yml` |
| Limite « nom du fichier » | Close : ce fichier s'appelle `idees.md` | — |

---

## 3. Ce qui n'a pas été retenu

- **C3. Cache par date de modification** : une recherche dans tout le corpus prend 0,3 à 0,4 s (19 Mo de textes). Le gain ne justifie pas la complexité ni le risque de cache périmé. À reconsidérer seulement si le corpus grossit nettement.
- **C4. Pluriels irréguliers** (-aux/-al, -eaux/-eau, -x) : gain faible en cybersécurité, risque réel de faux positifs. Pour un cas précis, il suffit de chercher les deux formes.

---

## 4. Limites qui demeurent

- **Les mots seuls restent des fragments** (« mot » se trouve dans « remote ») : BM25 compense en grande partie, et les guillemets règlent le cas.
- **Les synonymes ne couvrent que la table** de `lexique.md` §3. Un terme absent n'est pas traduit : on l'ajoute au lexique, puis au code.
- **Les relations inverses ne voient que la base** : `mise_a_jour_par` ne cite pas une RFC absente du corpus. `cyber rfc --statut` comble ce manque.
- **Les tests du serveur sont lents avec `-race`** (~50 s, contre ~5 s sans), à cause du jeu de référence sur le vrai corpus.

---

## 5. Mesures

Vrai corpus : 287 entrées, 244 textes intégraux.

| Appel | 0.4.0 | 0.5.0 | 0.6.0 |
|---|---|---|---|
| `rechercher` « tls » + `dans_textes` | ~42 000 tokens (rejeté) | ~3 450 tokens | ~4 150 tokens |
| Sommaire de la section « 4 » de la RFC 4949 | — | — | ~2 500 tokens (« 4. Definitions », 1 651 sous-sections, paginé) |
| Section « strength » de la RFC 4949 | 174 000 caractères | 174 000 caractères | 909 caractères |
| `exigences` RFC 9325, MUST NOT | — | — | ~490 tokens (12 exigences) |
| `lire_entree` RFC 9325 | — | — | ~220 tokens, avec ses relations |
| « mot de passe » + `dans_textes` | 22 textes, avec du bruit | ANSSI et CNIL seulement | ANSSI en tête, puis RFC 8265, 4949, 3552, 6749 (synonymes) |
| Temps d'une recherche dans tout le corpus | ~0,3 s | ~0,5 s | 0,3 à 0,4 s |

---

## 6. Pour reprendre

### Vérifications
```bash
cd tools
gofmt -l . && go vet ./... && go test -race ./...   # dont le jeu de référence
go run ./cmd/cyber lint                             # 287 entrées, 244 textes intégraux, 0 erreur, 0 avertissement
go run ./cmd/cyber index                            # régénère catalogue.md
go run ./cmd/cyber rfc --statut --source "<dossier des RFC>"
```

### Mesurer une réponse du serveur sans passer par Claude Code
Compiler un binaire temporaire, puis lui envoyer une session JSON-RPC sur l'entrée standard :
```bash
cd tools && go build -o /tmp/cyber ./cmd/cyber && cd ..
printf '%s\n' \
  '{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"rechercher","arguments":{"texte":"tls","dans_textes":true}}}' \
  | (cat; sleep 1.5) | /tmp/cyber mcp | tail -1 \
  | python3 -c 'import sys,json; t=json.load(sys.stdin)["result"]["content"][0]["text"]; print(len(t)//4, "tokens environ")'
```
Repère : Claude Code rejette une réponse d'outil MCP au-delà d'environ 25 000 tokens.

### Après une modification du serveur
Dans Claude Code, `/mcp` puis reconnecter `cybersource` : le processus en cours garde l'ancienne version.

### Après une retouche du classement
Le jeu de référence doit passer. S'il échoue, il faut décider : soit c'est une régression, et on corrige le réglage ; soit l'attente n'est plus juste (nouveau contenu plus pertinent), et on met le cas à jour en le disant dans le commit.
