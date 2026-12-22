# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 pour Microsoft Windows 10/11

### Nouveautés
- **Radtel RT-950 Pro avec BARA, textes de la langue après le firmware** : correction de l'erreur « le firmware BARA dans la radio n'utilise pas le fichier de langue » qui apparaissait quand les textes partaient tout seuls juste après le chargement du firmware (par exemple en passant de Ferrite à BARA) : n'importe quelle ligne d'erreur de la radio qui venait de redémarrer était prise pour un firmware trop ancien ; le programme attend maintenant, réessaie et écrit dans le journal ce que la radio a répondu
- **Radtel RT-950 Pro, origine de la copie complète** : le programme retient avec quel firmware dans la radio chaque copie complète a été faite (la fiche d'où elle a été faite ; pour une copie indiquée à la main, il le demande) et avertit, avant de l'utiliser ou de la restaurer, si ce n'est pas celle faite avec le firmware d'origine de Radtel
- **Kenwood TM-G707 et TM-V7** : nouvelles fiches pour les deux mobiles (canaux lus et écrits un par un avec la radio allumée ; le TM-V7 a une fiche par bande), avec le décalage du relais écrit dans la radio
- Galerie : 831 modèles de 64 marques (781 avec canaux, 701 avec réglages).

### Notes
- La correction des textes de BARA et les deux Kenwood sont testées avec des radios simulées, pas encore sur de vraies radios.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : partie générale et tests du firmware ; comparaisons avec CHIRP non répétées (pilotes inchangés).
