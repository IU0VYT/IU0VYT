# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Pagina della release su GitHub (in inglese), con il download: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 per Microsoft Windows 10/11

### Novità
- **Ferrite e Hiram: modulo SSB dai file veri di Radtel**: corretto «Installa il modulo SSB…», che con tutti i file .BTF originali (V0.27, V0.29, V0.30) rispondeva «in questo file non c'è il modulo SSB»: i file di Radtel finiscono con un blocco corto e il programma li scartava prima di cercare. Ora il modulo viene trovato; un file che non è della RT-950 Pro ha un messaggio suo. Stessa correzione nel ritorno al firmware originale da Ferrite e da Hiram
- Galleria: 816 modelli di 64 marche (766 con canali, 680 con impostazioni).

### Note
- Provato su una RT-950 Pro vera, con esito positivo: con Hiram l'installazione del modulo SSB, le zone e il ritorno al firmware originale V0.30; con Ferrite l'installazione del modulo SSB.
- Programma indipendente, non affiliato ai costruttori delle radio.
- Suite completa superata: parte generale; 1225 confronti di struttura e 507 letture / scritture identiche a CHIRP.

---

Questa versione comprende anche le novità delle versioni dalla 4.47.0 alla 4.66.0, che non hanno avuto una release stabile propria. Eccole, dalla più recente.

## IU0VYT Flash 4.66.0

### Novità
- **Ferrite e Hiram: le zone**: colonna «Zona» nella tabella dei canali, finestra «Nomi delle zone» che aggiunge, rinomina e toglie le zone, pulsante «Assegna alla zona…» per più canali insieme; le zone si leggono e si scrivono con i canali. Corregge il canale scritto dal programma che sul display della radio non compariva finché non gli si dava una zona (provato sulla RT-950 Pro con Hiram)
- **Ferrite e Hiram: modulo SSB**: pulsante «Installa il modulo SSB…» nella finestra del firmware: il programma lo prende dal tuo file .BTF originale di Radtel e lo consegna alla radio accesa, che lo controlla e lo conserva; senza il modulo la radio riceve solo in AM e FM
- **Finestra del firmware della RT-950 Pro**: con Hiram pulsanti, avvisi e parola di conferma nominano Hiram e non Ferrite; pulsante nuovo per salvare la copia intera della memoria anche in un'altra cartella

### Note
- Zone e modulo SSB non sono ancora stati provati su una radio vera: prima leggi la radio e conserva la copia.

## IU0VYT Flash 4.65.0

### Novità
- **Radtel RT-950 Pro con il firmware Hiram**: scheda nuova «RT-950 Pro (firmware Hiram)», riconosciuta in automatico, con canali, impostazioni e gestione del firmware (aggiornamento, ricarica, sostituzione). I quattro firmware della radio (originale di Radtel, nicFW950, Ferrite, Hiram) si scambiano fra loro in ogni verso con la stessa procedura guidata; dalla scheda di un altro firmware la radio non viene né letta né scritta
- **Ferrite e Hiram: più impostazioni**: 45 voci nuove, divise in gruppi: nominativo, scheda del proprietario, schermo, scansione, posizione e GPS, APRS, DTMF, ricevitore HF

### Note
- Hiram non è stato provato su una radio vera: prima la sola lettura; per cambiare firmware fai prima la copia intera della memoria e segui la procedura guidata.

## IU0VYT Flash 4.64.0

### Novità
- **Tre radio nuove con i driver di CHIRP**: veicolare bibanda Yaesu FT-8000R (50 + 50 canali), veicolare bibanda Retevis MA1 (999 canali) e ripetitore GMRS Retevis RT97S (16 canali), con canali e impostazioni
- **Controllo degli aggiornamenti**: la casella «Controlla gli aggiornamenti a ogni avvio» della scheda «Info» ora si ricorda anche dopo la chiusura del programma; prima la scelta andava persa a ogni riavvio
- **Privacy**: tolto da un commento del codice l'indirizzo e-mail di un autore di CHIRP (resta il nome)

### Note
- Radio nuove verificate su radio simulate e confrontate byte per byte con CHIRP; nessuna è stata provata su una radio vera: prima la sola lettura.

## IU0VYT Flash 4.63.0

### Novità
- **RT-950 Pro, nuova scelta «Ricarica»**: nella finestra del firmware, accanto ad «Aggiorna» e «Sostituisci», «Ricarica» rimette il firmware della scheda (originale, nicFW950 o Ferrite), anche nella stessa versione: è il modo per uscire dal firmware di servizio «Backup & Restore» caricato per errore o per rimediare a un caricamento non riuscito
- **Finestre del firmware più semplici**: spiegazioni e didascalie accorciate, note tecniche e frasi ripetute tolte, riquadri del firmware di servizio e dei collegamenti richiudibili
- **Hiram e firmware derivati da Ferrite**: oltre ai canali si gestiscono le impostazioni in comune con Ferrite; il file .ffw senza firma (hiram-tx.ffw) si carica dalla scheda Ferrite, con un avviso e con gli stessi controlli su impronte e zone della memoria
- **Quansheng UV-K5 con il caricatore della serie 5**: aggiornamento del firmware con il trasferimento cifrato, secondo il protocollo pubblicato dal programma libero K5TOOL (GNU GPL v3)
- **Privacy**: nota nella scheda «Info» e file PRIVACY.md: il programma non raccoglie dati; il controllo degli aggiornamenti all'avvio si può spegnere; tolti dai commenti del codice i nominativi di chi ha segnalato difetti

### Note
- Novità verificate su radio simulate. Il file vero di Hiram è stato controllato dal programma, ma Hiram e il caricatore della serie 5 non sono stati provati su una radio vera: prima la sola lettura.
- Nessun firmware è incluso nel pacchetto: i file si scaricano dalle pagine dei loro autori e restano sotto le loro licenze.

## IU0VYT Flash 4.62.0

### Novità
- **RT-950 Pro, tutti i firmware anche nella versione stabile**: copia intera della memoria e ripristino, passaggi fra firmware originale, nicFW950 e Ferrite e scrittura delle parti del file .ffw non sono più funzioni di prova: l'autore le ha provate dal vero su una RT-950 Pro il 15/12/2026 e sono riuscite tutte al primo tentativo
- **Finestra del firmware della RT-950 Pro**: spiegazione accanto al pulsante delle parti di Ferrite (si abilita dopo aver scelto il file .ffw), avviso sul firmware di servizio «Backup & Restore» (non caricarlo se non serve, e come rimediare), avvisi del file .ffw aggiornati
- **Firmware derivati da Ferrite (per esempio Hiram)**: la radio viene riconosciuta come «compilazione non ufficiale» e si gestiscono solo i canali; le impostazioni non si leggono e non si scrivono, perché possono stare in posizioni diverse. Un file .ffw non firmato dall'autore di Ferrite non si carica
- **Copie di sicurezza**: nuovo pulsante «Esporta una copia di sicurezza…» nella finestra del cavo: salva dove vuoi un duplicato di una copia, riletto e confrontato; l'originale resta nella sua cartella
- **Traduzioni e licenze**: tutti i testi della finestra del firmware della RT-950 Pro sono ora tradotti nelle 12 lingue; AUTORI_E_LICENZE dice con precisione che cosa viene dai progetti nicFW950, Ferrite, Hiram e K5TOOL (solo fatti tecnici, nessun codice) e che Ferrite ha licenza PolyForm Noncommercial. Quansheng: una radio con il caricatore della serie 5 viene riconosciuta e il programma si ferma con un messaggio chiaro

### Note
- Le funzioni della RT-950 Pro sono state provate dall'autore su una radio vera (firmware originale V0.30, nicFW950, Ferrite 0.9.12) con la 4.61.0. Le novità di questa versione (firmware derivati da Ferrite, esportazione delle copie, caricatore della serie 5) sono verificate su radio simulate: Hiram non è stato provato su una radio vera.
- Nessun firmware è incluso nel pacchetto: i file si scaricano dalle pagine dei loro autori e restano sotto le loro licenze.

## IU0VYT Flash 4.61.0

### Novità
- **RT-950 Pro, ripristino della copia intera della memoria**: riesce al primo tentativo. Il controllo finale dei blocchi ora si fa subito dopo la scrittura: prima veniva dopo un'attesa in cui il firmware di servizio tornava alla velocità di partenza, e la radio sembrava non rispondere (funzione delle versioni di prova)
- **RT-950 Pro con Ferrite**: «Identifica» e l'identificazione automatica riconoscono la radio; prima la scheda andava scelta a mano e compariva l'avviso «un dispositivo risponde ma non si lascia leggere»
- **«Identifica» con la scheda già aperta**: per la RT-950 Pro con nicFW950 o con Ferrite e per le radio con nicFW basta un controllo breve, senza rileggere tutta la memoria
- **Finestra del firmware della RT-950 Pro**: riquadro sul firmware di servizio «Backup & Restore» (quando serve, come si usa, pulsante per scaricarlo), collegamenti alle pagine da cui scaricare l'ultima versione del firmware originale, di nicFW950, di Ferrite e del firmware di servizio, pulsante «Copia il registro»; un ripristino vale per un solo cambio di firmware

### Note
- Ripristino della copia intera e passaggi che coinvolgono Ferrite restano funzioni di prova. Sono stati provati dall'autore su una RT-950 Pro vera con la 4.60.0; le correzioni di questa versione sono verificate su radio simulate che si comportano come quella vera.
- I testi nuovi della finestra del firmware sono in italiano e in inglese.

## IU0VYT Flash 4.60.0

### Novità
- **Radtel RT-950 Pro con Ferrite 0.9.12**: corretto l'errore «versione della radio sconosciuta» che compariva a ogni collegamento dalla scheda Ferrite (canali, impostazioni, parti del file .ffw)
- **RT-950 Pro, ripristino della copia intera della memoria**: non finisce più con un errore al primo tentativo. Il firmware di servizio non conferma il salvataggio finale: ora il programma rilegge e controlla tutti i blocchi scritti e conclude da solo (funzione delle versioni di prova)
- **RT-950 Pro, passaggi di firmware nelle versioni di prova**: firmware originale, nicFW950 e Ferrite in tutti i versi, con procedura guidata passo passo, piccoli tasti «i» che aprono una breve spiegazione e la copia intera della memoria controllata dal programma prima di ogni passaggio che coinvolge Ferrite. Nelle versioni stabili resta il passaggio fra originale e nicFW950

### Note
- I passaggi che coinvolgono Ferrite e il ripristino della copia intera sono funzioni di prova: compaiono solo nelle versioni di prova e sono verificati su radio simulate; le prove sulla radio vera sono in corso.
- I testi nuovi delle funzioni di prova sono in italiano e in inglese.

## IU0VYT Flash 4.59.0

### Novità
- **Radtel RT-950 Pro, sostituzione del firmware guidata**: nella finestra del firmware, «Sostituisci» ora accompagna passo passo fra firmware originale e nicFW950: che cosa fare prima del caricamento (salvare canali e impostazioni, copia intera della memoria consigliata, file .BTF originale a portata di mano) e che cosa fare dopo; l'avvio parte solo con tutte le righe spuntate. Il passaggio a Ferrite resta nelle sole versioni di prova; dalla scheda Ferrite il firmware si può solo aggiornare, e per tornare indietro si rimanda al programma Ferrite Console dell'autore
- **Elenchi Alternativi da 5 a 10**: nell'archivio dei ponti gli indirizzi alternativi a quello di IK2ANE che si possono salvare passano da 5 a 10, nella finestra «Elenchi Alternativi» e nel menù a discesa dell'indirizzo; quelli già salvati restano al loro posto
- **Yaesu FT-70DR / FT-70DE allineata al CHIRP di dicembre 2026**: canali digitali C4FM, toni incrociati (DCS solo in trasmissione, subtono / DCS, DCS / subtono), nome del canale riscritto solo se cambia, banchi gestiti come fa la radio e 13 impostazioni in più (51 in tutto)

### Note
- La sostituzione guidata del firmware della RT-950 Pro segue le indicazioni degli autori dei firmware, ma non è stata provata su una radio vera.
- Yaesu FT-70D: verificata con il confronto con CHIRP e con una radio simulata, non su una radio vera: prima la sola lettura.

## IU0VYT Flash 4.58.0

### Novità
- **Elenchi alternativi nell'archivio dei ponti**: in «Importa ponti nell'archivio» si possono salvare fino a 5 indirizzi diversi da quello di IK2ANE, ognuno con un'etichetta facoltativa (30 caratteri) e una posizione numerata; un indirizzo si salva solo se funziona e una posizione occupata si sovrascrive solo dopo la conferma. Gli indirizzi salvati compaiono nel menù a discesa e nella finestra del nuovo tasto «Elenchi Alternativi»
- **Radtel RT-950 Pro, un firmware per scheda**: le tre schede (firmware originale, nicFW950, Ferrite) hanno ognuna «Aggiorna il firmware»: si aggiorna il firmware della scheda oppure lo si sostituisce con uno degli altri due, e il programma controlla che il file scelto sia quello giusto
- **Cinque palmari e un veicolare con i driver di CHIRP**: Boristone BR-3, Weierwei VEV-V8 Plus e VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) e il veicolare BridgeCom BCM-220; impostazioni per BR-3, KG-UV96G e BCM-220
- **Allineamento al CHIRP di dicembre 2026**: Kenwood TM-D750 (banda del canale scritta come la vuole la radio), Wouxun KG-WV50 (posizione dei canali) e famiglia KG-UV8D (canali cancellati come nelle radio di fabbrica)

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.
- Yaesu FT-70D: non ancora allineata alle modifiche di dicembre del driver di CHIRP; si comporta come nella versione 4.57.

## IU0VYT Flash 4.57.0

### Novità
- **Cinque veicolari con i driver di CHIRP**: AnyTone AT-5888UV III (750 canali), Retevis RA87 (GMRS, due lati da 100 canali), BTECH UV-50X3 (due lati da 500 canali), Yaesu FTM-300DR e FTM-150E (999 canali, la copia parte dalla radio)
- **Impostazioni per tutte e cinque**: con le voci di CHIRP; restano fuori le voci delicate (limiti di banda, blocco della radio, password di accensione)

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.

## IU0VYT Flash 4.56.0

### Novità
- **Otto veicolari con i driver di CHIRP**: Luiton LT-725UV, Baojie BJ-218 (anche Zastone e Hesenate) e BJ-318 (128 canali per banda), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus e KG-UV920P-A (999 canali), Retevis RT98 (199 canali, anche nelle versioni PMR446 e Freenet)
- **Impostazioni per sette di queste radio**: tutte tranne la Baojie BJ-318, con le voci di CHIRP; restano fuori le voci delicate (limiti di banda, blocco della radio, dati di fabbrica)

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.

## IU0VYT Flash 4.55.0

### Novità
- **Otto veicolari con i driver di CHIRP**: TYT TH-7800 e TH-9800 (800 canali), Kenwood TM-D750 (1000 canali, anche D-STAR), Yaesu FTM-350 (501 canali per lato), Alinco DR-735T / DR-735E (1000 canali), Retevis RA86 (GMRS, 99 canali), Baojie BJ-9900 (128 canali per lato) e Zastone ZT-D9000 (512 canali)
- **Impostazioni per altre dieci radio**: TYT TH-7800 e TH-9800, Retevis RA86 e RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 e FTM-350 (nominativo APRS), con le voci di CHIRP

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.

## IU0VYT Flash 4.54.0

### Novità
- **Veicolari Yaesu con i driver di CHIRP**: FT-2800M (200 canali), FT-2900 / FT-1900 (200 canali; una sola scheda per le versioni R, E e con la trasmissione estesa: il programma ricorda la versione dichiarata dalla radio in lettura e la usa in scrittura), FT-8100R (99 canali VHF e 99 UHF), FT-90R (180 canali), FTM-3200D e FTM-7250D (199 canali, parte analogica); la copia parte dalla radio
- **Icom IC-2730A / IC-2730E e Wouxun KG-WV50 con i driver di CHIRP**: canali della veicolare bibanda Icom e del palmare Wouxun (nomi fino a 12 caratteri, anche in cinese)
- **Correzione**: con il firmware F4HWN Fusion 5.x (Quansheng UV-K1 e UV-K5 V3) spostare un canale non causa più un errore del programma (difetto presente dalla 4.15)

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.

## IU0VYT Flash 4.53.0

### Novità
- **Veicolari Icom con i driver di CHIRP**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 e ID-5100: canali, con le impostazioni della IC-2300H e gli elenchi dei nominativi D-STAR di IC-2200H, IC-2820H e ID-800H; della ID-5100 si leggono tutte e tre le dimensioni della memoria (secondo il firmware)
- **Veicolari Yaesu con i driver di CHIRP**: FT-1802M (200 canali) e FT-1500M (130 canali); la copia parte dalla radio
- **Identificazione automatica**: se la porta del cavo non si apre (driver del cavo mancante, porta occupata da un altro programma) la ricerca non riparte più di continuo: lo stato dice che la porta non si apre, il registro della diagnosi non si riempie più e la ricerca riprende da sola quando la porta torna disponibile

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.

## IU0VYT Flash 4.52.0

### Novità
- **Veicolari con i driver di CHIRP**: AnyTone AT-5888UV (anche Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E e Jetstream JT270M / JT270MH (anche a due banchi da 99 canali), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 e TK-860 / TK-862 / TK-868, Yaesu FT-8800 (bibanda, 1024 canali), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86**: veicolare GMRS non presente in CHIRP: canali e nomi ricavati dal programma del costruttore
- **Password di programmazione dalla finestra del cavo**: per Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo e Baofeng DR-1801UV: la scrive l'utente e il programma la manda alla radio come fa il programma del costruttore; sulla TD-M11 si vede, si cambia e si toglie anche fra le impostazioni
- **Correzione**: spostare un canale sulle TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 ed Explorer QRZ-1 non provoca più un errore del programma (difetto presente dalla versione 4.2)

### Note
- Nessuna delle radio nuove è stata provata dal vero: prima la sola lettura.

## IU0VYT Flash 4.51.0

### Novità
- **Veicolari Kenwood**: TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (canali e 24 impostazioni) e TK-7102, TK-8102, TK-7108, TK-8108 (canali e 8 impostazioni), con i driver di CHIRP
- **Radtel RT-950 Pro con Ferrite**: 34 impostazioni lette e scritte (le controlla la radio); il file di aggiornamento .ffw si apre dalla finestra del firmware, con la firma dell'autore e le impronte controllate
- **Password di programmazione**: sulla Baofeng DM-32UV non ferma più la lettura né la scrittura; sulla famiglia Radioddity GM-30 il programma prova a proseguire e si ferma solo se è la radio a non andare avanti
- **Solo nelle versioni di prova**: per la RT-950 Pro, ripristino della copia intera della memoria e scrittura delle parti di Ferrite: funzioni sperimentali, non ancora provate su una radio vera

### Note
- Nessuna delle radio e delle funzioni nuove è stata provata dal vero: prima la sola lettura.
- Il file .ffw non è stato ancora aperto con un file vero dell'autore di Ferrite; le funzioni sperimentali della RT-950 Pro hanno i testi tradotti solo in inglese.

## IU0VYT Flash 4.50.0

### Novità
- **«Identifica» con una porta che non si apre**: la ricerca si ferma subito e dice il motivo. Prima passava tutti i tentativi in un istante e finiva con «Nessuna radio riconosciuta dopo 175 tentativi (0 s)» (cavo collegato a un hub USB, segnalato da un utente). «Interrompi» ora ferma anche una ricerca che sta aspettando la porta: prima rispondeva che la scrittura non si può interrompere.
- **Testi rimasti in italiano nelle altre lingue**: corretto il messaggio «Nessuna radio riconosciuta…», che in inglese e nelle altre lingue restava per metà in italiano (segnalato da un utente).
- **Baofeng UV-5R5**: ora è fra i modelli della scheda «UV-5RX (5RX)», con cui un utente l'ha letta e scritta.
- **Veicolari, 33 modelli nuovi con i driver di CHIRP (canali e impostazioni)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 e GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 e KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (anche nelle versioni con il VOX), Midland DBR2500 e Yedro YC-M04VUS.
- **Kenwood, 6 veicolari nuove**: TM-271, TM-281, TM-471, TM-V71, TM-D710 e TM-D710G, programmate un canale per volta dalla porta del PC (solo canali).

### Note
- Nessuno dei modelli nuovi è stato provato su una radio vera: prima la sola lettura. Le radio che si presentano come un altro modello della stessa famiglia si scelgono a mano.
- Kenwood TM-V71 / TM-D710: la lettura dei 1000 canali richiede alcuni minuti.

## IU0VYT Flash 4.49.0

### Novità
- **Radtel RT-950 Pro con il firmware nicFW950 (versioni 4, 5 e 6)**: la scheda ora usa i dati di questo firmware (posizione dei canali, livelli di potenza, larghezza automatica, collegamento) e ha la sua tabella delle impostazioni. Prima i canali di queste versioni non venivano letti nel modo giusto. La RT-880 con nicFW880 non cambia.
- **Radtel RT-950 Pro con il firmware Ferrite**: scheda nuova, sperimentale, per leggere e scrivere i canali (fino a 4000). Si sceglie a mano.
- **Radtel RT-950 Pro, copia intera della memoria (4 MiB)**: pulsante nuovo nella finestra del firmware, da usare con il firmware «Backup & Restore» dell'autore di nicFW. Salva un file .950spi. È sola lettura: il ripristino non c'è ancora.
- **Firmware dell'autore di nicFW per la RT-950 Pro**: riconosciuti e descritti nicFW950 6.00.19d, «Backup & Restore», «recovery» e i firmware di prova.
- **Retevis, 4 modelli nuovi ricavati dai programmi del costruttore**: H777D nelle versioni FRS e PMR (16 canali con i nomi), RT22MAX (14 canali, 7 impostazioni e la password di programmazione fra le impostazioni), RT7 (16 canali e 15 impostazioni).
- **«Identifica» premuto a mano con la scheda della radio già aperta**: non rilegge più tutta la memoria, fa un controllo breve e avvisa che la radio è già identificata (visto e provato sulla Bajeton BJ-9000). Pulsante nuovo «Dimentica le radio già riconosciute».
- **Identificazione automatica**: quando una radio ha risposto e il programma sta cercando il modello compare l'avviso «Radio rilevata: ricerca del modello in corso. Attendere prego.».

### Note
- Le novità per la RT-950 Pro (nicFW950, Ferrite, copia intera) non sono state provate su una radio vera: prima la sola lettura. Il firmware «Backup & Restore» va usato solo sulla RT-950 Pro.
- Nessuno dei 4 modelli Retevis è stato provato su una radio vera: prima la sola lettura. H777D e RT22MAX si scelgono a mano («Identifica» non le distingue).

## IU0VYT Flash 4.48.0

### Novità
- **Scrittura dopo la copia di sicurezza**: con «prima leggi la radio e salva una copia di sicurezza» la scrittura poteva finire subito con «la radio non risponde». Alcune radio si riavviano dopo ogni collegamento, anche dopo la sola lettura (visto su Baofeng UV-5R III e UV-5R5, segnalato da due utenti). Ora il programma aspetta e riprova finché la radio è di nuovo pronta (fino a 45 secondi). La correzione vale per tutte le radio.
- **Lingue dell'interfaccia**: tolto l'italiano che restava nelle altre 12 lingue nei messaggi di errore, nei titoli delle finestre di lettura e scrittura e nell'avanzamento («Lettura… 90%»).
- **Retevis, 8 modelli nuovi ricavati dai programmi del costruttore**: RT17, RT617, RT67, RT667, RB635 e RT618 (canali e impostazioni); B3S e B63S (canali e 9 impostazioni).
- **Password di programmazione**: non ferma più la lettura né la scrittura su Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 e sulla famiglia Baofeng BF-T17 / BF-T18 / GT-18; la password resta com'è.
- **Baofeng UV-5R5**: ora è nell'elenco dei modelli, nella scheda UV-5R.

### Note
- La correzione della scrittura dopo la copia di sicurezza è provata con radio simulate, non ancora su una radio vera.
- Nessuno degli 8 modelli Retevis è stato provato su una radio vera: prima la sola lettura. B3S e B63S rispondono come una Baofeng UV-5R: la scheda va scelta a mano.

## IU0VYT Flash 4.47.0

### Novità
- **Retevis, 24 modelli nuovi ricavati dai programmi del costruttore**: B3B, B63B, RT22P, RT622P, RB666, RB666P (stessa memoria dei canali della H777 nuova versione); RB45, RB645, RB47; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (famiglia della T18); RB65, RB66, RB66P (una frequenza e un tono per canale). Collegamento, lettura e scrittura sono riscritti da zero e controllati con i file dati di fabbrica dei programmi. RB66 e RB66P, e RB669, RT68H e RT668H, rispondono con la stessa sigla: la scheda giusta va scelta a mano.
- **Impostazioni dei 24 modelli Retevis**: 241 voci in tutto (squelch, tempo massimo di trasmissione, VOX, scansione, guida vocale, risparmio della batteria, bip, tasti laterali…). Si offrono solo le voci che il programma del modello mostra; i valori dei 24 file di fabbrica sono tutti scelte ammesse.
- **Password di programmazione**: nei 24 modelli Retevis e nella Retevis H777 nuova versione non ferma la lettura né la scrittura, come in CHIRP (il programma del costruttore invece si ferma, se la password non è quella scritta dall'utente). È una voce delle impostazioni, in chiaro: si vede, si cambia e si toglie. Lunghezza e caratteri sono quelli del programma del costruttore: 6 caratteri (3 per RB45, RB645, RB47 e RB66; 4 per RB66P), cifre e lettere (solo cifre per RB65 e RB66). Per B3H, B63H, RB45, RB645, RB66 e RB666, il cui programma non mostra la casella della password, un avviso lo ricorda.
- **Impostazioni per radio che avevano solo i canali**: famiglia AnyTone (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 e DMR-6X2 PRO: 27 voci, dalle descrizioni della memoria di qdmr e dmrconfig); TYT MD-UV380, MD-UV390, MD-2017 e MD-9600, Retevis RT3S e RT82 (le voci della Baofeng DM-1701); Radtel RT-880 e RT-950 Pro con il firmware nicFW880 / nicFW950 (17 voci, dalla documentazione dell'autore); TID TD-UV68 (le voci della TD-H8); Radtel RT-890 con il firmware M7OCM (53 voci).
- **Versioni di prova**: una copia con un numero più alto dell'ultima versione stabile pubblicata mostra una barra di avviso («Versione di prova (beta testing)…») e, solo lei, propone la versione di prova successiva, scaricata sempre da GitHub. Chi usa la versione stabile non vede le versioni di prova.

### Note
- Nessuna delle 24 radio Retevis è stata provata su una radio vera, né per i canali né per le impostazioni: prima la sola lettura, poi una sola impostazione innocua. Se la radio risponde in un modo inatteso la lettura si ferma con un messaggio e nella radio non viene scritto niente.
- Con una password di programmazione già presente il programma prova comunque a leggere e a scrivere, come CHIRP: su una radio vera non è stato provato.
- RB66 e RB66P, e RB669, RT68H e RT668H, rispondono con la stessa sigla: la scheda giusta va scelta a mano.
