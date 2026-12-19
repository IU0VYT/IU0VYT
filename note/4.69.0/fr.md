# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 pour Microsoft Windows 10/11

### Nouveautés
- **Sécurité : alertes CodeQL corrigées (5/6)** : la restauration de la copie complète de la mémoire de la RT-950 Pro ne lit que le fichier choisi par l'utilisateur, jamais un chemin envoyé avec la requête ; dans la version de test (Linux), les adresses des serveurs simulés ne sont acceptées que si elles désignent cet ordinateur ; le banc d'essai des traductions ne prend plus le dossier et la langue depuis la ligne de commande
- Galerie : 820 modèles de 64 marques (770 avec canaux, 684 avec réglages).

### Notes
- Rien ne change à l'usage : la copie complète se restaure comme avant.
- Programme indépendant, non affilié aux constructeurs des radios.
- Tests réussis : partie générale de la suite ; les pilotes des radios sont inchangés par rapport à la 4.68.0 (comparaisons avec CHIRP non répétées).

---

Cette version comprend aussi les nouveautés de la version 4.68.0, qui n'a pas eu de version stable à elle. Les voici.

## IU0VYT Flash 4.68.0

### Nouveautés
- **Quatre nouvelles radios avec les pilotes de CHIRP** : poste mobile pour la bande des 4 m AnyTone AT-5189 (250 canaux), Wouxun KG-989G (GMRS, 400 canaux), Retevis RB48 Plus (GMRS, 30 canaux à fréquence fixe) et WLN KD-C1T (PMR446, 16 canaux), avec canaux et réglages
- **Alignement sur le CHIRP de décembre 2026** : Yaesu VX-6 (fréquences au pas de 12,5 kHz), FTM-300DR et FTM-150 (canaux de 8,33 kHz de la bande aéronautique, décalages au-delà de 12,75 MHz, noms avec caractères japonais ; la FTM-150 vaut aussi pour la version R, avec des noms de 8 caractères et la réception jusqu'à 550 MHz), Kenwood TH-D74, TH-D75 et TM-D750 (sur la TM-D750, la FM étroite et le mode DR ont maintenant les bonnes valeurs)
- **Ferrite et Hiram : module SSB après un changement de firmware** : la procédure guidée vers Ferrite et vers Hiram rappelle, en dernière étape, d'installer le module SSB : chaque retour au firmware d'origine le retire de la radio (constaté sur la RT-950 Pro)
- **Hiram essayé sur une vraie radio** : l'avertissement « non testé » a été retiré de sa fiche : canaux, zones, module SSB et changements de firmware ont été essayés par l'auteur sur une RT-950 Pro

### Notes
- Les quatre nouvelles radios sont vérifiées sur des radios simulées et comparées octet par octet avec CHIRP ; aucune n'a été essayée sur une vraie radio : d'abord la lecture seule.
- Kenwood TM-D750 : un canal en FM étroite ou en mode DR écrit avec une version précédente doit être vérifié et réécrit.
