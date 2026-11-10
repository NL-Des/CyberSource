# CyberSource

Base de connaissances personnelle et privée sur la cybersécurité, consultée comme un vault **Obsidian**.

## Objectifs
- **Centraliser** les références utiles en cybersécurité : référentiels, organismes, outils, bases de vulnérabilités.
- **Maintenir une veille** : vulnérabilités, alertes et actualités, via des flux suivis et des digests hebdomadaires.
- **Servir de source fiable pour les IA** : chaque entrée est un fichier Markdown avec un frontmatter structuré (type, domaines, source, date de vérification).

## Périmètre
1. **Gouvernance et conformité** : ISO 27001/27005, RGPD, NIS2, DORA, EBIOS RM, PSSI.
2. **Défensif** : journalisation, détection, réponse à incident, durcissement.
3. **Offensif** : documentation des techniques d'attaque (MITRE ATT&CK, OWASP), sans usage pratique.

## Navigation
Dans Obsidian, commencer par **[Accueil.md](Accueil.md)** (signet épinglé) : dernier digest et catalogue filtrable.

Les dossiers sont rangés **par nature** (un dossier par type d'entrée). La thématique (gouvernance, défensif, offensif…) passe par les tags `domaines`.

| Dossier | Contenu |
|---|---|
| [10-referentiels/](10-referentiels/) | Normes, réglementations, méthodes, bases de référence |
| [20-guides/](20-guides/) | Guides et recommandations |
| [30-outils/](30-outils/) | Logiciels et services en ligne |
| [40-depots/](40-depots/) | Dépôts GitHub |
| [50-statuts/](50-statuts/) | Pages d'état des services critiques |
| [60-veille/](60-veille/) | Flux suivis et digests hebdomadaires |
| [_templates/](_templates/) | Modèles Obsidian pour créer une entrée |
| [tools/](tools/) | Outillage Go (lint, veille, mise à jour automatique) |

Les conventions (frontmatter, tags, nommage) sont dans [architecture.md](architecture.md). L'installation d'Obsidian est décrite dans [how_to_install_and_launch.md](how_to_install_and_launch.md).

## Principes
- **Un fichier = une entrée**, avec un frontmatter YAML typé.
- **Dossier = nature, tags = thématique.**
- **Fiabilité traçable** : chaque entrée indique sa source et la date de sa dernière vérification.
- **Aucune donnée dynamique saisie à la main** : les états de service sont consultés via un lien, et les dates et versions sont remplies par script.
- **Aucun PDF versionné** : on garde le lien officiel, et une copie locale éventuelle va dans `_cache/` (ignoré par git).
- **Français par défaut**, sources en anglais acceptées.
