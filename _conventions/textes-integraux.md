# Textes intégraux (`_textes/`)

À lire pour convertir un PDF officiel ou une RFC en Markdown, ou pour comprendre comment le MCP lit ces textes.

Les PDF officiels et les RFC sont convertis en Markdown pour que le serveur MCP puisse les consulter section par section. Les PDF ne sont jamais versionnés, alors que les textes convertis le sont. Les RFC ont leur propre procédure, automatique : voir [§ RFC](#rfc).

## Fichiers
- **PDF téléchargé** : `_cache/<nom-de-l-entree>.pdf` (ex. `_cache/recommandations-tls-anssi.pdf`). Un PDF qui n'a pas encore d'entrée prend un nom en kebab-case, et son entrée est créée au moment de la conversion.
- **Texte converti** : `_textes/<nom-de-l-entree>.md`, avec le même nom de fichier que l'entrée. C'est ce nom qui fait le lien : le MCP ajoute `texte_integral` aux entrées qui ont un texte.

## Frontmatter
Vérifié par `cyber lint` :

```yaml
---
entree: 20-guides/recommandations-tls-anssi.md   # obligatoire : chemin de l'entrée
pdf: https://messervices.cyber.gouv.fr/documents-guides/….pdf   # URL officielle du PDF (ou texte_source)
version_document: "1.2 (2020-03-26), SDE-NT-35/ANSSI/SDE/NP"   # facultatif : version indiquée dans le PDF
empreinte_pdf: sha256:0475a97a…                  # facultatif, avec pdf : empreinte du PDF converti
converti_le: 2026-11-12                          # obligatoire : date de conversion
---
```

- **`pdf` ou `texte_source`** : un texte a **exactement un** des deux champs, avec une URL `http(s)`. `pdf` désigne le PDF officiel ; `texte_source` désigne le texte officiel quand ce n'est pas un PDF (RFC : `https://www.rfc-editor.org/rfc/rfcN.txt` ; OWASP ASVS : dossier des sources Markdown du tag publié, dont le PDF est généré). Une source Markdown officielle est préférée au PDF quand elle existe : ses tableaux sont exacts.
- **`version_document`** : version et date indiquées dans le PDF, avec la référence officielle si elle existe, sous la forme `"<version> (<date>), <référence>"`. La date est au format ISO, avec la précision que donne le PDF : `AAAA-MM-JJ`, `AAAA-MM` ou `AAAA` (ex. `"1.0 (2013-03-30), DAT-NT-006/ANSSI/SDE/NP"`, `"2.0 (2017-09)"`).
- **`empreinte_pdf`** : SHA-256 du PDF converti, `sha256:` suivi de 64 caractères hexadécimaux minuscules, seulement avec `pdf`. Ne pas l'écrire à la main : `cyber maj --initialiser <nom>` le calcule d'après `_cache/<nom>.pdf`, à relancer après chaque reconversion. `cyber maj` le compare au PDF en ligne pour signaler une nouvelle version.
- **`pdf`** : URL directe du PDF, trouvée sur la page indiquée par le `lien` de l'entrée. À défaut, on reprend le `lien`.

## Corps
Il suit la structure du document. Les chapitres deviennent des titres `##`, les sous-parties `###`. Les recommandations sont reprises mot pour mot, avec leur numéro (R1, R2…), et les tableaux sont convertis en Markdown. On retire la page de garde, le sommaire, les en-têtes, les pieds de page et les numéros de page. Le texte avant le premier titre devient la section « Préambule ». Si le document a déjà son propre préambule ou sa propre introduction, on n'écrit rien avant le premier titre, pour ne pas avoir deux préambules.

## Règles de mise en forme
Exemple de référence : [_textes/politique-filtrage-pare-feu-anssi.md](../_textes/politique-filtrage-pare-feu-anssi.md).

- **Titres** : ils gardent leur numéro (`## 3. Titre`, `### 3.1 Titre`, `#### 3.3.1 Titre`). On descend jusqu'à `######` si besoin. Les documents en anglais gardent la ponctuation de numérotation du PDF (`### 3.1. Title`).
- **Recommandations** : chacune a son propre titre, un niveau sous la section qui la contient : `R12`, ou `R12 — Titre` si le PDF lui donne un titre. La ligne suivante donne le texte, en commençant par `R12 : `. Les variantes gardent leur suffixe (`R12-`, `R12--`, `R12+`). Le MCP peut ainsi renvoyer une recommandation seule. Un document qui a son propre schéma d'identifiants le garde (`RègleTailleCléSym`, `GV.OC-01`…) avec la même mise en forme (titre, puis ligne `Identifiant : `). Si l'identifiant du PDF n'est unique que dans son parent (notes `N1` du NIST), on le préfixe par l'identifiant parent (`PR.DS-11.N1`). La liste des schémas et leur lecture sont dans [lexique.md](lexique.md).
- **Mot pour mot** : le texte est repris tel quel, fautes du document original comprises. On recolle seulement les mots coupés en fin de ligne, on développe les ligatures (ﬁ, ﬂ) et on reforme les paragraphes sur une seule ligne.
- **Apostrophes** : `’` et `ʼ` sont remplacées par `'`, pour que la recherche fonctionne.
- **Exposants** : les puissances aplaties par `pdftotext` (ex. « 104 » pour 10 puissance 4) sont rétablies avec les caractères exposants Unicode (`10⁴`, `2¹³`), et non avec `^`, pour être lues immédiatement comme des exposants.
- **Notes de bas de page** : notes Markdown `[^n]`, avec la définition à la fin de la section qui les appelle.
- **Listes** : les puces deviennent des listes `-`, et les énumérations numérotées des listes `1.`.
- **Figures** : à la place de la figure, une ligne `*Figure N – légende*` (ou `*Figure – légende*` si le PDF ne la numérote pas), avec le texte utile qu'elle contient. Une information seulement graphique, comme une couleur, est remplacée par une indication entre parenthèses.
- **Encadrés** (« Information », « Attention », « Exemple »…) : une citation Markdown dont la première ligne est le libellé en gras, suivie directement du contenu, chaque ligne commençant par `> ` (ex. `> **Information**` puis `> Texte…`).
- **Annexes** : titre `## Annexe A — Titre` pour les documents en français. Les documents en anglais gardent la forme du PDF (`## Appendix A. Titre`). On retire la liste récapitulative des recommandations (doublon). On garde les acronymes, le glossaire et les autres annexes de contenu.
- **Bibliographie** : si le corps y renvoie par des numéros `[n]`, on garde ces renvois tels quels et on reprend la bibliographie à la fin, sous un titre `## Bibliographie`, en liste `- [n] référence` mot pour mot. Quand le document cité a une entrée dans la base, on ajoute après la référence `Entrée de la base : [titre](../20-guides/x.md)` (l'entrée peut pointer vers une version plus récente que celle citée). Si le corps ne renvoie pas à la bibliographie, on la retire. Exemple : [_textes/recommandations-journalisation-anssi.md](../_textes/recommandations-journalisation-anssi.md).
- **Langue** : les documents en anglais (NIST…) restent en anglais. Leurs identifiants (GV.OC-01…) sont conservés tels quels.

## Conversion et contrôle
- **Conversion** : `pdftotext -layout _cache/x.pdf -` fournit le texte brut, que l'IA restructure en Markdown. Aucune commande Go n'est prévue pour les PDF (les RFC, elles, passent par `cyber rfc`).
- **Contrôle après conversion** : `cyber lint` doit passer sans erreur, et le nombre de recommandations doit être le même dans le PDF et dans le Markdown. `lire_texte` doit renvoyer un sommaire conforme à la table des matières du PDF.

## Mise à jour d'un texte
La skill `/maj-docs` mène la procédure : `cyber maj` signale les documents modifiés, l'utilisateur choisit ceux à mettre à jour, puis le nouveau PDF est téléchargé (`cyber maj --telecharger <nom>`, ancien gardé en `_cache/<nom>.ancien.pdf`), comparé à l'ancien avec `pdftotext`, et reconverti selon les règles ci-dessus (`version_document`, `converti_le`, puis `cyber maj --initialiser <nom>`). Si seul le binaire a changé, on met seulement l'empreinte à jour. Une RFC n'est jamais reconvertie : elle est remplacée par son successeur (voir [§ RFC](#rfc)).

## RFC
Les RFC de l'IETF retenues pour la conception et la relecture de code sécurisé ont une entrée `10-referentiels/rfc-N.md` (`type: referentiel`, `organisme: IETF`, `langue: en`, `lien: https://www.rfc-editor.org/rfc/rfcN`) et un texte `_textes/rfc-N.md`. Le titre de l'entrée reprend le titre officiel, suivi de la série quand elle existe : `"RFC 9325 — Recommendations for Secure Use of … (BCP 195)"`.

### Seules les RFC en vigueur
On n'intègre que des RFC **en vigueur à la date de conversion** : ni « Obsoleted by », ni Historic. La vérification se fait avec `rfc-index.txt` (index officiel du RFC Editor, non versionné). Aucun statut n'est stocké (pas de champ « obsolète », « remplacée par » ni « mise à jour par ») : il deviendrait faux. Une RFC remplacée plus tard est remplacée dans la base par son successeur ; `cyber rfc --statut --source <dossier>` relit un `rfc-index.txt` récent et liste les RFC de la base qui ne sont plus en vigueur, ainsi que celles mises à jour par des RFC absentes de la base (pistes d'ajout).

Seules les relations **figées**, déclarées par la RFC elle-même dans son en-tête, sont stockées dans le texte : `met_a_jour` (« Updates ») et `remplace` (« Obsoletes »). Elles ne changent jamais. Le serveur MCP en déduit l'inverse à chaque appel, parmi les RFC de la base : `mise_a_jour_par` et `remplacee_par` (RFC 9325 → mise à jour par RFC 9852 et RFC 10015, qui la citent dans leur `met_a_jour`). Les RFC de **dépréciation** (ex. 8996 pour TLS 1.0/1.1, 9155 pour MD5/SHA-1 dans TLS 1.2) font partie du corpus : l'information « déprécié » se trouve donc par la recherche.

### Conversion par `cyber rfc`
La conversion n'est **pas** faite par l'IA mais par la commande `cyber rfc` (détails : [outillage.md](outillage.md)), à partir des fichiers officiels `rfcN.txt` :

```bash
cd tools
go run ./cmd/cyber rfc --source "<dossier des rfcN.txt>"          # toutes les entrées RFC sans texte
go run ./cmd/cyber rfc --source "<dossier>" --force 9325           # reconvertir une RFC existante
go run ./cmd/cyber rfc --source "<dossier>" --sortie /tmp/x 9325   # aperçu hors de _textes/
```

Pour ajouter une RFC : créer l'entrée, lancer `cyber rfc`, puis `cyber lint` et `cyber index`. Si `rfc-index.txt` est dans le dossier source, la commande refuse une RFC obsolète ou historique, sauf avec `--force`.

Frontmatter produit :

```yaml
---
entree: 10-referentiels/rfc-9325.md
texte_source: https://www.rfc-editor.org/rfc/rfc9325.txt
version_document: "BCP 195 (2022-11), RFC 9325"
met_a_jour: [RFC 5288, RFC 6066]
remplace: [RFC 7525]
converti_le: 2026-12-10
---
```

`met_a_jour` et `remplace` ne sont écrits que s'ils sont non vides ; ils viennent de `rfc-index.txt` (« Updates », « Obsoletes ») ou, à défaut, des lignes `Updates:` et `Obsoletes:` de l'en-tête. `cyber lint` vérifie leur forme (liste de `RFC N`).

`version_document` a la forme `"<catégorie> (<AAAA-MM>), RFC N"`. La catégorie est la série (`BCP 195`, `STD 13`) ou, à défaut, le statut de l'index (`Proposed Standard`, `Draft Standard`, `Informational`…).

### Éléments retirés
- Bloc d'en-tête, Status of This Memo, Copyright Notice, Table of Contents.
- En-têtes et pieds de page (`RFC 9325 … November 2022`, `… [Page 5]`) et sauts de page.
- **Données personnelles** : Authors' Addresses, remerciements et contributeurs, noms des auteurs des références (en tête, et devant chaque document d'une référence de série `[BCP195]`). Une adresse e-mail ou un nom de personne restant dans le texte est remplacé par `[données personnelles retirées]`.

### Mise en forme
- `## Abstract`, puis les sections avec leur ponctuation (`## 3. Title`, `### 3.1. Title`), les annexes (`## Appendix A. Title`) et les références (`## 8. References`, `### 8.1. Normative References`).
- Références en liste `- [RFC2119] …`. Quand la RFC citée est dans la base, la ligne se termine par `Entrée de la base : [RFC 2119](../10-referentiels/rfc-2119.md)`. Une référence de série (`[BCP195]`, `[STD13]`) renvoie à chaque RFC de la base qu'elle cite (`Entrées de la base : [RFC 8996](…), [RFC 9325](…)`).
- Paragraphes recollés sur une ligne, y compris à travers un saut de page ; puces et listes numérotées en listes Markdown.
- Glossaires (`$ terme`, RFC 4949 et 6973) : un titre par terme, un niveau sous la section (`### 3DES`), suivi de la définition. Des synonymes présentés ensemble partagent un titre (`### Diffie-Hellman / Diffie-Hellman-Merkle`). `lire_texte` renvoie ainsi une définition seule.
- Figures, ABNF, code et art ASCII dans des blocs de code, avec le texte exact. Les tableaux du format v3 (`+===+`) deviennent des tableaux Markdown quand l'analyse réussit, sinon ils restent en bloc de code.

### Annexe d'exigences BCP 14
Si la RFC cite BCP 14 (RFC 2119 ou RFC 8174), le texte se termine par une annexe générée, `## Annexe CyberSource — Exigences BCP 14`. Elle reprend **mot pour mot** chaque phrase qui contient un mot-clé normatif, regroupée par section :

```markdown
### §3.1.1 SSL/TLS Protocol Versions

- **E1** · MUST NOT · §3.1.1 — Implementations MUST NOT negotiate SSL version 2.
```

- Mots-clés retenus, en majuscules uniquement : MUST, MUST NOT, REQUIRED, SHALL, SHALL NOT, SHOULD, SHOULD NOT, RECOMMENDED, NOT RECOMMENDED. MAY et OPTIONAL sont exclus (permissifs, ils ajoutent du bruit).
- Ne comptent pas : un mot-clé entre guillemets (phrase type de la section Terminology, citation) ou suivi d'un trait d'union (« MUST-level »).
- Dans un tableau, une cellule qui ne contient que le niveau (`MUST`, `SHOULD+`, `MUST-` : RFC 8221, 8247) est aussi retenue.
- Les identifiants `E1`, `E2`… sont séquentiels et uniques **dans leur texte** seulement. Lecture et citation : [lexique.md](lexique.md).

### Contrôle
`cyber lint` doit passer sans erreur ni avertissement, et `lire_texte` doit renvoyer un sommaire conforme à la Table of Contents de la RFC. `cyber lint` avertit quand le texte propre d'une section dépasse 50 000 caractères hors blocs de code : des titres ont probablement été avalés (le code et les vecteurs de test ne comptent pas). Pour une reconversion, comparer le nombre de phrases normatives du texte source et de l'annexe, et vérifier qu'aucune ligne `[Page n]` ne subsiste.

## Lecture par le MCP
`lire_texte` sans `numero` ni `section` renvoie le sommaire (numero, niveau, titre, taille). Une section se demande de deux façons, exclusives :
- `numero` : sa position dans le sommaire (champ `numero` du sommaire et des résultats de `rechercher`) ;
- `section` : son titre, son identifiant ou son numéro de chapitre, cherché en quatre passes : titre exact, puis identifiant exact (partie avant « — », ex. `R1` ne renvoie pas `R10`, `Fiche 2` ne renvoie pas `Fiche 20`), puis numéro de chapitre en tête du titre (`4` renvoie « 4. Definitions », `3.1` renvoie « 3.1. Title », pas « 3.1.1. Title »), puis correspondance partielle.

La section est renvoyée avec ses sous-sections. Si une passe trouve plusieurs sections (titre répété comme « Pour aller plus loin » dans chaque fiche CNIL, ou identifiant répété dans le PDF comme `PR.DS-11.N1`), aucune n'est choisie : `lire_texte` liste les candidates avec leur numero et leur section parente, et on redemande la bonne avec `numero`. Les titres en double restent donc fidèles au PDF. Un sommaire de plus de 150 sections est condensé aux niveaux de titre les plus hauts, chacun avec son nombre de `sous_sections` ; `numero` + `sommaire: true` renvoie le sommaire d'une section, paginé par 150 si besoin (glossaire plat de la RFC 4949). Un contenu de plus de 30 000 caractères est paginé (`decalage`, `tronque`, `suite`).

Le découpage en sections ignore les titres placés dans un bloc de code, y compris un bloc ouvert en tête d'un élément de liste (`2. ```` : du CommonMark valide, produit par `cyber rfc` quand une définition commence par du texte préformaté).

`rechercher` avec `dans_textes: true` renvoie, pour chaque texte, ses 3 sections les plus pertinentes qui contiennent tous les mots, avec un extrait placé sur le passage qui réunit le plus de termes cherchés, et le nombre total de sections trouvées. Une liste de références n'est renvoyée que si le texte ne correspond nulle part ailleurs (son score reste alors pénalisé), et la reprise d'une section dans l'annexe d'exigences (« §3.1.1 ») n'est pas renvoyée en plus de la section elle-même. La recherche ignore la casse et les accents. Un mot seul est cherché comme fragment ; les mots vides hors guillemets (« de », « la »…) sont ignorés et listés dans `ignores`. Une expression entre guillemets (`"mot de passe"`) est cherchée telle quelle, en mots entiers, même coupée par un retour à la ligne, en tolérant le pluriel en « s » de chaque mot (`"mot de passe"` trouve aussi « mots de passe », et inversement). Les termes de la section 3 de [lexique.md](lexique.md#3-termes-et-variantes) sont étendus à leurs variantes (« mot de passe » cherche aussi « password »), avec un poids moindre, et listés dans `synonymes` ; `sans_synonymes` désactive l'extension.

`exigences` lit l'annexe « Exigences BCP 14 » d'une RFC et renvoie ses phrases sous forme compacte (`id`, `niveaux`, `section`, `phrase`), filtrées par `niveau` (exact), par `section` (sous-sections comprises : `3.1` couvre `3.1.1`, pas `3.10`) et par `texte` (mêmes règles que `rechercher`), paginées par 100.
