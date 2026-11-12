# Sources de veille

Flux lus par `cyber veille` pour générer le digest hebdomadaire. Une ligne correspond à un flux. Format : `rss`, `atom`, `json` (catalogue CISA KEV) ou `nvd` (API CVE 2.0 de la NVD : les filtres sont dans l'URL, `cyber veille` ajoute les dates de la semaine).

| Nom | Organisme | Flux | Format | Langue | Domaines |
|---|---|---|---|---|---|
| CERT-FR — Alertes | ANSSI | https://www.cert.ssi.gouv.fr/alerte/feed/ | rss | fr | vulnerabilites, veille |
| CERT-FR — Avis | ANSSI | https://www.cert.ssi.gouv.fr/avis/feed/ | rss | fr | vulnerabilites, veille |
| CERT-FR — Actualités | ANSSI | https://www.cert.ssi.gouv.fr/actualite/feed/ | rss | fr | veille |
| CISA — Advisories | CISA | https://www.cisa.gov/cybersecurity-advisories/all.xml | rss | en | vulnerabilites, veille |
| CISA — Known Exploited Vulnerabilities | CISA | https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json | json | en | vulnerabilites |
| NVD — CVE critiques | NIST | https://services.nvd.nist.gov/rest/json/cves/2.0?cvssV3Severity=CRITICAL | nvd | en | vulnerabilites |
| CNIL — Actualités | CNIL | https://www.cnil.fr/fr/rss.xml | rss | fr | conformite, veille |
| Cybermalveillance.gouv.fr — Actualités | GIP ACYMA | https://www.cybermalveillance.gouv.fr/feed/atom-flux-actualites | atom | fr | hygiene, veille |
| NCSC (UK) | NCSC | https://www.ncsc.gov.uk/api/1/services/v1/all-rss-feed.xml | rss | en | gouvernance, veille |
| SANS Internet Storm Center | SANS | https://isc.sans.edu/rssfeed.xml | rss | en | detection, veille |
| ZATAZ | ZATAZ | https://www.zataz.com/feed/ | rss | fr | veille |
| The Hacker News | The Hacker News | https://feeds.feedburner.com/TheHackersNews | rss | en | veille |
| BleepingComputer | BleepingComputer | https://www.bleepingcomputer.com/feed/ | rss | en | veille |
| Krebs on Security | Brian Krebs | https://krebsonsecurity.com/feed/ | rss | en | veille |
| Schneier on Security | Bruce Schneier | https://www.schneier.com/feed/atom/ | atom | en | gouvernance, veille |
| Dark Reading | Dark Reading | https://www.darkreading.com/rss.xml | rss | en | veille |

## Pistes non retenues pour l'instant
- ANSSI (cyber.gouv.fr), ENISA, NIST CSRC : aucun flux public trouvé le 2026-11-10.
