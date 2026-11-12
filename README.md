# CyberSource

Base de connaissances personnelle et privée sur la cybersécurité, écrite en **Markdown standard** : elle se lit dans VS Code, sur GitHub ou par une IA, sans outil particulier.

## Objectifs
- **Centraliser** les références utiles en cybersécurité : référentiels, organismes, outils, bases de vulnérabilités.
- **Maintenir une veille** : vulnérabilités, alertes et actualités, via des flux suivis et des digests hebdomadaires.
- **Servir de source fiable pour les IA** : chaque entrée est un fichier Markdown avec un frontmatter structuré (type, domaines, source, date de vérification).

## Périmètre
1. **Gouvernance et conformité** : ISO 27001/27005, RGPD, NIS2, DORA, EBIOS RM, PSSI.
2. **Défensif** : journalisation, détection, réponse à incident, durcissement.
3. **Offensif** : documentation des techniques d'attaque (MITRE ATT&CK, OWASP), sans usage pratique.

## Vue d'ensemble
```mermaid
flowchart LR
    E[Entrées .md<br/>frontmatter typé] --> C[cyber index]
    E --> M[serveur MCP cybersource]
    C --> CAT[catalogue.md]
    C --> J[index.json]
    CAT --> H((Consultation<br/>humaine))
    M --> IA((IA : code<br/>et conseil))
    J --> IA
```

Deux usages, une seule source : les mêmes fichiers servent de bibliothèque de références et de ressources fiables pour l'IA.

## Navigation
Commencer par **[catalogue.md](catalogue.md)** : toutes les entrées par type et par domaine, et le dernier digest de veille.

Les dossiers sont rangés **par nature** (un dossier par type d'entrée). La thématique (gouvernance, défensif, offensif…) passe par les tags `domaines`.

| Dossier | Contenu |
|---|---|
| [10-referentiels/](10-referentiels/) | Normes, réglementations, méthodes, bases de référence |
| [20-guides/](20-guides/) | Guides et recommandations |
| [30-outils/](30-outils/) | Services utilisables directement en ligne |
| [40-depots/](40-depots/) | Dépôts GitHub et sites de téléchargement de logiciels |
| [50-statuts/](50-statuts/) | Pages d'état des services critiques |
| [60-veille/](60-veille/) | Flux suivis et digests hebdomadaires |
| [_textes/](_textes/) | Textes intégraux des PDF officiels, en Markdown |
| [_templates/](_templates/) | Modèles pour créer une entrée |
| [_conventions/](_conventions/) | Conventions détaillées, un fichier par tâche |
| [tools/](tools/) | Outillage Go (lint, veille, index, serveur MCP) |

Les conventions (frontmatter, tags, nommage, textes intégraux, outillage) sont découpées par tâche dans [_conventions/](_conventions/) ; [architecture.md](architecture.md) en donne l'index.

## Principes
- **Un fichier = une entrée**, avec un frontmatter YAML typé.
- **Dossier = nature, tags = thématique.**
- **Fiabilité traçable** : chaque entrée indique sa source et la date de sa dernière vérification.
- **Aucune donnée dynamique stockée** : les états de service, versions et dates de mise à jour se consultent via le lien de l'entrée.
- **Aucun PDF versionné** : on garde le lien officiel, et une copie locale éventuelle va dans `_cache/` (ignoré par git). Le texte intégral converti en Markdown va dans `_textes/`, pour que les IA puissent le consulter.
- **Français par défaut**, sources en anglais acceptées.
