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

---

Cette version comprend aussi les nouveautés des versions 4.71.0 à 4.77.0, qui n'ont pas eu de version stable à elles. Les voici, de la plus récente.

## IU0VYT Flash 4.77.0

### Nouveautés
- **Radtel RT-950 Pro avec BARA, choix de la langue** : correction de l'erreur « 404 Not Found » du bouton « Choisir la langue… » (la liste des langues était demandée à la page de l'auteur avec un mauvais nom de fichier) ; l'encadré précise maintenant que le choix télécharge et installe tout seul le firmware et les textes de la langue, et la voie manuelle avec les deux fichiers déjà téléchargés reste possible
- **Radtel RT-950 Pro, copie complète de la mémoire** : les procédures de changement de firmware précisent maintenant que la copie utile est celle faite avec le firmware d'origine de Radtel : depuis la fiche d'origine on la fait avant de changer de firmware, depuis les fiches des autres firmwares (nicFW950, Ferrite, Hiram, BARA) on indique celle-là, sans en demander une nouvelle
- **Bajeton BJ-8300, fenêtre du firmware** : elle précise maintenant que le firmware peut être mis à jour, remplacé entièrement par le firmware non officiel TEMPRA et ramené à l'origine, avec les liens pour télécharger les deux firmwares
- **Icom ID-31A, ID-51, ID-51 Plus et ID-51 Plus2** : parmi les réglages, les listes des indicatifs D-STAR (MYCALL, URCALL, relais), en lecture seule comme dans CHIRP

### Notes
- Le choix de la langue de BARA a été testé avec la vraie page de l'auteur (BARA 2.2.9, italien : liste, téléchargement et vérification des empreintes) et avec une radio simulée, pas encore sur une vraie radio. Les listes D-STAR sont comparées avec CHIRP.

## IU0VYT Flash 4.76.0

### Nouveautés
- **Radtel RT-950 Pro avec BARA, choix de la langue** : dans la fenêtre du firmware, le nouvel encadré « Langue de BARA » affiche les langues publiées par l'auteur, télécharge depuis sa page le firmware de la langue choisie et son fichier de textes, les vérifie avec les empreintes SHA-256 de l'auteur et, après la mise à jour, fait écrire à la radio les textes de la langue ; on peut aussi utiliser un fichier .ext.bin déjà téléchargé
- **Firmware de la RT-950 Pro** : les liens « Où télécharger les firmwares » de toutes les fiches (original, nicFW950, Ferrite, Hiram, BARA) comprennent maintenant la page de BARA
- **Réglages** : ajoutés pour Kenwood TH-D74, TH-D75 et TM-D750 et pour Radioddity DB40-G

### Notes
- Le choix de la langue de BARA est vérifié avec une radio simulée et avec les vrais fichiers de l'auteur (BARA 2.2.7, anglais et italien), pas encore sur une vraie radio. Le programme ne contient ni ne redistribue aucun fichier de BARA : il les télécharge, à votre demande, depuis la page de l'auteur. Les nouveaux réglages sont comparés avec CHIRP.

## IU0VYT Flash 4.75.0

### Nouveautés
- **Radtel RT-950 Pro avec le firmware BARA** : nouvel onglet « RT-950 Pro (firmware BARA) » : canaux de 1 à 960, réglages (noms des zones compris), reconnaissance automatique avec « Identifier » et firmware ; BARA se met à jour avec son fichier .btf et s'échange avec le firmware d'origine, nicFW950, Ferrite et Hiram selon les mêmes règles que les autres onglets ; depuis la radio allumée avec BARA le programme la fait entrer seul dans le chargeur
- **Archive des relais** : le panneau latéral de modification se ferme avec le nouveau bouton « ✕ Fermer le panneau », toujours visible en bas du panneau, ou avec la touche Échap ; il se rouvre d'un clic sur un relais de la liste

### Notes
- L'onglet BARA est vérifié avec une radio simulée et avec les vrais fichiers du firmware (BARA 2.2.7), pas encore sur une vraie radio : commencez par la seule lecture. Les textes de BARA dans les langues autres que l'anglais se chargent encore avec le programme BARA App de l'auteur.

## IU0VYT Flash 4.74.0

### Nouveautés
- **Bajeton BJ-8300, firmware** : correction de la mise à jour qui ne démarrait pas dans la 4.73.0 (« la radio ne s'est pas présentée en mode mise à jour ») : avec la radio mise à la main en mode mise à jour (allumée en maintenant enfoncées les deux touches PTT latérales), le programme lui envoie désormais la commande de démarrage, comme le programme du constructeur ; cela vaut pour mettre à jour, installer TEMPRA et revenir au firmware d'origine

### Notes
- La correction est vérifiée sur une radio simulée et avec les deux vrais fichiers de firmware (original V0.12 et TEMPRA V4.6T), pas encore sur la vraie radio.

## IU0VYT Flash 4.73.0

### Nouveautés
- **Bajeton BJ-8300 avec TEMPRA, «Identifier»** : la radio avec le firmware TEMPRA est maintenant reconnue automatiquement, à chaque vitesse du câble (460800, 115200, 57600 bauds), et son onglet s'ouvre ; avec l'onglet du firmware d'origine, une radio avec TEMPRA n'est plus lue par erreur : le programme indique le bon onglet
- **Bajeton BJ-8300, firmware** : la radio n'entre en mode mise à jour qu'à la main (allumée en maintenant enfoncées les deux touches PTT latérales) : la fenêtre guide désormais uniquement cette procédure, pour mettre à jour, installer TEMPRA et revenir au firmware d'origine
- **TEMPRA** : les réglages comprennent aussi l'indicatif, le destinataire et le dernier message APRS, le dernier message Morse, le canal de C et le VFO de C
- **Quansheng UV-K1 / UV-K5 V3 avec le firmware deltafw** : nouvel onglet : canaux, réglages de base, reconnaissance automatique et chargement du fichier .bin de deltafw ; le retour à l'original ou à un autre firmware se fait comme dans les autres onglets
- **Archive des relais** : la colonne «Locator» reste visible mais ne se modifie plus dans la ligne : le locator se corrige dans le panneau latéral du relais

### Notes
- Les nouveautés sont vérifiées sur des radios simulées (TEMPRA aussi avec le module de son auteur pour CHIRP, deltafw d'après les sources du firmware), pas encore sur de vraies radios : d'abord la lecture seule.

## IU0VYT Flash 4.72.0

### Nouveautés
- **Archive des relais** : nouvelle colonne « Locator » dans le tableau de l'archive et dans la fenêtre « Importer des relais dans l'archive » ; le locator se corrige à la main par un double clic, même avant l'importation
- **Bajeton BJ-8300 avec le firmware TEMPRA** : nouvel onglet pour le firmware non d'origine de tempraturbo (de V3.8T à V4.6T) : canaux, 16 banques (colonne « Banques » : un canal peut être dans plusieurs banques), noms des banques et réglages ; mise à jour de TEMPRA et retour au firmware d'origine avec les fichiers .anc
- **Un onglet pour chaque firmware non d'origine** : Quansheng UV-K5 / UV-K6 / UV-5R Plus avec F4HWN, avec egzumer et avec IJV V3, UV-K1 / UV-K5 V3 avec F4HWN Fusion et avec IJV V4, V5, V6, TIDRADIO TD-H8 avec la modification de nicsure : chaque onglet gère les canaux, les réglages et le firmware de son firmware
- **Kenwood TM-D710 et TM-D710G en « mode clone »** : réglages de la radio (66 éléments)

### Notes
- L'onglet TEMPRA est vérifié sur une radio simulée et avec le module de son auteur pour CHIRP (mêmes octets sur le câble), pas encore sur une vraie radio : d'abord la lecture seule.

## IU0VYT Flash 4.71.0

### Nouveautés
- **Radtel RT-950 Pro avec Ferrite et avec Hiram, « Local zone »** : nouvelle colonne « Locator » dans le tableau des canaux : la position du relais (locator, ou latitude et longitude) se lit et s'écrit par câble, et c'est la donnée dont la radio tire la zone des relais proches ; les relais envoyés depuis l'Archive des relais emportent le locator de la liste (par exemple la colonne « QRA (L)oc » de la liste d'IK2ANE)
- **Réglages de Ferrite et Hiram** : nouvelle entrée « Position fixe » (locator ou coordonnées), utilisée par la radio en l'absence de GPS ; l'entrée de la « Local zone » (Éteinte, 10, 20, 30, 50, 80 km) porte désormais ce nom
- **OpenGD77** : la même colonne « Locator » pour la position du relais que le firmware conserve dans chaque canal

### Notes
- La position des canaux est vérifiée sur des radios simulées et n'a pas encore été essayée sur une vraie radio : d'abord la lecture seule.
