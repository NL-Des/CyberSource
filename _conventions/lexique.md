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
| `XX.n`, `XX.n.m` | NIST SSDF (SP 800-218) | Pratique et tâche. Groupes : `PO` Prepare the Organization, `PS` Protect the Software, `PW` Produce Well-Secured Software, `RV` Respond to Vulnerabilities. Une pratique ou une tâche retirée garde son identifiant avec « Moved to … » (ex. `PW.3`, `PW.4.3`). | `PW.4.1` |
| `Vn`, `Vn.m` | OWASP ASVS | Chapitre et section de l'ASVS (titres `V1 Encoding and Sanitization`, `V1.2 Injection Prevention`). | `V1.2` |
| `n.m.k` | OWASP ASVS | Exigence k de la section `Vn.m`. Les identifiants changent d'une version à l'autre : citer avec la version, au format de l'ASVS `v5.0.0-1.2.5`. | `1.2.5` |
| `Fiche n` | guide CNIL sécurité des données | Fiche thématique n (1 à 25) ; les fiches 20 à 25 forment la partie « Focus ». | `Fiche 21` |
| `[^n]` | tous | Note de bas de page. | `[^12]` |
| `[n]`, `[Clé]` | guides ANSSI, NIST SP 800-61, RFC | Renvoi vers la bibliographie (`## Bibliographie`) ou les références (`## N. References`). | `[3]`, `[SP800-150]`, `[HTTP]` |
| `[RFCxxxx]` | RFC | Renvoi vers une autre RFC, listée dans `## N. References` ; la ligne donne le lien `Entrée de la base : …` quand la RFC citée est dans la base. | `[RFC2119]` |
| `§N.N` | RFC | Section de la RFC (numéro du titre, sans le point final). C'est la forme de citation à privilégier : « RFC 9325 §3.1.1 ». | `§3.1.1` |
| `En` | RFC (annexe CyberSource) | Exigence n de l'annexe « Exigences BCP 14 », générée à la conversion. Unique **seulement dans sa RFC** et renumérotée si la RFC est reconvertie : citer d'abord la section (« RFC 9325 §3.1.1, E1 »). | `E12` |
| `RFC N`, `BCP n`, `STD n` | RFC | Numéro de document, et série qui regroupe une ou plusieurs RFC (BCP = bonne pratique, STD = standard Internet). Une série survit aux remplacements de RFC. | `RFC 9325`, `BCP 195` |
| référence du document | `version_document` | Référence officielle du PDF, reprise telle quelle. | `ANSSI-PA-099`, `DAT-NT-006/ANSSI/SDE/NP`, `NIST CSWP 29` |

## 2. Niveaux et échelles

| Échelle | Document | Valeurs (ordre croissant) | Où la lire |
|---|---|---|---|
| Niveau de durcissement | recommandations GNU/Linux | minimal < intermédiaire < renforcé < élevé | en fin de titre de la recommandation : `(renforcé)` |
| Niveau de mesure | guide d'hygiène | standard < renforcé | ligne `**Standard**` ou `**Renforcé**` sous le titre |
| Priorité | NIST SP 800-61 | Low < Medium < High | ligne `Priority:` sous la sous-catégorie |
| Niveau ASVS | OWASP ASVS | 1 < 2 < 3 ; être conforme à un niveau, c'est satisfaire ses exigences et celles des niveaux inférieurs (L2 = L1 + L2) | ligne `Level:` sous l'exigence ; définitions dans « Application Security Verification Levels » |
| Statut d'un mécanisme | OWASP ASVS, annexe C | D (Disallowed, interdit) < L (Legacy, à remplacer) < A (Approved) | colonne `Status` des tableaux |
| Tiers CSF | NIST CSF 2.0 | Tier 1 Partial < Tier 2 Risk Informed < Tier 3 Repeatable < Tier 4 Adaptive | Appendix B |
| Tiers d'administration | Active Directory, administration sécurisée | Tier 0 (cœur de confiance : annuaire et ce qui le contrôle) > Tier 1 (serveurs et applications) > Tier 2 (postes et utilisateurs) ; `T0` = Tier 0 | dans le texte |
| Règle / recommandation | mécanismes cryptographiques | Reco (conseil) < Règle (exigence) | préfixe de l'identifiant |
| Exigence BCP 14 (RFC 2119, RFC 8174) | RFC | MAY = OPTIONAL (permis) < SHOULD = RECOMMENDED (attendu, sauf raison valable et comprise) < MUST = REQUIRED = SHALL (obligatoire). Formes négatives : SHOULD NOT = NOT RECOMMENDED < MUST NOT = SHALL NOT (interdit). | dans la phrase ; colonne `· MOT-CLÉ ·` de l'annexe |
| Suffixes de niveau | RFC 8221, RFC 8247 (algorithmes IPsec/IKEv2) | `SHOULD-` (pourra descendre à MAY), `SHOULD+` (pourra devenir MUST), `MUST-` (pourra descendre à SHOULD) | tableaux d'algorithmes |
| Statut de RFC | RFC | Informational, Experimental (pas des standards) ; Proposed Standard < Draft Standard < Internet Standard (STD) ; BCP = bonne pratique, de même force qu'un standard | `version_document` du texte |

**Attention** : « Tier » a deux sens sans rapport. Chez l'ANSSI, c'est une zone d'administration (Tier 0 = la plus sensible). Chez le NIST, c'est un niveau de maturité (Tier 4 = le plus élevé).

**RFC** :
- Seuls les mots-clés **en majuscules** sont normatifs (RFC 8174) : « must » ou « should » en minuscules ont leur sens ordinaire en anglais, et ne figurent pas dans l'annexe d'exigences. MAY et OPTIONAL sont normatifs mais exclus de l'annexe.
- **Proposed Standard** est un vrai standard, et la plupart des protocoles en vigueur (TLS 1.3, OAuth 2.0, JWT…) en restent à ce statut : il ne signifie pas « brouillon ». Les brouillons sont les Internet-Drafts, absents de la base.
- Une RFC n'est jamais modifiée : elle est mise à jour (« Updated by ») ou remplacée (« Obsoleted by »). La base ne contient que des RFC en vigueur à leur conversion ; avant de recommander un protocole ou un algorithme, chercher aussi les RFC qui le déprécient (`rechercher` « deprecating » avec `dans_textes`).

## 3. Termes et variantes

Les textes emploient plusieurs formes pour une même notion, en français et en anglais. Le serveur MCP s'appuie sur ce tableau : `rechercher` cherche aussi les variantes d'un terme de la colonne « Terme » ou « Variantes » (« mot de passe » trouve « password »), les liste dans `synonymes` et leur donne un poids moindre que la forme écrite ; `sans_synonymes` désactive l'extension. La table du code (`tools/internal/textes/synonymes.go`) ne contient que des formes présentes ici : `go test` le vérifie. Pour ajouter un synonyme, l'écrire d'abord dans ce tableau, puis dans la table du code.

| Terme | Sens | Variantes dans les textes | Lecture |
|---|---|---|---|
| SI | système d'information | `système d'information` | Les deux formes coexistent : chercher les deux. « SI » n'est pas étendu (trop court). |
| mot de passe | secret mémorisé | `password`, `passphrase` (RFC, NIST) | — |
| authentification | vérification d'une identité revendiquée | `authentication` | — |
| authentification multifacteur | au moins deux facteurs de catégories différentes | `MFA`, `multi-facteur(s)`, `authentification multi-facteur` (administration sécurisée), `multi-factor authentication`, `multifactor authentication` | Le trait d'union empêchait la correspondance : les deux graphies sont désormais cherchées ensemble. |
| journalisation, journaux | enregistrement des événements | `logs`, `logging` (surtout NIST, GNU/Linux, RFC) | `log` est l'usage anglais ; l'ANSSI écrit « journaux ». `log` seul n'est pas étendu (fragment trop fréquent). |
| pare-feu | équipement de filtrage réseau | `firewall` | — |
| DMZ | zone démilitarisée : zone exposée, cloisonnée du SI interne | `zone démilitarisée` | — |
| messagerie, courriel | e-mail | `courriel`, `messagerie électronique`, `e-mail`, `email` | — |
| chiffrement | transformation cryptographique réversible avec une clé | `cryptage` (CNIL, mécanismes cryptographiques), `encryption` | Même notion ; « cryptage » est un terme impropre. |
| déchiffrement | opération inverse du chiffrement, avec la clé | `decryption` | — |
| certificat | lien signé entre une clé publique et une identité | `certificate` | — |
| signature numérique | preuve cryptographique d'origine et d'intégrité | `signature électronique` (sens juridique, plus large), `digital signature` | — |
| clé publique, clé privée | les deux moitiés d'une paire de clés asymétriques | `public key`, `private key` | — |
| fonction de hachage | empreinte de taille fixe, à sens unique | `hash function` | — |
| jeton d'accès | droit d'accès délégué (OAuth) | `access token` | — |
| vulnérabilité | faiblesse exploitable | `vulnerability` | — |
| gestion des correctifs | application suivie des mises à jour de sécurité | `patch management` | « patch » seul n'est pas étendu (méthode HTTP PATCH). |
| cloisonnement | séparation logique ou physique de zones | `segmentation` | Quasi-synonymes ; l'ANSSI emploie surtout « cloisonnement ». |
| durcissement | réduction de la surface d'attaque par la configuration | `hardening` | — |
| authentifiant, secret d'authentification | élément qui prouve l'identité (mot de passe, clé…) | `authentifiant`, `secret d'authentification` (AD) | Ne pas confondre avec `authenticator` (NIST), qui désigne le moyen d'authentification. Non étendu. |
| réponse aux incidents | traitement d'un incident de sécurité | `réponse à incident`, `incident response` (NIST) | Les textes NIST restent en anglais. |
| déni de service | saturation d'un service pour le rendre indisponible | `denial of service` | — |
| hameçonnage | leurre pour obtenir des secrets ou une action | `phishing` | — |
| rançongiciel | logiciel qui chiffre les données contre rançon | `ransomware` | — |
| logiciel malveillant | programme conçu pour nuire | `maliciel`, `malware` | — |
| renseignement en sources ouvertes | collecte d'informations publiques | `OSINT` | — |
| SIEM, SOC | outil de corrélation des journaux ; centre opérationnel de sécurité | — | Termes anglais conservés partout. |
