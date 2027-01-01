# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub><b>Italiano</b></sub></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 per Microsoft Windows 10/11

### Novità
- **Retevis RT80: radio nuova, in sola lettura**: si leggono frequenze, toni e nomi dei canali, da salvare o copiare verso un'altra radio; la scrittura resta spenta. Protocollo ricavato dal programma del costruttore.
- **Canali DMR: codice colore, slot e contatto per tutte le famiglie**: le tre colonne arrivano anche su Baofeng RD-5R, DM-1801, DR-1801UV e DM-32UV, OpenGD77 e OpenUV380, famiglia AnyTone e BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 e P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. Un contatto che manca nella radio viene aggiunto.
- **Colonna nuova «Gruppi RX»**: i gruppi che un canale DMR ascolta, scritti come numeri separati da virgole, per le radio TYT e gemelle (MD-UV380, MD-380 e le altre), Baofeng RD-5R e DM-1801, Retevis HD1 e HD2; liste e contatti che mancano vengono aggiunti. Il menu «Ordina» ordina anche per gruppi.
- **Retevis RT73 e Radioddity DB25-D**: contatto dei canali DMR e somme di controllo in lettura e in scrittura, verificati su memorie di radio vere.
- **Retevis HD1 e HD2**: fra le impostazioni anche gli altri ID DMR; sulla HD1 la scrittura aspetta 10 secondi dopo il riavvio della radio.
- **Esportazione in tabella e DR-1801UV**: i file Excel e CSV hanno anche le colonne DMR; sulla DR-1801UV un canale DMR nuovo nasce con lo slot 1.
- Galleria: 902 modelli di 64 marche (851 con canali, 771 con impostazioni).

### Note
- Le colonne nuove e la RT80 non sono ancora provate su radio vere: prima la sola lettura; dopo la prima scrittura controlla sulla radio canali, contatti e liste.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: suite completa, con i confronti byte per byte con CHIRP.
