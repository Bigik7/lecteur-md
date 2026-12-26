# Guide de lecture LecteurMD

Bienvenue dans **LecteurMD**, un lecteur Markdown autonome pour Windows. Ce document d’exemple présente les principaux éléments de *GitHub Flavored Markdown*.

## Pourquoi un lecteur dédié

Un fichier `.md` reste du texte brut. LecteurMD le transforme en page lisible, avec une typographie soignée, un sommaire et un thème clair ou sombre.

### Points forts

- Ouverture par le bouton **Ouvrir**, par glisser-déposer, ou en ligne de commande
- Sommaire construit à partir des titres
- Recherche dans le document
- Images locales résolues à côté du fichier

## Tableau des raccourcis

| Action | Raccourci | Description |
| --- | --- | --- |
| Ouvrir | `Ctrl+O` | Affiche le sélecteur de fichiers Windows |
| Rechercher | `Ctrl+F` | Cherche un mot dans le document |
| Recharger | `F5` | Relit le fichier depuis le disque |
| Imprimer | `Ctrl+P` | Ouvre l’impression ou l’enregistrement PDF |

## Liste de tâches

- [x] Installer LecteurMD en copiant `LecteurMD.exe`
- [x] Ouvrir un fichier Markdown
- [ ] Définir LecteurMD comme application par défaut des `.md`
- [ ] Essayer le thème sombre

## Citation

> La lecture confortable commence par une page claire, un contraste juste et assez d’espace autour du texte.

## Exemple de code

```go
package main

import "fmt"

func main() {
	fmt.Println("Bonjour depuis un bloc de code Markdown")
}
```

```python
def saluer(nom: str) -> str:
    return f"Bonjour, {nom} !"
```

## Image locale

L’image ci-dessous est chargée relativement au dossier du fichier Markdown.

![Schéma de lecture](images/schema-lecture.png)

## Texte barré et lien

Cette ancienne consigne est ~~obsolète~~. Pour en savoir plus, consultez [la spécification CommonMark](https://spec.commonmark.org/).

---

Fin du document d’exemple.
