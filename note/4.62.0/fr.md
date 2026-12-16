# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub><b>Français</b></sub></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0 pour Microsoft Windows 10/11

### Nouveautés
- **RT-950 Pro, tous les firmwares aussi dans la version stable** : la copie complète de la mémoire et sa restauration, les passages entre le firmware d'origine, nicFW950 et Ferrite et l'écriture des parties du fichier .ffw ne sont plus des fonctions d'essai : l'auteur les a essayées sur une vraie RT-950 Pro le 15/12/2026 et toutes ont réussi du premier coup
- **Fenêtre du firmware de la RT-950 Pro** : explication à côté du bouton des parties de Ferrite (il s'active après le choix du fichier .ffw), avertissement sur le firmware de service « Backup & Restore » (ne pas le charger sans besoin, et comment y remédier), avertissements du fichier .ffw mis à jour
- **Firmwares dérivés de Ferrite (par exemple Hiram)** : la radio est reconnue comme « compilation non officielle » et seuls les canaux sont gérés ; les réglages ne sont ni lus ni écrits, car ils peuvent se trouver à d'autres positions. Un fichier .ffw non signé par l'auteur de Ferrite n'est pas chargé
- **Copies de sauvegarde** : nouveau bouton « Exporter une copie de sauvegarde… » dans la fenêtre du câble : il enregistre où tu veux un double d'une copie, relu et comparé ; l'original reste dans son dossier
- **Traductions et licences** : tous les textes de la fenêtre du firmware de la RT-950 Pro sont maintenant traduits dans les 12 langues ; AUTEURS_ET_LICENCES précise ce qui vient des projets nicFW950, Ferrite, Hiram et K5TOOL (faits techniques uniquement, aucun code) et que Ferrite est sous licence PolyForm Noncommercial. Quansheng : une radio dotée d'un chargeur de la série 5 est reconnue et le programme s'arrête avec un message clair
- Galerie : 812 modèles de 64 marques (762 avec canaux, 676 avec réglages).

### Notes
- Les fonctions de la RT-950 Pro ont été essayées par l'auteur sur une vraie radio (firmware d'origine V0.30, nicFW950, Ferrite 0.9.12) avec la 4.61.0. Les nouveautés de cette version (firmwares dérivés de Ferrite, exportation des copies, chargeur de la série 5) sont vérifiées sur des radios simulées : Hiram n'a pas été essayé sur une vraie radio.
- Aucun firmware n'est inclus dans le paquet : les fichiers se téléchargent sur les pages de leurs auteurs et restent sous leurs licences.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 1217 comparaisons de structure et 504 lectures / écritures identiques à CHIRP.
