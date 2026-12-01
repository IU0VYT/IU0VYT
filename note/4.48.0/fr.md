# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 pour Microsoft Windows 10/11

### Nouveautés
- **Écriture après la copie de sécurité** : avec « lire d'abord la radio et en enregistrer une copie de sécurité », l'écriture pouvait s'arrêter aussitôt avec « la radio ne répond pas ». Certaines radios redémarrent après chaque connexion, même après une simple lecture (constaté sur les Baofeng UV-5R III et UV-5R5, signalé par deux utilisateurs). Le programme attend maintenant et réessaie jusqu'à ce que la radio soit prête (jusqu'à 45 secondes). La correction vaut pour toutes les radios.
- **Langues de l'interface** : suppression de l'italien qui restait dans les 12 autres langues dans les messages d'erreur, les titres des fenêtres de lecture et d'écriture et la ligne de progression (« Lecture… 90% »).
- **Retevis, 8 nouveaux modèles tirés des programmes du constructeur** : RT17, RT617, RT67, RT667, RB635 et RT618 (canaux et réglages) ; B3S et B63S (canaux et 9 réglages).
- **Mot de passe de programmation** : il n'empêche plus la lecture ni l'écriture sur les Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, la Bajeton DM-5000 et la famille Baofeng BF-T17 / BF-T18 / GT-18 ; le mot de passe reste tel quel.
- **Baofeng UV-5R5** : désormais dans la liste des modèles, sous l'onglet UV-5R.
- Galerie : 705 modèles de 54 marques (655 avec canaux, 604 avec réglages).

### Notes
- La correction de l'écriture après la copie de sécurité a été testée avec des radios simulées, pas encore sur une vraie radio.
- Aucun des 8 modèles Retevis n'a été testé sur une vraie radio : d'abord la lecture seule. Les B3S et B63S répondent comme une Baofeng UV-5R : l'onglet doit être choisi à la main.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 915 comparaisons de structure et 380 lectures / écritures identiques à CHIRP.
