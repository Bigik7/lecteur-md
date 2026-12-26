# LecteurMD

**LecteurMD** est un lecteur de fichiers Markdown pour Windows 11 (64 bits). L’application se présente sous la forme d’un seul exécutable, `LecteurMD.exe` : pas d’installateur, pas de console au démarrage, et aucune DLL à copier à côté du fichier.

L’interface est en français. Le rendu suit le Markdown GitHub (titres, listes, cases à cocher, tableaux, citations, liens, images locales, blocs de code colorés).

## Utiliser LecteurMD.exe

1. Placez `LecteurMD.exe` dans le dossier de votre choix.
2. Double-cliquez sur `LecteurMD.exe`.
3. Cliquez sur **Ouvrir un fichier .md**, ou glissez-déposez un fichier dans la fenêtre.

Vous pouvez aussi :

- glisser un fichier `.md` sur `LecteurMD.exe` ;
- lancer l’application en ligne de commande :

```text
LecteurMD.exe "C:\chemin\vers\notes.md"
```

- définir LecteurMD comme application par défaut pour les fichiers `.md`.

Sans fichier, l’écran d’accueil propose le bouton **Ouvrir un fichier .md**, une zone de glisser-déposer et la liste des fichiers récents.

Formats acceptés : `.md`, `.markdown`, `.txt`.

Windows 11 inclut déjà le runtime Microsoft Edge WebView2, utilisé pour afficher le document. Si ce runtime manque, installez [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/).

### Raccourcis

| Action | Raccourci |
| --- | --- |
| Ouvrir | `Ctrl+O` |
| Rechercher dans le document | `Ctrl+F` |
| Recharger le fichier | `F5` |
| Imprimer ou enregistrer en PDF | `Ctrl+P` |

### Fonctionnalités

- Sommaire repliable construit à partir des titres
- Thèmes **Clair** et **Sombre**, mémorisés d’un lancement à l’autre
- Taille du texte (`A−` / `A` / `A+`)
- Recherche dans le document
- Liste **Récents**
- Liens externes ouverts dans le navigateur par défaut
- Images locales résolues par rapport au dossier du fichier `.md`

Les préférences sont enregistrées dans `%APPDATA%\LecteurMD\config.json`.

## Compiler LecteurMD.exe

Prérequis : [Go 1.27](https://go.dev/dl/) ou plus récent.

### Depuis Linux

```bash
./scripts/build-windows.sh
```

Le script produit `dist/LecteurMD.exe` (Windows x64, interface graphique, sans fenêtre console).

Équivalent manuel :

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o dist/LecteurMD.exe ./cmd/lecteurmd
```

### Depuis Windows

Dans PowerShell, à la racine du dépôt :

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-H windowsgui -s -w" -o LecteurMD.exe ./cmd/lecteurmd
```

## Tests

```bash
go test ./...
```

Les tests couvrent le rendu Markdown, la résolution des images relatives, les arguments de ligne de commande et l’interface de lecture.

## Organisation du dépôt

- `cmd/lecteurmd` : point d’entrée de l’application
- `internal/markdown` : lecture et rendu Markdown
- `internal/app` : ouverture de fichiers, réglages, API locale
- `internal/ui` : interface HTML/CSS/JS en français
- `testdata` : document d’exemple
- `scripts/build-windows.sh` : compilation croisée vers `LecteurMD.exe`
