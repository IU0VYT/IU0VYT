# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Page de la version sur GitHub (en anglais), avec le téléchargement : [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 pour Microsoft Windows 10/11

### Nouveautés
- **Radtel RT-950 Pro avec le firmware nicFW950 (versions 4, 5 et 6)** : l'onglet utilise maintenant les données de ce firmware (position des canaux, niveaux de puissance, largeur automatique, liaison) et a son propre tableau de réglages. Avant, les canaux de ces versions n'étaient pas lus correctement. La RT-880 avec nicFW880 ne change pas.
- **Radtel RT-950 Pro avec le firmware Ferrite** : nouvel onglet, expérimental, pour lire et écrire les canaux (jusqu'à 4000). On le choisit à la main.
- **Radtel RT-950 Pro, copie complète de la mémoire (4 Mio)** : nouveau bouton dans la fenêtre du firmware, à utiliser avec le firmware « Backup & Restore » de l'auteur de nicFW. Il enregistre un fichier .950spi. Lecture seule : la restauration n'existe pas encore.
- **Firmwares de l'auteur de nicFW pour la RT-950 Pro** : nicFW950 6.00.19d, « Backup & Restore », « recovery » et les firmwares de test sont reconnus et décrits.
- **Retevis, 4 nouveaux modèles tirés des programmes du constructeur** : H777D en versions FRS et PMR (16 canaux avec les noms), RT22MAX (14 canaux, 7 réglages et le mot de passe de programmation parmi les réglages), RT7 (16 canaux et 15 réglages).
- **« Identifier » lancé à la main avec l'onglet de la radio déjà ouvert** : le programme ne relit plus toute la mémoire : il fait un contrôle court et signale que la radio est déjà identifiée (vu et testé sur la Bajeton BJ-9000). Nouveau bouton « Oublier les radios déjà reconnues ».
- **Identification automatique** : quand une radio a répondu et que le programme cherche le modèle, l'avis « Radio détectée : recherche du modèle en cours. Veuillez patienter. » apparaît.
- Galerie : 710 modèles de 54 marques (660 avec canaux, 606 avec réglages).

### Notes
- Les nouveautés pour la RT-950 Pro (nicFW950, Ferrite, copie complète) n'ont pas été testées sur une vraie radio : d'abord la lecture seule. Le firmware « Backup & Restore » ne doit être utilisé que sur la RT-950 Pro.
- Aucun des 4 modèles Retevis n'a été testé sur une vraie radio : d'abord la lecture seule. Les H777D et RT22MAX se choisissent à la main (« Identifier » ne les distingue pas).
- Programme indépendant, non affilié aux constructeurs des radios.
- Suite complète de tests réussie : partie générale ; 915 comparaisons de structure et 380 lectures / écritures identiques à CHIRP.
