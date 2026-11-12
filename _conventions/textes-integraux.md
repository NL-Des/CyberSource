# Textes intégraux (`_textes/`)

À lire pour convertir un PDF officiel en Markdown, ou pour comprendre comment le MCP lit ces textes.

Les PDF officiels sont convertis en Markdown pour que le serveur MCP puisse les consulter section par section. Les PDF ne sont jamais versionnés, alors que les textes convertis le sont.

## Fichiers
- **PDF téléchargé** : `_cache/<nom-de-l-entree>.pdf` (ex. `_cache/recommandations-tls-anssi.pdf`). Un PDF qui n'a pas encore d'entrée prend un nom en kebab-case, et son entrée est créée au moment de la conversion.
- **Texte converti** : `_textes/<nom-de-l-entree>.md`, avec le même nom de fichier que l'entrée. C'est ce nom qui fait le lien : le MCP ajoute `texte_integral` aux entrées qui ont un texte.

## Frontmatter
Vérifié par `cyber lint` :

```yaml
---
entree: 20-guides/recommandations-tls-anssi.md   # obligatoire : chemin de l'entrée
pdf: https://messervices.cyber.gouv.fr/documents-guides/….pdf   # obligatoire : URL officielle du PDF
version_document: v1.2                           # facultatif : version indiquée dans le PDF
converti_le: 2026-11-12                          # obligatoire : date de conversion
---
```

- **`version_document`** : version et date indiquées dans le PDF, avec la référence officielle si elle existe (ex. `"1.0 (30 mars 2013), DAT-NT-006/ANSSI/SDE/NP"`).
- **`pdf`** : URL directe du PDF, trouvée sur la page indiquée par le `lien` de l'entrée. À défaut, on reprend le `lien`.

## Corps
Il suit la structure du document. Les chapitres deviennent des titres `##`, les sous-parties `###`. Les recommandations sont reprises mot pour mot, avec leur numéro (R1, R2…), et les tableaux sont convertis en Markdown. On retire la page de garde, le sommaire, les en-têtes, les pieds de page et les numéros de page. Le texte avant le premier titre devient la section « Préambule ». Si le document a déjà son propre préambule ou sa propre introduction, on n'écrit rien avant le premier titre, pour ne pas avoir deux préambules.

## Règles de mise en forme
Exemple de référence : [_textes/politique-filtrage-pare-feu-anssi.md](../_textes/politique-filtrage-pare-feu-anssi.md).

- **Titres** : ils gardent leur numéro (`## 3. Titre`, `### 3.1 Titre`, `#### 3.3.1 Titre`). On descend jusqu'à `######` si besoin.
- **Recommandations** : chacune a son propre titre, un niveau sous la section qui la contient : `R12`, ou `R12 — Titre` si le PDF lui donne un titre. La ligne suivante donne le texte, en commençant par `R12 : `. Les variantes gardent leur suffixe (`R12-`, `R12+`). Le MCP peut ainsi renvoyer une recommandation seule.
- **Mot pour mot** : le texte est repris tel quel, fautes du document original comprises. On recolle seulement les mots coupés en fin de ligne, on développe les ligatures (ﬁ, ﬂ) et on reforme les paragraphes sur une seule ligne.
- **Apostrophes** : `’` et `ʼ` sont remplacées par `'`, pour que la recherche fonctionne.
- **Exposants** : les puissances aplaties par `pdftotext` (ex. « 104 » pour 10 puissance 4) sont rétablies avec les caractères exposants Unicode (`10⁴`, `2¹³`), et non avec `^`, pour être lues immédiatement comme des exposants.
- **Notes de bas de page** : notes Markdown `[^n]`, avec la définition à la fin de la section qui les appelle.
- **Listes** : les puces deviennent des listes `-`, et les énumérations numérotées des listes `1.`.
- **Figures** : à la place de la figure, une ligne `*Figure N – légende*`, avec le texte utile qu'elle contient. Une information seulement graphique, comme une couleur, est remplacée par une indication entre parenthèses.
- **Annexes** : on retire la liste récapitulative des recommandations (doublon). On garde les acronymes, le glossaire et les autres annexes de contenu.
- **Bibliographie** : si le corps y renvoie par des numéros `[n]`, on garde ces renvois tels quels et on reprend la bibliographie à la fin, sous un titre `## Bibliographie`, en liste `- [n] référence` mot pour mot. Quand le document cité a une entrée dans la base, on ajoute après la référence `Entrée de la base : [titre](../20-guides/x.md)` (l'entrée peut pointer vers une version plus récente que celle citée). Si le corps ne renvoie pas à la bibliographie, on la retire. Exemple : [_textes/recommandations-journalisation-anssi.md](../_textes/recommandations-journalisation-anssi.md).
- **Langue** : les documents en anglais (NIST…) restent en anglais. Leurs identifiants (GV.OC-01…) sont conservés tels quels.

## Conversion et contrôle
- **Conversion** : `pdftotext -layout _cache/x.pdf -` fournit le texte brut, que l'IA restructure en Markdown. Aucune commande Go n'est prévue pour cette étape.
- **Contrôle après conversion** : `cyber lint` doit passer sans erreur, et le nombre de recommandations doit être le même dans le PDF et dans le Markdown. `lire_texte` doit renvoyer un sommaire conforme à la table des matières du PDF.

## Lecture par le MCP
`lire_texte` sans `section` renvoie le sommaire (numéro, niveau, titre, taille). Avec `section` (numéro ou titre), il renvoie cette section et ses sous-sections. `rechercher` avec `dans_textes: true` renvoie, pour chaque texte, jusqu'à 5 sections qui contiennent tous les mots, avec un extrait. La recherche ignore la casse et les accents.
