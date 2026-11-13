# Lexique des textes intégraux

À lire pour interpréter les identifiants, les échelles et le vocabulaire des textes de `_textes/`, ou pour choisir les mots d'une recherche. Les textes sont repris mot pour mot : ce lexique ne les modifie pas, il dit comment les lire.

La recherche du MCP ignore la casse et les accents : `événement` et `évènement` sont donc déjà équivalents. Elle ne rapproche pas les variantes à trait d'union ni les synonymes : il faut chercher chaque forme (§3).

## 1. Identifiants

| Schéma | Documents | Lecture | Exemple |
|---|---|---|---|
| `Rn` | guides ANSSI | Recommandation n du guide. Elle n'est unique **que dans son guide** : toujours la citer avec le guide (ex. « R12 du guide TLS »). | `R12` |
| `Rn-`, `Rn--` | administration sécurisée, MFA et mots de passe | Variante **dégradée** de `Rn`, à appliquer à défaut de `Rn` ; `--` est encore moins sûre que `-`. | `R9-`, `R9--` |
| `Rn+` | prévu par la convention | Variante **renforcée** de `Rn`. | — |
| `Rn` (hygiène) | guide d'hygiène informatique | « Mesure n » dans le PDF (1 à 42) ; le `R` a été ajouté à la conversion pour suivre le schéma ANSSI. | `R1` |
| `RègleXxx`, `RecoXxx` | mécanismes cryptographiques | Règle (**exigence**) ou recommandation (**conseil**), nommée et non numérotée. | `RègleTailleCléSym` |
| `RèglePQXxx`, `RecoPQXxx` | mécanismes cryptographiques | Variante pour la résistance à la menace **post-quantique**. | `RecoPQHachage` |
| `RègleXxx.n` | mécanismes cryptographiques | Sous-règle n. | `RègleHachage.1` |
| `XX`, `XX.YY`, `XX.YY-nn` | NIST CSF 2.0, NIST SP 800-61 | Fonction, catégorie, sous-catégorie du CSF 2.0. Fonctions : `GV` Govern, `ID` Identify, `PR` Protect, `DE` Detect, `RS` Respond, `RC` Recover. | `GV.OC-01` |
| `XX.YY-nn.Nk` | NIST SP 800-61 | Note k du profil 800-61 sur la sous-catégorie (`Nk` dans le PDF, préfixé à la conversion). Un même identifiant peut apparaître deux fois : `lire_texte` liste alors les deux sections. | `PR.DS-11.N1` |
| `Fiche n` | guide CNIL sécurité des données | Fiche thématique n (1 à 25) ; les fiches 20 à 25 forment la partie « Focus ». | `Fiche 21` |
| `[^n]` | tous | Note de bas de page. | `[^12]` |
| `[n]`, `[Clé]` | guides ANSSI, NIST SP 800-61 | Renvoi vers la bibliographie (`## Bibliographie`) ou les références (`## References`). | `[3]`, `[SP800-150]` |
| référence du document | `version_document` | Référence officielle du PDF, reprise telle quelle. | `ANSSI-PA-099`, `DAT-NT-006/ANSSI/SDE/NP`, `NIST CSWP 29` |

## 2. Niveaux et échelles

| Échelle | Document | Valeurs (ordre croissant) | Où la lire |
|---|---|---|---|
| Niveau de durcissement | recommandations GNU/Linux | minimal < intermédiaire < renforcé < élevé | en fin de titre de la recommandation : `(renforcé)` |
| Niveau de mesure | guide d'hygiène | standard < renforcé | ligne `**Standard**` ou `**Renforcé**` sous le titre |
| Priorité | NIST SP 800-61 | Low < Medium < High | ligne `Priority:` sous la sous-catégorie |
| Tiers CSF | NIST CSF 2.0 | Tier 1 Partial < Tier 2 Risk Informed < Tier 3 Repeatable < Tier 4 Adaptive | Appendix B |
| Tiers d'administration | Active Directory, administration sécurisée | Tier 0 (cœur de confiance : annuaire et ce qui le contrôle) > Tier 1 (serveurs et applications) > Tier 2 (postes et utilisateurs) ; `T0` = Tier 0 | dans le texte |
| Règle / recommandation | mécanismes cryptographiques | Reco (conseil) < Règle (exigence) | préfixe de l'identifiant |

**Attention** : « Tier » a deux sens sans rapport. Chez l'ANSSI, c'est une zone d'administration (Tier 0 = la plus sensible). Chez le NIST, c'est un niveau de maturité (Tier 4 = le plus élevé).

## 3. Termes et variantes

| Terme | Sens | Variantes dans les textes | Lecture |
|---|---|---|---|
| SI | système d'information | `système d'information` | Les deux formes coexistent : chercher les deux. |
| authentification multifacteur | au moins deux facteurs de catégories différentes | `MFA`, `multi-facteur(s)` (administration sécurisée) | Le trait d'union empêche la correspondance : chercher aussi `multi-facteur`. |
| journalisation, journaux | enregistrement des événements | `logs` (surtout NIST, GNU/Linux) | `log` est l'usage anglais ; l'ANSSI écrit « journaux ». |
| pare-feu | équipement de filtrage réseau | `firewall` | — |
| DMZ | zone démilitarisée : zone exposée, cloisonnée du SI interne | `zone démilitarisée` | — |
| messagerie, courriel | e-mail | `courriel`, `e-mail` | — |
| chiffrement | transformation cryptographique réversible avec une clé | `cryptage` (CNIL, mécanismes cryptographiques) | Même notion ; « cryptage » est un terme impropre. |
| cloisonnement | séparation logique ou physique de zones | `segmentation` | Quasi-synonymes ; l'ANSSI emploie surtout « cloisonnement ». |
| durcissement | réduction de la surface d'attaque par la configuration | `hardening` | — |
| authentifiant, secret d'authentification | élément qui prouve l'identité (mot de passe, clé…) | `authentifiant`, `secret d'authentification` (AD) | Ne pas confondre avec `authenticator` (NIST), qui désigne le moyen d'authentification. |
| réponse aux incidents | traitement d'un incident de sécurité | `incident response` (NIST) | Les textes NIST restent en anglais. |
| SIEM, SOC | outil de corrélation des journaux ; centre opérationnel de sécurité | — | Termes anglais conservés partout. |
