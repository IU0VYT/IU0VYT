# IU0VYT Flash 4.73.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.73.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.73.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.73.0)

IU0VYT Flash V.4.73.0 pour Microsoft Windows 10/11

### Nouveautés
- **Bajeton BJ-8300 avec TEMPRA, «Identifier»** : la radio avec le firmware TEMPRA est maintenant reconnue automatiquement, à chaque vitesse du câble (460800, 115200, 57600 bauds), et son onglet s'ouvre ; avec l'onglet du firmware d'origine, une radio avec TEMPRA n'est plus lue par erreur : le programme indique le bon onglet
- **Bajeton BJ-8300, firmware** : la radio n'entre en mode mise à jour qu'à la main (allumée en maintenant enfoncées les deux touches PTT latérales) : la fenêtre guide désormais uniquement cette procédure, pour mettre à jour, installer TEMPRA et revenir au firmware d'origine
- **TEMPRA** : les réglages comprennent aussi l'indicatif, le destinataire et le dernier message APRS, le dernier message Morse, le canal de C et le VFO de C
- **Quansheng UV-K1 / UV-K5 V3 avec le firmware deltafw** : nouvel onglet : canaux, réglages de base, reconnaissance automatique et chargement du fichier .bin de deltafw ; le retour à l'original ou à un autre firmware se fait comme dans les autres onglets
- **Archive des relais** : la colonne «Locator» reste visible mais ne se modifie plus dans la ligne : le locator se corrige dans le panneau latéral du relais
- Galerie : 828 modèles de 64 marques (778 avec canaux, 693 avec réglages).

### Notes
- Les nouveautés sont vérifiées sur des radios simulées (TEMPRA aussi avec le module de son auteur pour CHIRP, deltafw d'après les sources du firmware), pas encore sur de vraies radios : d'abord la lecture seule.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : suite complète, avec les comparaisons octet par octet avec CHIRP.
