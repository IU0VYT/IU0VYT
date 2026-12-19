# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 pour Microsoft Windows 10/11

### Nouveautés
- **Ferrite et Hiram : module SSB depuis les vrais fichiers de Radtel** : correction de « Installer le module SSB… », qui répondait « ce fichier ne contient pas le module SSB » avec tous les fichiers .BTF d'origine (V0.27, V0.29, V0.30) : les fichiers de Radtel se terminent par un bloc court et le programme les écartait avant de chercher. Le module est maintenant trouvé ; un fichier qui n'est pas pour la RT-950 Pro a son propre message. Même correction pour le retour au firmware d'origine depuis Ferrite et Hiram
- Galerie : 816 modèles de 64 marques (766 avec canaux, 680 avec réglages).

### Notes
- Testé avec succès sur une vraie RT-950 Pro : avec Hiram, l'installation du module SSB, les zones et le retour au firmware d'origine V0.30 ; avec Ferrite, l'installation du module SSB.
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 1225 comparaisons de structure et 507 lectures / écritures identiques à CHIRP.

---

Cette version comprend aussi les nouveautés des versions 4.47.0 à 4.66.0, qui n'ont pas eu de version stable à elles. Les voici, de la plus récente.

## IU0VYT Flash 4.66.0

### Nouveautés
- **Ferrite et Hiram : les zones** : colonne « Zone » dans le tableau des canaux, fenêtre « Noms des zones » qui ajoute, renomme et retire les zones, bouton « Affecter à la zone… » pour plusieurs canaux à la fois ; les zones se lisent et s'écrivent avec les canaux. Corrige le canal écrit par le programme qui n'apparaissait pas sur l'écran de la radio tant qu'on ne lui donnait pas une zone (testé sur la RT-950 Pro avec Hiram)
- **Ferrite et Hiram : module SSB** : bouton « Installer le module SSB… » dans la fenêtre du firmware : le programme le prend dans votre fichier .BTF d'origine de Radtel et le remet à la radio allumée, qui le vérifie et le conserve ; sans le module la radio ne reçoit qu'en AM et FM
- **Fenêtre du firmware de la RT-950 Pro** : avec Hiram, les boutons, les avertissements et le mot de confirmation nomment Hiram et non Ferrite ; nouveau bouton pour enregistrer aussi la copie intégrale de la mémoire dans un autre dossier

### Notes
- Les zones et le module SSB n'ont pas encore été testés sur une vraie radio : lisez d'abord la radio et conservez la copie.

## IU0VYT Flash 4.65.0

### Nouveautés
- **Radtel RT-950 Pro avec le firmware Hiram** : nouvelle fiche « RT-950 Pro (firmware Hiram) », reconnue automatiquement, avec canaux, réglages et gestion du firmware (mise à jour, rechargement, remplacement). Les quatre firmwares de la radio (d'origine Radtel, nicFW950, Ferrite, Hiram) s'échangent entre eux dans tous les sens avec la même procédure guidée ; depuis la fiche d'un autre firmware, la radio n'est ni lue ni écrite
- **Ferrite et Hiram : plus de réglages** : 45 nouvelles entrées, réparties en groupes : indicatif, carte du propriétaire, écran, balayage, position et GPS, APRS, DTMF, récepteur HF

### Notes
- Hiram n'a pas été essayé sur une vraie radio : d'abord la lecture seule ; pour changer de firmware, faites d'abord la copie intégrale de la mémoire et suivez la procédure guidée.

## IU0VYT Flash 4.64.0

### Nouveautés
- **Trois nouvelles radios avec les pilotes de CHIRP** : mobile bibande Yaesu FT-8000R (50 + 50 canaux), mobile bibande Retevis MA1 (999 canaux) et répéteur GMRS Retevis RT97S (16 canaux), avec canaux et réglages
- **Vérification des mises à jour** : la case « Vérifier les mises à jour à chaque démarrage » de l'onglet « Info » est maintenant mémorisée après la fermeture du programme ; auparavant le choix était perdu à chaque redémarrage
- **Confidentialité** : l'adresse e-mail d'un auteur de CHIRP a été retirée d'un commentaire du code (le nom reste)

### Notes
- Nouvelles radios vérifiées sur des radios simulées et comparées octet par octet avec CHIRP ; aucune n'a été essayée sur une vraie radio : d'abord la lecture seule.

## IU0VYT Flash 4.63.0

### Nouveautés
- **RT-950 Pro, nouveau choix « Recharger »** : dans la fenêtre du firmware, à côté de « Mettre à jour » et « Remplacer », « Recharger » remet le firmware de l'onglet (d'origine, nicFW950 ou Ferrite), même dans la même version : c'est le moyen de quitter le firmware de service « Backup & Restore » chargé par erreur ou de réparer un chargement raté
- **Fenêtres du firmware plus simples** : explications et légendes raccourcies, notes techniques et phrases répétées supprimées, encadrés du firmware de service et des liens repliables
- **Hiram et firmwares dérivés de Ferrite** : en plus des canaux, les réglages communs avec Ferrite sont gérés ; le fichier .ffw non signé (hiram-tx.ffw) se charge depuis l'onglet Ferrite, avec un avertissement et les mêmes contrôles des empreintes et des zones de mémoire
- **Quansheng UV-K5 avec le chargeur de la série 5** : mise à jour du firmware avec le transfert chiffré, selon le protocole publié par le logiciel libre K5TOOL (GNU GPL v3)
- **Confidentialité** : note dans l'onglet « Info » et fichier PRIVACY.md : le programme ne collecte aucune donnée ; la vérification des mises à jour au démarrage peut être désactivée ; les noms des personnes ayant signalé des défauts ont été retirés des commentaires du code

### Notes
- Nouveautés vérifiées sur des radios simulées. Le vrai fichier de Hiram a été contrôlé par le programme, mais Hiram et le chargeur de la série 5 n'ont pas été essayés sur une vraie radio : d'abord la lecture seule.
- Aucun firmware n'est inclus dans le paquet : les fichiers se téléchargent sur les pages de leurs auteurs et restent sous leurs licences.

## IU0VYT Flash 4.62.0

### Nouveautés
- **RT-950 Pro, tous les firmwares aussi dans la version stable** : la copie complète de la mémoire et sa restauration, les passages entre le firmware d'origine, nicFW950 et Ferrite et l'écriture des parties du fichier .ffw ne sont plus des fonctions d'essai : l'auteur les a essayées sur une vraie RT-950 Pro le 15/12/2026 et toutes ont réussi du premier coup
- **Fenêtre du firmware de la RT-950 Pro** : explication à côté du bouton des parties de Ferrite (il s'active après le choix du fichier .ffw), avertissement sur le firmware de service « Backup & Restore » (ne pas le charger sans besoin, et comment y remédier), avertissements du fichier .ffw mis à jour
- **Firmwares dérivés de Ferrite (par exemple Hiram)** : la radio est reconnue comme « compilation non officielle » et seuls les canaux sont gérés ; les réglages ne sont ni lus ni écrits, car ils peuvent se trouver à d'autres positions. Un fichier .ffw non signé par l'auteur de Ferrite n'est pas chargé
- **Copies de sauvegarde** : nouveau bouton « Exporter une copie de sauvegarde… » dans la fenêtre du câble : il enregistre où tu veux un double d'une copie, relu et comparé ; l'original reste dans son dossier
- **Traductions et licences** : tous les textes de la fenêtre du firmware de la RT-950 Pro sont maintenant traduits dans les 12 langues ; AUTEURS_ET_LICENCES précise ce qui vient des projets nicFW950, Ferrite, Hiram et K5TOOL (faits techniques uniquement, aucun code) et que Ferrite est sous licence PolyForm Noncommercial. Quansheng : une radio dotée d'un chargeur de la série 5 est reconnue et le programme s'arrête avec un message clair

### Notes
- Les fonctions de la RT-950 Pro ont été essayées par l'auteur sur une vraie radio (firmware d'origine V0.30, nicFW950, Ferrite 0.9.12) avec la 4.61.0. Les nouveautés de cette version (firmwares dérivés de Ferrite, exportation des copies, chargeur de la série 5) sont vérifiées sur des radios simulées : Hiram n'a pas été essayé sur une vraie radio.
- Aucun firmware n'est inclus dans le paquet : les fichiers se téléchargent sur les pages de leurs auteurs et restent sous leurs licences.

## IU0VYT Flash 4.61.0

### Nouveautés
- **RT-950 Pro, restauration de la copie complète de la mémoire** : elle réussit à la première tentative. Le contrôle final des blocs se fait maintenant juste après l'écriture : auparavant il venait après une attente pendant laquelle le firmware de service revenait à sa vitesse de départ, et la radio semblait ne pas répondre (fonction des versions d'essai)
- **RT-950 Pro avec Ferrite** : « Identifier » et l'identification automatique reconnaissent la radio ; auparavant il fallait choisir l'onglet à la main et l'avis « un appareil répond mais ne se laisse pas lire » apparaissait
- **« Identifier » avec l'onglet déjà ouvert** : pour la RT-950 Pro avec nicFW950 ou Ferrite et pour les radios avec nicFW un contrôle bref suffit, sans relire toute la mémoire
- **Fenêtre du firmware de la RT-950 Pro** : encadré sur le firmware de service « Backup & Restore » (quand il sert, comment l'utiliser, bouton pour le télécharger), liens vers les pages où télécharger la dernière version du firmware d'origine, de nicFW950, de Ferrite et du firmware de service, bouton « Copier le journal » ; une restauration vaut pour un seul changement de firmware

### Notes
- La restauration de la copie complète et les passages impliquant Ferrite restent des fonctions d'essai. L'auteur les a essayés sur une vraie RT-950 Pro avec la 4.60.0 ; les corrections de cette version sont vérifiées sur des radios simulées qui se comportent comme la vraie.
- Les nouveaux textes de la fenêtre du firmware sont en italien et en anglais.

## IU0VYT Flash 4.60.0

### Nouveautés
- **Radtel RT-950 Pro avec Ferrite 0.9.12** : correction de l'erreur « version de la radio inconnue » qui apparaissait à chaque connexion depuis la fiche Ferrite (canaux, réglages, parties du fichier .ffw)
- **RT-950 Pro, restauration de la copie complète de la mémoire** : elle ne se termine plus par une erreur à la première tentative. Le firmware de service ne confirme pas l'enregistrement final : le programme relit et vérifie maintenant tous les blocs écrits et termine seul (fonction des versions d'essai)
- **RT-950 Pro, changements de firmware dans les versions d'essai** : firmware d'origine, nicFW950 et Ferrite dans tous les sens, avec une procédure guidée pas à pas, de petits boutons « i » qui ouvrent une courte explication et la copie complète de la mémoire vérifiée par le programme avant tout changement impliquant Ferrite. Les versions stables gardent le passage entre firmware d'origine et nicFW950

### Notes
- Les changements impliquant Ferrite et la restauration de la copie complète sont des fonctions d'essai : elles n'apparaissent que dans les versions d'essai et sont vérifiées sur des radios simulées ; les essais sur la radio réelle sont en cours.
- Les nouveaux textes des fonctions d'essai sont en italien et en anglais.

## IU0VYT Flash 4.59.0

### Nouveautés
- **Radtel RT-950 Pro, remplacement guidé du firmware** : dans la fenêtre du firmware, « Remplacer » accompagne maintenant pas à pas entre le firmware d'origine et nicFW950 : quoi faire avant le chargement (enregistrer canaux et réglages, copie complète de la mémoire conseillée, fichier .BTF d'origine sous la main) et quoi faire après ; le chargement ne démarre que lorsque toutes les lignes sont cochées. Le passage à Ferrite reste réservé aux versions de test ; depuis l'onglet Ferrite, le firmware peut seulement être mis à jour, et pour revenir en arrière le programme renvoie à Ferrite Console de l'auteur
- **Listes alternatives de 5 à 10** : dans l'archive des relais, les adresses autres que celle d'IK2ANE que l'on peut enregistrer passent de 5 à 10, dans la fenêtre « Listes alternatives » et dans le menu déroulant de l'adresse ; celles déjà enregistrées restent à leur place
- **Yaesu FT-70DR / FT-70DE alignée sur le CHIRP de décembre 2026** : canaux numériques C4FM, tonalités croisées (DCS en émission seulement, tonalité / DCS, DCS / tonalité), nom du canal réécrit seulement s'il change, banques gérées comme le fait la radio et 13 réglages de plus (51 en tout)

### Notes
- Le remplacement guidé du firmware de la RT-950 Pro suit les indications des auteurs des firmwares, mais n'a pas été essayé sur une vraie radio.
- Yaesu FT-70D : vérifiée par comparaison avec CHIRP et avec une radio simulée, pas sur une vraie radio : d'abord la lecture seule.

## IU0VYT Flash 4.58.0

### Nouveautés
- **Listes alternatives dans l'archive des relais** : dans «Importer des relais dans l'archive», on peut enregistrer jusqu'à 5 adresses autres que celle d'IK2ANE, chacune avec une étiquette facultative (30 caractères) et une position numérotée ; une adresse n'est enregistrée que si elle fonctionne et une position occupée n'est écrasée qu'après confirmation. Les adresses enregistrées apparaissent dans le menu déroulant et dans la fenêtre du nouveau bouton «Listes alternatives»
- **Radtel RT-950 Pro, un firmware par fiche** : les trois fiches (firmware d'origine, nicFW950, Ferrite) ont chacune «Mettre à jour le firmware» : on met à jour le firmware de la fiche ou on le remplace par l'un des deux autres, et le programme vérifie que le fichier choisi est le bon
- **Cinq portatifs et un mobile avec les pilotes de CHIRP** : Boristone BR-3, Weierwei VEV-V8 Plus et VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) et le mobile BridgeCom BCM-220 ; réglages pour BR-3, KG-UV96G et BCM-220
- **Alignement sur le CHIRP de décembre 2026** : Kenwood TM-D750 (bande du canal écrite comme la radio l'attend), Wouxun KG-WV50 (position des canaux) et famille KG-UV8D (canaux effacés comme sur les radios d'usine)

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.
- Yaesu FT-70D : pas encore alignée sur les modifications de décembre du pilote de CHIRP ; elle se comporte comme dans la version 4.57.

## IU0VYT Flash 4.57.0

### Nouveautés
- **Cinq mobiles avec les pilotes de CHIRP** : AnyTone AT-5888UV III (750 canaux), Retevis RA87 (GMRS, deux côtés de 100 canaux), BTECH UV-50X3 (deux côtés de 500 canaux), Yaesu FTM-300DR et FTM-150E (999 canaux, la copie part de la radio)
- **Réglages pour les cinq** : avec les éléments de CHIRP ; les éléments délicats (limites de bande, blocage de la radio, mot de passe à l'allumage) restent exclus

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.

## IU0VYT Flash 4.56.0

### Nouveautés
- **Huit mobiles avec les pilotes de CHIRP** : Luiton LT-725UV, Baojie BJ-218 (aussi Zastone et Hesenate) et BJ-318 (128 canaux par bande), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus et KG-UV920P-A (999 canaux), Retevis RT98 (199 canaux, aussi dans les versions PMR446 et Freenet)
- **Réglages pour sept de ces radios** : toutes sauf la Baojie BJ-318, avec les éléments de CHIRP ; les éléments délicats (limites de bande, blocage de la radio, données d'usine) restent exclus

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.

## IU0VYT Flash 4.55.0

### Nouveautés
- **Huit mobiles avec les pilotes de CHIRP** : TYT TH-7800 et TH-9800 (800 canaux), Kenwood TM-D750 (1000 canaux, D-STAR compris), Yaesu FTM-350 (501 canaux par côté), Alinco DR-735T / DR-735E (1000 canaux), Retevis RA86 (GMRS, 99 canaux), Baojie BJ-9900 (128 canaux par côté) et Zastone ZT-D9000 (512 canaux)
- **Réglages pour dix radios de plus** : TYT TH-7800 et TH-9800, Retevis RA86 et RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 et FTM-350 (indicatif APRS), avec les entrées de CHIRP

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.

## IU0VYT Flash 4.54.0

### Nouveautés
- **Mobiles Yaesu avec les pilotes de CHIRP** : FT-2800M (200 canaux), FT-2900 / FT-1900 (200 canaux ; une seule fiche pour les versions R, E et à émission étendue : le programme retient la version déclarée par la radio à la lecture et l'utilise à l'écriture), FT-8100R (99 canaux VHF et 99 UHF), FT-90R (180 canaux), FTM-3200D et FTM-7250D (199 canaux, partie analogique) ; la copie part de la radio
- **Icom IC-2730A / IC-2730E et Wouxun KG-WV50 avec les pilotes de CHIRP** : canaux du mobile bibande Icom et du portatif Wouxun (noms jusqu'à 12 caractères, également en chinois)
- **Correction** : avec le firmware F4HWN Fusion 5.x (Quansheng UV-K1 et UV-K5 V3), déplacer un canal ne provoque plus d'erreur du programme (défaut présent depuis la 4.15)

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.

## IU0VYT Flash 4.53.0

### Nouveautés
- **Mobiles Icom avec les pilotes de CHIRP** : IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 et ID-5100 : canaux, avec les réglages de l'IC-2300H et les listes d'indicatifs D-STAR des IC-2200H, IC-2820H et ID-800H ; les trois tailles de mémoire de l'ID-5100 (selon le firmware) peuvent être lues
- **Mobiles Yaesu avec les pilotes de CHIRP** : FT-1802M (200 canaux) et FT-1500M (130 canaux) ; la copie part de la radio
- **Identification automatique** : si le port du câble ne s'ouvre pas (pilote du câble manquant, port occupé par un autre programme), la recherche ne redémarre plus sans arrêt : l'état indique que le port ne s'ouvre pas, le journal de diagnostic ne se remplit plus et la recherche reprend toute seule quand le port redevient disponible

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.

## IU0VYT Flash 4.52.0

### Nouveautés
- **Mobiles avec les pilotes de CHIRP** : AnyTone AT-5888UV (aussi Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E et Jetstream JT270M / JT270MH (aussi à deux bancs de 99 canaux), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 et TK-860 / TK-862 / TK-868, Yaesu FT-8800 (bi-bande, 1024 canaux), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86** : mobile GMRS absent de CHIRP : canaux et noms tirés du logiciel du constructeur
- **Mot de passe de programmation depuis la fenêtre du câble** : pour Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo et Baofeng DR-1801UV : l'utilisateur le saisit et le programme l'envoie à la radio comme le fait le logiciel du constructeur ; sur la TD-M11 on peut aussi le voir, le changer et le retirer parmi les réglages
- **Correction** : déplacer un canal sur les TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 et Explorer QRZ-1 ne provoque plus d'erreur du programme (défaut présent depuis la version 4.2)

### Notes
- Aucune des nouvelles radios n'a été essayée sur du matériel réel : d'abord la lecture seule.

## IU0VYT Flash 4.51.0

### Nouveautés
- **Mobiles Kenwood** : TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (canaux et 24 réglages) et TK-7102, TK-8102, TK-7108, TK-8108 (canaux et 8 réglages), avec les pilotes de CHIRP
- **Radtel RT-950 Pro avec Ferrite** : 34 réglages lus et écrits (la radio les contrôle) ; le fichier de mise à jour .ffw s'ouvre depuis la fenêtre du firmware, avec la signature de l'auteur et les empreintes vérifiées
- **Mot de passe de programmation** : sur la Baofeng DM-32UV il n'arrête plus la lecture ni l'écriture ; sur la famille Radioddity GM-30 le programme essaie de poursuivre et ne s'arrête que si c'est la radio qui n'avance pas
- **Uniquement dans les versions d'essai** : pour la RT-950 Pro, restauration de la copie complète de la mémoire et écriture des parties de Ferrite : fonctions expérimentales, pas encore essayées sur une vraie radio

### Notes
- Aucune des nouvelles radios et fonctions n'a été essayée en vrai : d'abord la lecture seule.
- Le fichier .ffw n'a pas encore été ouvert avec un vrai fichier de l'auteur de Ferrite ; les fonctions expérimentales de la RT-950 Pro n'ont leurs textes qu'en anglais.

## IU0VYT Flash 4.50.0

### Nouveautés
- **« Identifier » avec un port qui ne s'ouvre pas** : la recherche s'arrête aussitôt et indique la raison. Auparavant elle passait toutes les tentatives en un instant et se terminait par « Aucune radio reconnue après 175 tentatives (0 s) » (câble sur un hub USB, signalé par un utilisateur). « Arrêter » interrompt maintenant aussi une recherche qui attend le port : auparavant il répondait que l'écriture ne peut pas être interrompue.
- **Textes restés en italien dans les autres langues** : correction du message « Aucune radio reconnue… », qui restait à moitié en italien (signalé par un utilisateur).
- **Baofeng UV-5R5** : elle figure maintenant parmi les modèles de l'onglet « UV-5RX (5RX) », avec lequel un utilisateur l'a lue et écrite.
- **Postes mobiles, 33 nouveaux modèles avec les pilotes de CHIRP (canaux et réglages)** : BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 et GMRS-50V2 ; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 et KT-5000 ; WACCOM MINI-8900 ; Luiton LT-588UV ; Anysecu WP-9900 ; Radioddity DB25-G ; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (aussi les versions VOX), Midland DBR2500 et Yedro YC-M04VUS.
- **Kenwood, 6 nouveaux postes mobiles** : TM-271, TM-281, TM-471, TM-V71, TM-D710 et TM-D710G, programmés un canal à la fois par le port PC (canaux seulement).

### Notes
- Aucun des nouveaux modèles n'a été testé sur une vraie radio : d'abord la lecture seule. Les radios qui se présentent comme un autre modèle de la même famille se choisissent à la main.
- Kenwood TM-V71 / TM-D710 : la lecture des 1000 canaux prend quelques minutes.

## IU0VYT Flash 4.49.0

### Nouveautés
- **Radtel RT-950 Pro avec le firmware nicFW950 (versions 4, 5 et 6)** : l'onglet utilise maintenant les données de ce firmware (position des canaux, niveaux de puissance, largeur automatique, liaison) et a son propre tableau de réglages. Avant, les canaux de ces versions n'étaient pas lus correctement. La RT-880 avec nicFW880 ne change pas.
- **Radtel RT-950 Pro avec le firmware Ferrite** : nouvel onglet, expérimental, pour lire et écrire les canaux (jusqu'à 4000). On le choisit à la main.
- **Radtel RT-950 Pro, copie complète de la mémoire (4 Mio)** : nouveau bouton dans la fenêtre du firmware, à utiliser avec le firmware « Backup & Restore » de l'auteur de nicFW. Il enregistre un fichier .950spi. Lecture seule : la restauration n'existe pas encore.
- **Firmwares de l'auteur de nicFW pour la RT-950 Pro** : nicFW950 6.00.19d, « Backup & Restore », « recovery » et les firmwares de test sont reconnus et décrits.
- **Retevis, 4 nouveaux modèles tirés des programmes du constructeur** : H777D en versions FRS et PMR (16 canaux avec les noms), RT22MAX (14 canaux, 7 réglages et le mot de passe de programmation parmi les réglages), RT7 (16 canaux et 15 réglages).
- **« Identifier » lancé à la main avec l'onglet de la radio déjà ouvert** : le programme ne relit plus toute la mémoire : il fait un contrôle court et signale que la radio est déjà identifiée (vu et testé sur la Bajeton BJ-9000). Nouveau bouton « Oublier les radios déjà reconnues ».
- **Identification automatique** : quand une radio a répondu et que le programme cherche le modèle, l'avis « Radio détectée : recherche du modèle en cours. Veuillez patienter. » apparaît.

### Notes
- Les nouveautés pour la RT-950 Pro (nicFW950, Ferrite, copie complète) n'ont pas été testées sur une vraie radio : d'abord la lecture seule. Le firmware « Backup & Restore » ne doit être utilisé que sur la RT-950 Pro.
- Aucun des 4 modèles Retevis n'a été testé sur une vraie radio : d'abord la lecture seule. Les H777D et RT22MAX se choisissent à la main (« Identifier » ne les distingue pas).

## IU0VYT Flash 4.48.0

### Nouveautés
- **Écriture après la copie de sécurité** : avec « lire d'abord la radio et en enregistrer une copie de sécurité », l'écriture pouvait s'arrêter aussitôt avec « la radio ne répond pas ». Certaines radios redémarrent après chaque connexion, même après une simple lecture (constaté sur les Baofeng UV-5R III et UV-5R5, signalé par deux utilisateurs). Le programme attend maintenant et réessaie jusqu'à ce que la radio soit prête (jusqu'à 45 secondes). La correction vaut pour toutes les radios.
- **Langues de l'interface** : suppression de l'italien qui restait dans les 12 autres langues dans les messages d'erreur, les titres des fenêtres de lecture et d'écriture et la ligne de progression (« Lecture… 90% »).
- **Retevis, 8 nouveaux modèles tirés des programmes du constructeur** : RT17, RT617, RT67, RT667, RB635 et RT618 (canaux et réglages) ; B3S et B63S (canaux et 9 réglages).
- **Mot de passe de programmation** : il n'empêche plus la lecture ni l'écriture sur les Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, la Bajeton DM-5000 et la famille Baofeng BF-T17 / BF-T18 / GT-18 ; le mot de passe reste tel quel.
- **Baofeng UV-5R5** : désormais dans la liste des modèles, sous l'onglet UV-5R.

### Notes
- La correction de l'écriture après la copie de sécurité a été testée avec des radios simulées, pas encore sur une vraie radio.
- Aucun des 8 modèles Retevis n'a été testé sur une vraie radio : d'abord la lecture seule. Les B3S et B63S répondent comme une Baofeng UV-5R : l'onglet doit être choisi à la main.

## IU0VYT Flash 4.47.0

### Nouveautés
- **Retevis, 24 nouveaux modèles tirés des programmes du constructeur** : B3B, B63B, RT22P, RT622P, RB666, RB666P (même mémoire des canaux que la nouvelle version de la H777) ; RB45, RB645, RB47 ; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (famille de la T18) ; RB65, RB66, RB66P (une fréquence et une tonalité par canal). La connexion, la lecture et l'écriture sont réécrites à partir de zéro et contrôlées avec les fichiers de données d'usine des programmes. Les RB66 et RB66P, ainsi que les RB669, RT68H et RT668H, répondent avec le même code : la bonne fiche doit être choisie à la main.
- **Réglages des 24 modèles Retevis** : 241 éléments en tout (squelch, durée maximale d'émission, VOX, balayage, guide vocal, économie de batterie, bip, touches latérales…). Seuls les éléments que le programme du modèle affiche sont proposés ; les valeurs des 24 fichiers d'usine sont toutes des choix admis.
- **Mot de passe de programmation** : sur les 24 modèles Retevis et sur la nouvelle version de la Retevis H777, il n'empêche ni la lecture ni l'écriture, comme dans CHIRP (le programme du constructeur, lui, s'arrête si le mot de passe n'est pas celui saisi par l'utilisateur). C'est un élément des réglages, en clair : on peut le voir, le changer et l'enlever. La longueur et les caractères sont ceux du programme du constructeur : 6 caractères (3 pour RB45, RB645, RB47 et RB66 ; 4 pour RB66P), chiffres et lettres (chiffres uniquement pour RB65 et RB66). Pour B3H, B63H, RB45, RB645, RB66 et RB666, dont le programme n'affiche pas la case du mot de passe, un avertissement le rappelle.
- **Réglages pour des radios qui n'avaient que les canaux** : famille AnyTone (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 et DMR-6X2 PRO : 27 éléments, d'après les descriptions de la mémoire de qdmr et de dmrconfig) ; TYT MD-UV380, MD-UV390, MD-2017 et MD-9600, Retevis RT3S et RT82 (les éléments de la Baofeng DM-1701) ; Radtel RT-880 et RT-950 Pro avec le firmware nicFW880 / nicFW950 (17 éléments, d'après la documentation de l'auteur) ; TID TD-UV68 (les éléments de la TD-H8) ; Radtel RT-890 avec le firmware M7OCM (53 éléments).
- **Versions d'essai** : une copie dont le numéro est plus élevé que celui de la dernière version stable publiée affiche une barre d'avertissement (« Version d'essai (bêta-test)… ») et, elle seule, propose la version d'essai suivante, toujours téléchargée depuis GitHub. Ceux qui utilisent la version stable ne voient pas les versions d'essai.

### Notes
- Aucune des 24 radios Retevis n'a été testée sur du matériel réel, ni pour les canaux ni pour les réglages : d'abord la lecture seule, puis un seul réglage sans risque. Si la radio répond de façon inattendue, la lecture s'arrête avec un message et rien n'est écrit dans la radio.
- Avec un mot de passe de programmation déjà présent, le programme essaie quand même de lire et d'écrire, comme CHIRP : cela n'a pas été testé sur une vraie radio.
- Les RB66 et RB66P, ainsi que les RB669, RT68H et RT668H, répondent avec le même code : la bonne fiche doit être choisie à la main.
