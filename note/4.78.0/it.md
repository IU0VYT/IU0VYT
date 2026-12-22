# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 per Microsoft Windows 10/11

### Novità
- **Radtel RT-950 Pro con BARA, testi della lingua dopo il firmware**: corretto l'errore «il firmware BARA nella radio non usa il file della lingua» che compariva quando i testi partivano da soli subito dopo il caricamento del firmware (per esempio passando da Ferrite a BARA): una riga di errore qualsiasi della radio appena ripartita veniva presa per un firmware troppo vecchio; ora il programma aspetta, riprova e scrive nel registro che cosa ha risposto la radio
- **Radtel RT-950 Pro, origine della copia intera**: il programma ricorda con quale firmware nella radio è stata fatta ogni copia intera (la scheda da cui è stata fatta; per una copia indicata a mano lo chiede) e avvisa, prima di usarla o di ripristinarla, se non è quella fatta con il firmware originale di Radtel
- **Kenwood TM-G707 e TM-V7**: schede nuove per i due veicolari (canali letti e scritti uno per volta con la radio accesa; la TM-V7 ha una scheda per banda), con lo scostamento del ponte scritto nella radio
- Galleria: 831 modelli di 64 marche (781 con canali, 701 con impostazioni).

### Note
- La correzione dei testi di BARA e le due Kenwood sono provate con radio simulate, non ancora su radio vere.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Prove superate: parte generale e prove del firmware; confronti con CHIRP non ripetuti (driver invariati).

---

Questa versione comprende anche le novità delle versioni dalla 4.71.0 alla 4.77.0, che non hanno avuto una release stabile propria. Eccole, dalla più recente.

## IU0VYT Flash 4.77.0

### Novità
- **Radtel RT-950 Pro con BARA, scelta della lingua**: corretto l'errore «404 Not Found» del pulsante «Scegli la lingua…» (l'elenco delle lingue veniva chiesto alla pagina dell'autore con un nome di file sbagliato); il riquadro ora dice che la scelta scarica e installa da sola il firmware e i testi della lingua, e resta la strada a mano con i due file già scaricati
- **Radtel RT-950 Pro, copia intera della memoria**: le procedure di cambio del firmware dicono ora che la copia che serve è quella fatta con il firmware originale di Radtel: dalla scheda originale si fa prima di cambiare firmware, dalle schede degli altri firmware (nicFW950, Ferrite, Hiram, BARA) si indica quella, senza chiederne una nuova
- **Bajeton BJ-8300, finestra del firmware**: dice ora che il firmware si può aggiornare, sostituire del tutto con il firmware non originale TEMPRA e riportare all'originale, con i collegamenti per scaricare i due firmware
- **Icom ID-31A, ID-51, ID-51 Plus e ID-51 Plus2**: fra le impostazioni le liste dei nominativi D-STAR (MYCALL, URCALL, ripetitori), in sola lettura come in CHIRP

### Note
- La scelta della lingua di BARA è stata provata con la pagina vera dell'autore (BARA 2.2.9, italiano: elenco, download e controllo delle impronte) e con una radio simulata, non ancora su una radio vera. Le liste D-STAR sono confrontate con CHIRP.

## IU0VYT Flash 4.76.0

### Novità
- **Radtel RT-950 Pro con BARA, scelta della lingua**: nella finestra del firmware il riquadro nuovo «Lingua di BARA» mostra le lingue pubblicate dall'autore, scarica dalla sua pagina il firmware della lingua scelta e il file dei testi, li controlla con le impronte SHA-256 dell'autore e, dopo l'aggiornamento, fa scrivere alla radio i testi della lingua; si può usare anche un file .ext.bin già scaricato
- **Firmware della RT-950 Pro**: fra i collegamenti «Dove scaricare i firmware» di tutte le schede (originale, nicFW950, Ferrite, Hiram, BARA) c'è ora anche la pagina di BARA
- **Impostazioni**: aggiunte per Kenwood TH-D74, TH-D75 e TM-D750 e per Radioddity DB40-G

### Note
- La scelta della lingua di BARA è verificata con una radio simulata e con i file veri dell'autore (BARA 2.2.7, inglese e italiano), non ancora su una radio vera. Il programma non contiene e non ridistribuisce file di BARA: li scarica, su tua scelta, dalla pagina dell'autore. Le impostazioni nuove sono confrontate con CHIRP.

## IU0VYT Flash 4.75.0

### Novità
- **Radtel RT-950 Pro con il firmware BARA**: scheda nuova «RT-950 Pro (firmware BARA)»: canali da 1 a 960, impostazioni (compresi i nomi delle zone), riconoscimento automatico con «Identifica» e firmware; BARA si aggiorna con il suo file .btf e si scambia con il firmware originale, nicFW950, Ferrite e Hiram con le stesse regole delle altre schede; dalla radio accesa con BARA il programma la porta da solo nel caricatore
- **Archivio ponti**: il pannello laterale di modifica si chiude con il tasto nuovo «✕ Chiudi il pannello», sempre in vista in fondo al pannello, oppure con il tasto Esc; si riapre con un clic su un ponte della lista

### Note
- La scheda BARA è verificata con una radio simulata e con i file veri del firmware (BARA 2.2.7), non ancora su una radio vera: prima la sola lettura. I testi delle lingue diverse dall'inglese di BARA si caricano ancora con il programma BARA App dell'autore.

## IU0VYT Flash 4.74.0

### Novità
- **Bajeton BJ-8300, firmware**: corretto l'aggiornamento che nella 4.73.0 non partiva («la radio non si è presentata in modalità aggiornamento»): con la radio messa a mano in modalità aggiornamento (accesa tenendo premuti insieme i due tasti PTT laterali) il programma ora le invia il comando di avvio, come il programma del costruttore; vale per aggiornare, installare TEMPRA e tornare al firmware originale

### Note
- La correzione è verificata su una radio simulata e con i due file di firmware veri (originale V0.12 e TEMPRA V4.6T), non ancora sulla radio vera.

## IU0VYT Flash 4.73.0

### Novità
- **Bajeton BJ-8300 con TEMPRA, «Identifica»**: la radio con il firmware TEMPRA ora viene riconosciuta da sola, a ogni velocità del cavo (460800, 115200, 57600 baud), e si apre la sua scheda; con la scheda del firmware originale una radio con TEMPRA non si legge più per sbaglio: il programma indica la scheda giusta
- **Bajeton BJ-8300, firmware**: la radio entra in modalità aggiornamento solo a mano (accesa tenendo premuti insieme i due tasti PTT laterali): la finestra ora guida solo questa procedura, per aggiornare, installare TEMPRA e tornare al firmware originale
- **TEMPRA**: fra le impostazioni anche nominativo, destinatario e ultimo messaggio di APRS, ultimo messaggio Morse, canale di C e VFO di C
- **Quansheng UV-K1 / UV-K5 V3 con il firmware deltafw**: scheda nuova: canali, impostazioni di base, riconoscimento automatico e caricamento del file .bin di deltafw; si torna all'originale o a un altro firmware come dalle altre schede
- **Archivio ponti**: la colonna «Locatore» resta visibile ma non si modifica più nella riga: il locatore si corregge nel pannello a lato del ponte

### Note
- Le novità sono verificate su radio simulate (TEMPRA anche con il modulo del suo autore per CHIRP, deltafw sui sorgenti del firmware), non ancora su radio vere: prima la sola lettura.

## IU0VYT Flash 4.72.0

### Novità
- **Archivio ponti**: colonna nuova «Locatore» nella tabella dell'archivio e nella finestra «Importa ponti nell'archivio»; il locatore si corregge a mano con un doppio clic, anche prima di importare
- **Bajeton BJ-8300 con il firmware TEMPRA**: scheda nuova per il firmware non originale di tempraturbo (dalla V3.8T alla V4.6T): canali, 16 banchi (colonna «Banchi»: un canale può stare in più banchi), nomi dei banchi e impostazioni; aggiornamento di TEMPRA e ritorno al firmware originale con i file .anc
- **Una scheda per ogni firmware non originale**: Quansheng UV-K5 / UV-K6 / UV-5R Plus con F4HWN, con egzumer e con IJV V3, UV-K1 / UV-K5 V3 con F4HWN Fusion e con IJV V4, V5, V6, TIDRADIO TD-H8 con la modifica di nicsure: ogni scheda gestisce canali, impostazioni e firmware del suo firmware
- **Kenwood TM-D710 e TM-D710G in «modo clone»**: impostazioni della radio (66 voci)

### Note
- La scheda TEMPRA è verificata su una radio simulata e con il modulo del suo autore per CHIRP (stessi byte via cavo), non ancora su una radio vera: prima la sola lettura.

## IU0VYT Flash 4.71.0

### Novità
- **Radtel RT-950 Pro con Ferrite e con Hiram, «Local zone»**: colonna nuova «Locatore» nella tabella dei canali: la posizione del ponte (locatore oppure latitudine e longitudine) si legge e si scrive via cavo, ed è il dato da cui la radio ricava la zona dei ponti vicini; i ponti inoltrati dall'Archivio ponti portano con sé il locatore della lista (per esempio la colonna «QRA (L)oc» della lista di IK2ANE)
- **Impostazioni di Ferrite e Hiram**: voce nuova «Posizione fissa» (locatore o coordinate), che la radio usa quando manca il GPS; la voce della «Local zone» (Spenta, 10, 20, 30, 50, 80 km) ora porta questo nome
- **OpenGD77**: la stessa colonna «Locatore» per la posizione del ponte che il firmware tiene in ogni canale

### Note
- La posizione dei canali è verificata su radio simulate e non è ancora stata provata su una radio vera: prima la sola lettura.
