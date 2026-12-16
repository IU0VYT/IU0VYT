# IU0VYT Flash 4.63.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

IU0VYT Flash V.4.63.0 pour Microsoft Windows 10/11

### Nouveautés
- **RT-950 Pro, nouveau choix « Recharger »** : dans la fenêtre du firmware, à côté de « Mettre à jour » et « Remplacer », « Recharger » remet le firmware de l'onglet (d'origine, nicFW950 ou Ferrite), même dans la même version : c'est le moyen de quitter le firmware de service « Backup & Restore » chargé par erreur ou de réparer un chargement raté
- **Fenêtres du firmware plus simples** : explications et légendes raccourcies, notes techniques et phrases répétées supprimées, encadrés du firmware de service et des liens repliables
- **Hiram et firmwares dérivés de Ferrite** : en plus des canaux, les réglages communs avec Ferrite sont gérés ; le fichier .ffw non signé (hiram-tx.ffw) se charge depuis l'onglet Ferrite, avec un avertissement et les mêmes contrôles des empreintes et des zones de mémoire
- **Quansheng UV-K5 avec le chargeur de la série 5** : mise à jour du firmware avec le transfert chiffré, selon le protocole publié par le logiciel libre K5TOOL (GNU GPL v3)
- **Confidentialité** : note dans l'onglet « Info » et fichier PRIVACY.md : le programme ne collecte aucune donnée ; la vérification des mises à jour au démarrage peut être désactivée ; les noms des personnes ayant signalé des défauts ont été retirés des commentaires du code
- Galerie : 812 modèles de 64 marques (762 avec canaux, 676 avec réglages).

### Notes
- Nouveautés vérifiées sur des radios simulées. Le vrai fichier de Hiram a été contrôlé par le programme, mais Hiram et le chargeur de la série 5 n'ont pas été essayés sur une vraie radio : d'abord la lecture seule.
- Aucun firmware n'est inclus dans le paquet : les fichiers se téléchargent sur les pages de leurs auteurs et restent sous leurs licences.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 1217 comparaisons de structure et 504 lectures / écritures identiques à CHIRP.
