# Installation et lancement

## 1. Prérequis

```bash
sudo apt update
sudo apt install libfuse2t64
```

## 2. Télécharger l'application

- Lien officiel : https://obsidian.md/fr/download (choisir « AppImage »).
- Ranger le fichier dans le dossier dédié, puis le rendre exécutable :

```bash
mkdir -p ~/"Applications et Logiciels/Obsidian"
mv ~/Téléchargements/Obsidian-1.15.0.AppImage ~/"Applications et Logiciels/Obsidian/"
chmod +x ~/"Applications et Logiciels/Obsidian/Obsidian-1.15.0.AppImage"
```

## 3. Créer le raccourci dans le menu des applications

Pour récupérer votre nom d'utilisateur :
```bash
whoami
```
Pour créer votre raccourci :
```bash
nano ~/.local/share/applications/obsidian.desktop
```

Contenu à coller :

```ini
[Desktop Entry]
Name=Obsidian
Comment=Gestion de connaissances
Exec="/home/Votre_nom_d'utilisateur/Applications et Logiciels/Obsidian/Obsidian-1.15.0.AppImage" --no-sandbox %u
Terminal=false
Type=Application
Categories=Office;
MimeType=x-scheme-handler/obsidian;
```

- Enregistrer : `Ctrl + O`, puis `Entrée` pour confirmer le nom du fichier.
- Quitter : `Ctrl + X`.

Les guillemets autour du chemin dans `Exec` sont nécessaires, si le dossier contient des espaces.

Le nom du fichier doit être exactement `obsidian.desktop`. Si nano crée un `obsidian.desktop.save`, c'est que l'enregistrement n'a pas abouti : le renommer avec
`mv ~/.local/share/applications/obsidian.desktop.save ~/.local/share/applications/obsidian.desktop`.

Rafraîchir le menu :

```bash
update-desktop-database ~/.local/share/applications
```

Obsidian apparaît alors dans le menu des applications GNOME (touche Super, puis taper « Obsidian »).

## 4. Lancer depuis le terminal

```bash
~/"Applications et Logiciels/Obsidian/Obsidian-1.15.0.AppImage" --no-sandbox
```

## 5. Ouvrir le coffre CyberSource

Au premier lancement, choisir « Ouvrir un dossier comme coffre », puis sélectionner `/home/Votre_nom_d'utilisateur/Projets personnels/CyberSource`.
