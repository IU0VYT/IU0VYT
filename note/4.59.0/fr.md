# IU0VYT Flash 4.59.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.59.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0)

IU0VYT Flash V.4.59.0 pour Microsoft Windows 10/11

### Nouveautés
- **Radtel RT-950 Pro, remplacement guidé du firmware** : dans la fenêtre du firmware, « Remplacer » accompagne maintenant pas à pas entre le firmware d'origine et nicFW950 : quoi faire avant le chargement (enregistrer canaux et réglages, copie complète de la mémoire conseillée, fichier .BTF d'origine sous la main) et quoi faire après ; le chargement ne démarre que lorsque toutes les lignes sont cochées. Le passage à Ferrite reste réservé aux versions de test ; depuis l'onglet Ferrite, le firmware peut seulement être mis à jour, et pour revenir en arrière le programme renvoie à Ferrite Console de l'auteur
- **Listes alternatives de 5 à 10** : dans l'archive des relais, les adresses autres que celle d'IK2ANE que l'on peut enregistrer passent de 5 à 10, dans la fenêtre « Listes alternatives » et dans le menu déroulant de l'adresse ; celles déjà enregistrées restent à leur place
- **Yaesu FT-70DR / FT-70DE alignée sur le CHIRP de décembre 2026** : canaux numériques C4FM, tonalités croisées (DCS en émission seulement, tonalité / DCS, DCS / tonalité), nom du canal réécrit seulement s'il change, banques gérées comme le fait la radio et 13 réglages de plus (51 en tout)
- Galerie : 812 modèles de 64 marques (762 avec canaux, 676 avec réglages).

### Notes
- Le remplacement guidé du firmware de la RT-950 Pro suit les indications des auteurs des firmwares, mais n'a pas été essayé sur une vraie radio.
- Yaesu FT-70D : vérifiée par comparaison avec CHIRP et avec une radio simulée, pas sur une vraie radio : d'abord la lecture seule.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 1217 comparaisons de structure et 504 lectures / écritures identiques à CHIRP.
