# IU0VYT Flash 4.61.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.61.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0)

IU0VYT Flash V.4.61.0 pour Microsoft Windows 10/11

### Nouveautés
- **RT-950 Pro, restauration de la copie complète de la mémoire** : elle réussit à la première tentative. Le contrôle final des blocs se fait maintenant juste après l'écriture : auparavant il venait après une attente pendant laquelle le firmware de service revenait à sa vitesse de départ, et la radio semblait ne pas répondre (fonction des versions d'essai)
- **RT-950 Pro avec Ferrite** : « Identifier » et l'identification automatique reconnaissent la radio ; auparavant il fallait choisir l'onglet à la main et l'avis « un appareil répond mais ne se laisse pas lire » apparaissait
- **« Identifier » avec l'onglet déjà ouvert** : pour la RT-950 Pro avec nicFW950 ou Ferrite et pour les radios avec nicFW un contrôle bref suffit, sans relire toute la mémoire
- **Fenêtre du firmware de la RT-950 Pro** : encadré sur le firmware de service « Backup & Restore » (quand il sert, comment l'utiliser, bouton pour le télécharger), liens vers les pages où télécharger la dernière version du firmware d'origine, de nicFW950, de Ferrite et du firmware de service, bouton « Copier le journal » ; une restauration vaut pour un seul changement de firmware
- Galerie : 812 modèles de 64 marques (762 avec canaux, 676 avec réglages).

### Notes
- La restauration de la copie complète et les passages impliquant Ferrite restent des fonctions d'essai. L'auteur les a essayés sur une vraie RT-950 Pro avec la 4.60.0 ; les corrections de cette version sont vérifiées sur des radios simulées qui se comportent comme la vraie.
- Les nouveaux textes de la fenêtre du firmware sont en italien et en anglais.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 1217 comparaisons de structure et 504 lectures / écritures identiques à CHIRP.
