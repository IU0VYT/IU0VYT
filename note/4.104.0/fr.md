# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 pour Microsoft Windows 10/11

### Nouveautés
- **Retevis RT80 : nouvelle radio, en lecture seule** : on lit fréquences, tonalités et noms des canaux, à enregistrer ou à copier vers une autre radio ; l'écriture reste désactivée. Protocole tiré du programme du constructeur.
- **Canaux DMR : code couleur, slot et contact pour toutes les familles** : les trois colonnes arrivent aussi sur Baofeng RD-5R, DM-1801, DR-1801UV et DM-32UV, OpenGD77 et OpenUV380, la famille AnyTone et BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 et P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. Un contact absent de la radio est ajouté.
- **Nouvelle colonne « Groupes RX »** : les groupes qu'un canal DMR écoute, écrits comme des numéros séparés par des virgules, pour les radios TYT et leurs jumelles (MD-UV380, MD-380 et les autres), Baofeng RD-5R et DM-1801, Retevis HD1 et HD2 ; les listes et les contacts manquants sont ajoutés. Le menu « Trier » trie aussi par groupes.
- **Retevis RT73 et Radioddity DB25-D** : contact des canaux DMR et sommes de contrôle en lecture et en écriture, vérifiés sur des mémoires de vraies radios.
- **Retevis HD1 et HD2** : parmi les réglages aussi les autres ID DMR ; sur la HD1 l'écriture attend 10 secondes après le redémarrage de la radio.
- **Export en tableau et DR-1801UV** : les fichiers Excel et CSV ont aussi les colonnes DMR ; sur la DR-1801UV un nouveau canal DMR naît avec le slot 1.
- Galerie : 902 modèles de 64 marques (851 avec canaux, 771 avec réglages).

### Notes
- Les nouvelles colonnes et la RT80 ne sont pas encore testées sur de vraies radios : d'abord la lecture seule ; après la première écriture, vérifie sur la radio canaux, contacts et listes.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : suite complète, avec les comparaisons octet par octet avec CHIRP.
