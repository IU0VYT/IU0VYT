# IU0VYT Flash 4.82.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0 pour Microsoft Windows 10/11

### Nouveautés
- **Famille TYT MD-380** : nouvelles fiches pour les TYT MD-380 (aussi Retevis RT3 et RT8), TYT MD-390, Zastone D900, Zastone DP880 et Radtel RT-27D : radios DMR monobande reliées par USB en mode DFU. On modifie les canaux (fréquences, noms, mode analogique / DMR, puissance, largeur de bande, tonalités) ; contacts, groupes et réglages restent ceux de la radio. Mémoire et liaison comparées octet par octet avec le logiciel libre dmrconfig
- **Retevis RT45P** : nouvelle fiche pour le portatif sans licence (PMR446 ou FRS), avec le protocole tiré du logiciel du constructeur : canaux avec tonalités, puissance et largeur de bande ; les réglages restent ceux de la radio. Un mot de passe de programmation, s'il existe, se saisit dans la fenêtre du câble
- **Radtel RT-950 Pro avec le firmware BARA** : essayé sur une vraie RT-950 Pro en décembre 2026 : la fiche ne porte plus l'avertissement « non testé sur une vraie radio »
- **Home** : dans les langues autres que l'italien, la liste des marques n'a plus d'espaces devant les virgules (« Baofeng , Bajeton » : défaut présent depuis la 4.80)
- **Site** : les données pour les moteurs de recherche et l'image d'aperçu indiquent la version actuelle
- Galerie : 846 modèles de 64 marques (796 avec canaux, 705 avec réglages).

### Notes
- Les nouvelles radios sont testées avec des radios simulées (la famille MD-380 aussi par comparaison avec dmrconfig, la RT45P aussi avec les fichiers d'usine du constructeur), pas encore sur de vraies radios : la première fois, faites seulement la lecture.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : suite complète, avec les comparaisons octet par octet avec CHIRP.
