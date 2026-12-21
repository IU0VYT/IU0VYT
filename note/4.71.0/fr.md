# IU0VYT Flash 4.71.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.71.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0)

IU0VYT Flash V.4.71.0 pour Microsoft Windows 10/11

### Nouveautés
- **Radtel RT-950 Pro avec Ferrite et avec Hiram, « Local zone »** : nouvelle colonne « Locator » dans le tableau des canaux : la position du relais (locator, ou latitude et longitude) se lit et s'écrit par câble, et c'est la donnée dont la radio tire la zone des relais proches ; les relais envoyés depuis l'Archive des relais emportent le locator de la liste (par exemple la colonne « QRA (L)oc » de la liste d'IK2ANE)
- **Réglages de Ferrite et Hiram** : nouvelle entrée « Position fixe » (locator ou coordonnées), utilisée par la radio en l'absence de GPS ; l'entrée de la « Local zone » (Éteinte, 10, 20, 30, 50, 80 km) porte désormais ce nom
- **OpenGD77** : la même colonne « Locator » pour la position du relais que le firmware conserve dans chaque canal
- Galerie : 820 modèles de 64 marques (770 avec canaux, 684 avec réglages).

### Notes
- La position des canaux est vérifiée sur des radios simulées et n'a pas encore été essayée sur une vraie radio : d'abord la lecture seule.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : suite complète, avec les comparaisons octet par octet avec CHIRP.
