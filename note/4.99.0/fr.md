# IU0VYT Flash 4.99.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.99.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0)

IU0VYT Flash V.4.99.0 pour Microsoft Windows 10/11

### Nouveautés
- **Retevis RT27 (PMR446)** : nouvelle fiche, tirée du programme du constructeur : 16 canaux avec puissance, largeur de bande, tonalités et balayage. Les trois derniers octets de chaque canal dépendent de l'étalonnage d'usine de la radio et sont calculés comme le fait le programme du constructeur : c'est pourquoi un fichier ne s'écrit que dans la radio d'où il a été lu. Les autres réglages et l'étalonnage ne sont pas touchés.
- **Mots de passe parmi les réglages, comme dans CHIRP** : Kenwood TM-D710 et TM-D710G en mode clone : mot de passe d'allumage et son interrupteur, qui se désactive tout seul quand le mot de passe est vide. Baofeng K6 / K63 et Radtel RT-880G : mot de passe d'allumage (l'interrupteur existait déjà).
- Galerie : 892 modèles de 64 marques (843 avec canaux, 757 avec réglages).

### Notes
- La fiche de la RT27 et les nouveaux réglages ne sont pas encore testés sur de vraies radios : d'abord la lecture seule.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : suite complète, avec les comparaisons octet par octet avec CHIRP.
