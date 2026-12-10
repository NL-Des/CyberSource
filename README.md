# CyberSource

Base de connaissances personnelle et privée sur la cybersécurité, écrite en **Markdown standard** : elle se lit dans VS Code, sur GitHub ou par une IA, sans outil particulier.

Le projet est conçu pour être utilisé par **Claude Code** : ouvert dans ce dépôt, Claude lance lui-même le serveur MCP qui interroge la base, et la commande `/maj-docs` lui fait vérifier et mettre à jour les documents. Il reste utilisable sans Claude : ce document donne les commandes pour tout lancer soi-même ([serveur MCP](#utiliser-le-serveur-mcp-avec-claude-code), [mise à jour des documents](#mettre-à-jour-les-documents)), et le détail des commandes `cyber` est dans [_conventions/outillage.md](_conventions/outillage.md).

## Objectifs
- **Centraliser** les références utiles en cybersécurité : référentiels, organismes, outils, bases de vulnérabilités.
- **Citer le texte normatif exact** : guides ANSSI, NIST et CNIL, référentiels OWASP, et RFC de l'IETF utiles à la conception et à la relecture de code sécurisé, convertis en Markdown et consultables section par section.
- **Servir de source fiable pour les IA** : chaque entrée est un fichier Markdown avec un frontmatter structuré (type, domaines, source, date de vérification).

## Périmètre
1. **Gouvernance et conformité** : ISO 27001/27005, RGPD, NIS2, DORA, EBIOS RM, PSSIE.
2. **Défensif** : journalisation, détection, réponse à incident, durcissement.
3. **Offensif** : documentation des techniques d'attaque (MITRE ATT&CK, dépôts de référence), sans usage pratique.
4. **Protocoles et développement sécurisé** : RFC en vigueur sur TLS, PKI, primitives cryptographiques, JOSE/JWT, OAuth, authentification, HTTP et web, DNS, e-mail, SSH et IPsec ; pratiques et exigences de développement sécurisé (NIST SSDF, OWASP ASVS et Top 10).

## Vue d'ensemble
```mermaid
flowchart LR
    E[Entrées .md<br/>frontmatter typé] --> C[cyber index]
    E --> M[serveur MCP cybersource]
    C --> CAT[catalogue.md]
    CAT --> H((Consultation<br/>humaine))
    M --> IA((IA : code<br/>et conseil))
```

Deux usages, une seule source : les mêmes fichiers servent de bibliothèque de références et de ressources fiables pour l'IA.

## Navigation
Commencer par **[catalogue.md](catalogue.md)** : toutes les entrées par type et par domaine.

Les dossiers sont rangés **par nature** (un dossier par type d'entrée). La thématique (gouvernance, défensif, offensif…) passe par les tags `domaines`.

| Dossier | Contenu |
|---|---|
| [10-referentiels/](10-referentiels/) | Normes, réglementations, méthodes, bases de référence, RFC (`rfc-N.md`) |
| [20-guides/](20-guides/) | Guides et recommandations |
| [30-outils/](30-outils/) | Services utilisables directement en ligne |
| [40-depots/](40-depots/) | Dépôts GitHub et sites de téléchargement de logiciels |
| [50-statuts/](50-statuts/) | Pages d'état des services critiques |
| [60-veille/](60-veille/) | Flux d'actualité et d'alertes à suivre soi-même |
| [_textes/](_textes/) | Textes intégraux des PDF officiels et des RFC, en Markdown |
| [_templates/](_templates/) | Modèles pour créer une entrée |
| [_conventions/](_conventions/) | Conventions détaillées, un fichier par tâche |
| [tools/](tools/) | Outillage Go (lint, index, conversion des RFC, détection des mises à jour, serveur MCP) |

Les conventions (frontmatter, tags, nommage, textes intégraux, outillage) sont découpées par tâche dans [_conventions/](_conventions/) ; [architecture.md](architecture.md) en donne l'index.

## Utiliser le serveur MCP avec Claude Code
Le serveur MCP `cybersource` (commande `cyber mcp`) permet à Claude Code d'interroger la base pendant que vous travaillez. Il expose quatre outils en lecture seule : `rechercher`, `lire_entree`, `lire_texte` et `exigences`. Claude Code lance le serveur lui-même et dialogue avec lui en JSON-RPC sur l'entrée et la sortie standard. Le serveur relit les fichiers à chaque appel : une entrée ajoutée ou modifiée est visible tout de suite, sans redémarrage.

Les réponses restent courtes pour ne pas saturer le contexte de l'IA :
- `rechercher` classe les résultats par pertinence (score BM25 : un mot rare pèse plus qu'un mot courant, un mot du titre plus qu'un mot du corps, sources officielles favorisées) et les pagine (`limite`, 20 par défaut ; `decalage`). Si `tronque` est vrai, `suite` donne le décalage de la page suivante. Avec `dans_textes`, chaque texte intégral renvoie ses 3 sections les plus pertinentes, 10 textes par page.
- `lire_texte` renvoie le sommaire d'un texte intégral, puis une section, demandée soit par `numero` (sa position dans le sommaire), soit par `section` : titre, identifiant (`R12`) ou numéro de chapitre (`4` donne « 4. Definitions », `3.1.1` donne « 3.1.1. … »). Un sommaire de plus de 150 sections est condensé aux niveaux de titre les plus hauts, avec le nombre de `sous_sections` de chacun ; `numero` + `sommaire: true` donne le sommaire d'une section. Un sommaire ou un contenu trop long (plus de 30 000 caractères) est paginé de la même façon.
- `exigences` liste les phrases normatives d'une RFC (MUST, SHOULD…), filtrées par `niveau` (exact : MUST ne renvoie pas MUST NOT), par `section` (sous-sections comprises) ou par mots : par exemple tous les MUST NOT de la RFC 9325, pour relire une implémentation.
- La recherche ignore la casse et les accents (« coeur » trouve « cœur ») et sépare les identifiants collés (« rfc9325 » trouve « RFC 9325 »). Un mot seul est cherché comme fragment (« tls » trouve aussi « starttls »). Une expression entre guillemets (`"mot de passe"`, « mot de passe ») est cherchée telle quelle, en mots entiers, même coupée par un retour à la ligne  : `"tls"` ne trouve plus « starttls ». Le pluriel en « s » est toléré : `"mot de passe"` et `"mots de passe"` trouvent les deux formes (un mot de 4 caractères ou plus finissant par un seul « s » est ramené au singulier, « dns » et « process » restent entiers). Les mots vides hors guillemets (« de », « la », « les »…) sont ignorés et listés dans `ignores`. L'extrait de chaque section se place sur le passage qui réunit le plus de termes cherchés, et une liste de références n'est renvoyée que si le texte ne correspond nulle part ailleurs.
- La recherche ajoute les synonymes français-anglais du [lexique](_conventions/lexique.md#3-termes-et-variantes) : « mot de passe » cherche aussi « password », « pare-feu » aussi « firewall ». Les formes ajoutées pèsent moitié moins que la forme écrite et sont listées dans `synonymes` ; `sans_synonymes: true` désactive l'extension.

```mermaid
sequenceDiagram
    participant U as Vous
    participant C as Claude Code
    participant S as cyber mcp
    participant B as Base (fichiers .md)
    C->>S: lance le processus (stdin/stdout)
    C->>S: initialize
    S-->>C: nom, version, instructions
    C->>S: tools/list
    S-->>C: rechercher, lire_entree, lire_texte, exigences
    U->>C: « Que dit l'ANSSI sur TLS ? »
    C->>S: tools/call rechercher {texte: "tls"}
    S->>B: relit les entrées
    S-->>C: entrées trouvées
    C->>S: tools/call lire_texte {chemin, section}
    S->>B: lit la section demandée
    S-->>C: contenu de la section
    C-->>U: réponse sourcée
```

### Mettre à jour les documents
Les textes intégraux sont figés à leur conversion. `cd tools && go run ./cmd/cyber maj` signale ceux dont la source officielle a changé : PDF modifié en ligne (empreinte SHA-256 `empreinte_pdf`), RFC qui n'est plus en vigueur, nouvelle version d'OWASP ASVS. La commande ne modifie aucun texte. Dans Claude Code, `/maj-docs` enchaîne la vérification, demande l'accord document par document, puis télécharge, compare et reconvertit en Markdown selon les [conventions](_conventions/textes-integraux.md#mise-à-jour-dun-texte).

```bash
cd tools
go run ./cmd/cyber maj                        # documents à mettre à jour ; code de sortie 1 s'il y en a
go run ./cmd/cyber maj -v                     # ajoute les documents à jour et les RFC absentes de la base qui complètent une RFC de la base
go run ./cmd/cyber maj --seulement pdf        # une seule famille : pdf, rfc ou github
go run ./cmd/cyber maj --telecharger nist-csf-2   # nouveau PDF dans _cache/nist-csf-2.pdf, ancien gardé en .ancien.pdf
go run ./cmd/cyber maj --telecharger rfc-9325     # _cache/rfc/rfc9325.txt, à convertir avec cyber rfc --source ../_cache/rfc
go run ./cmd/cyber maj --initialiser          # écrit empreinte_pdf des textes qui n'en ont pas, d'après _cache/<nom>.pdf
go run ./cmd/cyber maj --initialiser nist-csf-2   # recalcule l'empreinte après une reconversion
```

C'est la seule commande qui accède au réseau : ni la CI ni les tests ne la lancent, et elle n'utilise pas l'API GitHub.

### Citer une RFC
Les RFC (organisme IETF, entrées `10-referentiels/rfc-N.md`) sont celles en vigueur à leur conversion par `cyber rfc`. Chaque texte se termine par l'annexe « Annexe CyberSource — Exigences BCP 14 », qui reprend mot pour mot chaque phrase MUST, SHALL, SHOULD, REQUIRED ou RECOMMENDED, numérotée `E1`, `E2`… avec sa section. Une exigence se cite par sa RFC et sa section, par exemple **RFC 9325 §3.1.1** (« Implementations MUST NOT negotiate SSL version 2. »). L'outil `exigences` filtre ces phrases par niveau, section ou mots. Les `relations` d'une RFC (dans `rechercher` et `lire_entree`) donnent les RFC qu'elle met à jour ou remplace, déclarées dans son en-tête, et, calculées sur la base, celles qui la mettent à jour ou la remplacent (`mise_a_jour_par`, `remplacee_par`) : RFC 9325 → mise à jour par RFC 9852 et RFC 10015. Avant de recommander un protocole ou un algorithme, on cherche aussi les RFC qui le déprécient (ex. RFC 8996 pour TLS 1.0/1.1, RFC 9155 pour MD5/SHA-1 dans TLS 1.2). Lecture des niveaux d'exigence : [_conventions/lexique.md](_conventions/lexique.md).

Prérequis : [Go](https://go.dev/dl/) installé. Pour la configuration depuis un autre projet, il faut aussi la commande `claude` (Claude Code en ligne de commande).

### Dans ce projet
Rien à installer : le serveur est déjà déclaré dans [.mcp.json](.mcp.json), avec une **portée projet**. Claude Code le lance lui-même avec cette commande Go, depuis la racine du dépôt :
```bash
go -C tools run ./cmd/cyber mcp      # équivalent : cd tools && go run ./cmd/cyber mcp
```
Le serveur dialogue sur l'entrée et la sortie standard : on ne le lance à la main que pour un diagnostic (voir « En cas d'échec » ci-dessous).

1. Ouvrez Claude Code à la racine du dépôt.
2. À la première ouverture, Claude Code demande d'approuver le serveur `cybersource` : acceptez. Cette demande protège contre les `.mcp.json` inconnus.
3. Vérifiez avec la commande `/mcp` : `cybersource` doit apparaître comme connecté, avec ses quatre outils.
4. Posez vos questions normalement. Claude appelle les outils de lui-même, et vous pouvez aussi le lui demander explicitement (« cherche dans cybersource… »).

**En cas d'échec**, lancez le serveur à la main pour voir l'erreur, le plus souvent une erreur de compilation :
```bash
cd tools && go run ./cmd/cyber mcp
```
Si rien ne s'affiche, le serveur fonctionne : il attend un client. Quittez avec `Ctrl+C`.

**Optionnel : supprimer les demandes d'autorisation.** Par défaut, Claude Code demande votre accord à chaque appel d'outil. Comme les quatre outils sont en lecture seule, vous pouvez les autoriser une fois pour toutes dans `.claude/settings.json` :
```json
{
  "permissions": {
    "allow": [
      "mcp__cybersource__rechercher",
      "mcp__cybersource__lire_entree",
      "mcp__cybersource__lire_texte",
      "mcp__cybersource__exigences"
    ]
  }
}
```

### Dans un autre projet
`.mcp.json` ne vaut que dans ce dépôt. Pour consulter la base depuis n'importe quel projet, enregistrez le serveur avec la **portée utilisateur**. Dans les commandes ci-dessous, remplacez `<chemin-vers>/CyberSource` par le chemin absolu du dépôt.

**Option A : simple.** Claude Code recompile le serveur à chaque démarrage :
```bash
claude mcp add --scope user cybersource -- \
  go -C "<chemin-vers>/CyberSource/tools" run ./cmd/cyber mcp
```

**Option B : recommandée.** Un binaire compilé démarre plus vite et ne casse pas pendant que vous modifiez le code Go :
```bash
cd "<chemin-vers>/CyberSource/tools"
go build -o ~/.local/bin/cyber ./cmd/cyber
claude mcp add --scope user cybersource -- \
  ~/.local/bin/cyber mcp --root "<chemin-vers>/CyberSource"
```
Relancez `go build` uniquement quand le code Go du serveur change. Les entrées de la base, elles, sont relues à chaque appel.

Ensuite :
- vérifiez avec `/mcp` dans n'importe quel projet ;
- dans ce dépôt, la déclaration de `.mcp.json` (portée projet) prend le pas sur celle de la portée utilisateur.

Pour retirer le serveur de la portée utilisateur :
```bash
claude mcp remove --scope user cybersource
```
Si vous avez suivi l'option B, vous pouvez aussi supprimer le binaire : `rm ~/.local/bin/cyber`.

```mermaid
flowchart LR
    subgraph P[Portée projet]
        MJ[.mcp.json<br/>dans CyberSource] --> CC1[Claude Code<br/>ouvert dans CyberSource]
    end
    subgraph U[Portée utilisateur]
        UJ[~/.claude.json<br/>via claude mcp add] --> CC2[Claude Code<br/>ouvert dans un autre projet]
    end
    CC1 -->|lance| S[cyber mcp<br/>go run ou binaire]
    CC2 -->|lance| S
    S -->|lecture seule| B[(Base CyberSource<br/>entrées + _textes/)]
```

Le serveur trouve la racine de la base en remontant les dossiers jusqu'à celui qui contient `architecture.md`. L'option `--root` permet de l'indiquer explicitement. Détails des commandes : [_conventions/outillage.md](_conventions/outillage.md).

## Principes
- **Un fichier = une entrée**, avec un frontmatter YAML typé.
- **Dossier = nature, tags = thématique.**
- **Fiabilité traçable** : chaque entrée indique sa source et la date de sa dernière vérification.
- **Aucune donnée dynamique stockée** : les états de service, versions et dates de mise à jour se consultent via le lien de l'entrée. De même, le statut d'une RFC (« obsolète », « remplacée par ») n'est pas stocké : seules des RFC en vigueur sont intégrées.
- **Aucun PDF versionné** : on garde le lien officiel, et une copie locale éventuelle va dans `_cache/` (ignoré par git). Le texte intégral converti en Markdown va dans `_textes/`, pour que les IA puissent le consulter.
- **Français par défaut**, sources en anglais acceptées.
