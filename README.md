# LecteurMD

Lecteur Markdown autonome pour Windows 11 (x64). Un seul fichier `LecteurMD.exe`, sans installation, sans console et sans DLL à copier à côté de l’exécutable.

## Utilisation

1. Double-cliquez sur `LecteurMD.exe`.
2. Cliquez sur **Ouvrir un fichier .md**, ou glissez-déposez un fichier dans la fenêtre.
3. Vous pouvez aussi lancer :

```text
LecteurMD.exe "C:\chemin\vers\notes.md"
```

Windows 11 inclut le runtime Microsoft Edge WebView2, utilisé pour l’affichage.

## Fonctions

- Markdown GitHub : titres, listes, cases à cocher, tableaux, citations, liens, images locales, blocs de code colorés
- Sommaire, thèmes Clair / Sombre, taille du texte, recherche, fichiers récents, rechargement, impression / PDF
- Interface en français

## Compilation depuis Linux

```bash
./scripts/build-windows.sh
```

Le binaire est écrit dans `dist/LecteurMD.exe`.

## Tests

```bash
go test ./...
```
