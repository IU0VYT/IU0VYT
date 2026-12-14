# IU0VYT Flash 4.60.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

IU0VYT Flash V.4.60.0 pour Microsoft Windows 10/11

### Nouveautés
- **Radtel RT-950 Pro avec Ferrite 0.9.12** : correction de l'erreur « version de la radio inconnue » qui apparaissait à chaque connexion depuis la fiche Ferrite (canaux, réglages, parties du fichier .ffw)
- **RT-950 Pro, restauration de la copie complète de la mémoire** : elle ne se termine plus par une erreur à la première tentative. Le firmware de service ne confirme pas l'enregistrement final : le programme relit et vérifie maintenant tous les blocs écrits et termine seul (fonction des versions d'essai)
- **RT-950 Pro, changements de firmware dans les versions d'essai** : firmware d'origine, nicFW950 et Ferrite dans tous les sens, avec une procédure guidée pas à pas, de petits boutons « i » qui ouvrent une courte explication et la copie complète de la mémoire vérifiée par le programme avant tout changement impliquant Ferrite. Les versions stables gardent le passage entre firmware d'origine et nicFW950
- Galerie : 812 modèles de 64 marques (762 avec canaux, 676 avec réglages).

### Notes
- Les changements impliquant Ferrite et la restauration de la copie complète sont des fonctions d'essai : elles n'apparaissent que dans les versions d'essai et sont vérifiées sur des radios simulées ; les essais sur la radio réelle sont en cours.
- Les nouveaux textes des fonctions d'essai sont en italien et en anglais.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 1217 comparaisons de structure et 504 lectures / écritures identiques à CHIRP.
