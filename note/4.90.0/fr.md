# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 pour Microsoft Windows 10/11

### Nouveautés
- **Retevis, 11 nouvelles radios** : RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, les versions européennes de la RT86S (PMR446) et de la RT86A, et la mobile R1 : canaux et réglages, avec protocole et mémoire tirés des logiciels du fabricant.
- **Radtel et Baofeng, 7 nouvelles radios** : Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88 ; Baofeng BF-V1. Canaux et réglages, y compris le mot de passe de programmation quand il existe.
- **Retevis RB68 et RB668** : les réglages sont maintenant disponibles (squelch, TOT, balayage, guide vocal, VOX, quatre fonctions des touches latérales), ainsi que le mot de passe de programmation.
- **Corrections pour la famille Retevis RT21** : sur RB626, RB89, RT86, RT86S, RT86A, RB28B et RB628B, supprimer ou déplacer un canal modifiait certains réglages de la radio (squelch, TOT, guide vocal) : ce n'est plus le cas. RT86A : le balayage et la puissance des canaux étaient lus et écrits au mauvais endroit (CHIRP a la même erreur) et il y a maintenant trois puissances. RT86S : niveau et retard du VOX au bon endroit.
- Galerie : 873 modèles de 64 marques (824 avec canaux, 737 avec réglages).

### Notes
- Les nouvelles radios ont été testées avec des radios simulées et comparées aux logiciels des fabricants : pas encore sur de vraies radios. La première fois, faites seulement la lecture.
- Si vous avez programmé une RT86A avec une version précédente de ce programme, relisez-la avec le câble avant de la modifier : le balayage et la puissance apparaîtront différemment.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : suite complète, avec les comparaisons octet par octet avec CHIRP.
