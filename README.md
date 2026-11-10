# CyberSource

Base de connaissances personnelle et privée sur la cybersécurité, consultée comme un vault **Obsidian**.

## Objectifs
- **Apprendre** : un parcours progressif, de débutant à autonome.
- **Comprendre** : les fondamentaux et les mécanismes derrière les menaces et les protections.
- **Monter en compétence** : formations, labs, certifications, référentiels.
- **Maintenir une veille** : vulnérabilités, alertes et actualités, via des flux suivis et des digests hebdomadaires.

Le projet sert aussi de **source fiable pour les IA** : chaque entrée est un fichier Markdown avec un frontmatter structuré (domaine, niveau, source, date de vérification).

## Priorités
1. **Gouvernance et conformité (GRC)** : ISO 27001/27005, RGPD, NIS2, DORA, EBIOS RM, PSSI.
2. **Défensif (blue team)** : journalisation, détection, réponse à incident, durcissement.
3. **Offensif, en connaissance seulement** : comprendre les attaques pour mieux s'en défendre (MITRE ATT&CK, OWASP), sans usage pratique.

## Navigation
| Dossier | Contenu |
|---|---|
| [00-parcours/](00-parcours/) | Roadmap d'apprentissage |
| [10-fondamentaux/](10-fondamentaux/) | Réseau, systèmes, cryptographie, identité… |
| [20-gouvernance/](20-gouvernance/) | Normes, réglementations, analyse de risque |
| [30-defensif/](30-defensif/) | SOC, détection, réponse à incident, durcissement |
| [40-offensif-connaissance/](40-offensif-connaissance/) | Mécanismes d'attaque (théorie) |
| [50-ressources/](50-ressources/) | Référence externe : hygiène, organismes, vulnérabilités, outils, statuts, formations |
| [60-veille/](60-veille/) | Flux suivis et digests hebdomadaires |
| [_templates/](_templates/) | Modèles Obsidian pour créer une entrée |
| [tools/](tools/) | Outillage Go (lint, veille, mise à jour automatique) |

Les conventions (frontmatter, tags, nommage) sont dans [architecture.md](architecture.md).

## Principes
- **Un fichier = une entrée**, avec un frontmatter YAML typé.
- **Des dossiers pour la nature de l'entrée, des tags pour les domaines.**
- **Fiabilité traçable** : chaque entrée indique sa source, un niveau de confiance et la date de sa dernière vérification.
- **Aucune donnée dynamique saisie à la main** : les états de service sont consultés via un lien, et les dates et versions sont remplies par script.
- **Aucun PDF versionné** : on garde le lien officiel, et une copie locale éventuelle va dans `_cache/` (ignoré par git).
- **Français par défaut**, sources en anglais acceptées.
