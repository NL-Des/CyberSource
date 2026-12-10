---
name: maj-docs
description: Vérifie si les documents officiels de CyberSource (PDF des textes intégraux, RFC, OWASP ASVS) ont une nouvelle version, demande l'accord de l'utilisateur document par document, puis télécharge et reconvertit en Markdown selon les conventions. À lancer quand l'utilisateur tape /maj-docs ou demande de mettre à jour les documents ou les textes intégraux.
---

# Mise à jour des documents sources

Règle absolue : **rien n'est téléchargé, reconverti ni supprimé sans l'accord explicite de l'utilisateur**, donné à l'étape 2 (ou plus tard pour une suppression). Pas de commit.

Toutes les commandes se lancent depuis `tools/`. Détail des options : `go run ./cmd/cyber maj -h`.

## 1. Détecter
```bash
cd tools && go run ./cmd/cyber maj
```
Familles signalées :
- `pdf <nom> : modifié en ligne` : le PDF à l'URL `pdf` du texte n'a plus l'empreinte `empreinte_pdf`.
- `pdf <nom> : sans empreinte` : lancer `go run ./cmd/cyber maj --initialiser` (avec `_cache/<nom>.pdf` présent), rien d'autre à demander.
- `pdf <nom> : erreur` : lien mort ou déplacé (HTML au lieu d'un PDF). Le signaler ; chercher la nouvelle URL sur la page du `lien` de l'entrée seulement si l'utilisateur le demande.
- `github <nom> : nouvelle version publiée, tag …` : dépôt de `texte_source` (OWASP ASVS).
- `rfc rfc-N : n'est plus en vigueur` : RFC obsolète ou historique, à remplacer par son successeur. Les pistes « mise à jour par … absente(s) de la base » n'apparaissent qu'avec `-v` : ce sont des ajouts possibles, pas des mises à jour.

Si rien n'est signalé, le dire et s'arrêter.

## 2. Demander l'accord
Présenter les documents signalés, puis **AskUserQuestion** en multi-sélection (4 options au plus par question ; plusieurs questions si besoin) : quels documents mettre à jour. Ne traiter que ceux qui sont cochés.

## 3. PDF modifié
1. `go run ./cmd/cyber maj --telecharger <nom>` : nouveau PDF dans `_cache/<nom>.pdf`, ancien gardé en `_cache/<nom>.ancien.pdf`.
2. Comparer le texte :
   ```bash
   diff <(pdftotext -layout ../_cache/<nom>.ancien.pdf -) <(pdftotext -layout ../_cache/<nom>.pdf -) | head -200
   ```
   Résumer les changements à l'utilisateur (version, date, recommandations ajoutées, retirées ou modifiées).
   - **Texte identique** (seules les métadonnées du PDF ont changé) : proposer de mettre seulement l'empreinte à jour : `go run ./cmd/cyber maj --initialiser <nom>`. Fin pour ce document.
   - **Texte modifié** : demander confirmation avant de reconvertir (la reconversion d'un long guide est un travail conséquent).
3. Reconvertir `_textes/<nom>.md` en suivant **à la lettre** [_conventions/textes-integraux.md](../../../_conventions/textes-integraux.md) (corps, règles de mise en forme, contrôles). Mettre à jour `version_document` et `converti_le` (date du jour).
4. `go run ./cmd/cyber maj --initialiser <nom>` : nouvelle `empreinte_pdf`.
5. Entrée correspondante (`entree` du texte) : `verifie_le` à la date du jour ; titre ou `lien` seulement s'ils ont changé.
6. Contrôle : même nombre de recommandations dans le PDF et le Markdown, `lire_texte` conforme à la table des matières.
7. Une fois la conversion validée, proposer de supprimer `_cache/<nom>.ancien.pdf`.

## 4. RFC qui n'est plus en vigueur
Le RFC Editor indique le successeur (« Obsoleted by RFC M ») dans `_cache/rfc/rfc-index.txt`.
1. Créer l'entrée `10-referentiels/rfc-M.md` sur le modèle de l'entrée remplacée (conventions : [textes-integraux.md § RFC](../../../_conventions/textes-integraux.md#rfc), [frontmatter.md](../../../_conventions/frontmatter.md)).
2. `go run ./cmd/cyber maj --telecharger rfc-M`, puis `go run ./cmd/cyber rfc --source ../_cache/rfc M` (jamais de conversion à la main).
3. **Demander l'accord** avant de supprimer l'entrée et le texte de l'ancienne RFC ; signaler les entrées et textes qui la citent (`grep -rl "rfc-N.md" ..`).

## 5. Nouvelle version d'un dépôt GitHub (OWASP ASVS)
Pas d'API GitHub. Récupérer les sources Markdown du nouveau tag (`git clone --depth 1 --branch <tag> <dépôt> <dossier du scratchpad>`), reconvertir `_textes/<nom>.md` selon les conventions, et mettre à jour `texte_source` (nouveau tag), `version_document`, `converti_le`, puis `verifie_le` de l'entrée.

## 6. Contrôles finaux
```bash
go run ./cmd/cyber lint
go run ./cmd/cyber index          # si une entrée a été ajoutée, renommée ou son frontmatter modifié
go test ./...                     # dont le jeu de requêtes de référence du MCP
```
Terminer par un bilan : documents mis à jour, ignorés, en erreur, fichiers de `_cache/` restants. Ne pas committer.
