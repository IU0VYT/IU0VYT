'use strict';
// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Aggiornamento del firmware (Bajeton BJ-8300/7800/7700 .anc e BJ-9000 .Firmware, Baofeng UV-5RM/5RH .BF,
// 5RH Pro .dat, UV-25 Plus .kdhx, UV-9G .kdh): scelta del firmware (file del PC
// o Internet, anche dentro archivi .zip/.rar), identificazione della radio,
// conferme e avanzamento.

// 4.12: testo semplice di un pezzo di HTML del programma (per i messaggi di conferma),
// letto dal browser invece che togliendo i tag con un'espressione regolare
function htmlText(h) {
  const t = document.createElement('template');
  t.innerHTML = h;
  return t.content.textContent;
}

const Firmware = {
  async choose(choices) {
    return new Promise(res => {
      const m = openModal(`<div class="dialog mid"><header>Più firmware trovati</header><div class="body">
        <p>Negli archivi ci sono più file firmware. Scegli quello da usare:</p>
        <div class="radiolist">${choices.map((c, i) => `<label><input type="radio" name="fwc" value="${i}" ${i === 0 ? 'checked' : ''}>
          <b>${esc(c.name)}</b> <span class="note">${esc(fmtSize(c.size))} — ${esc(c.where)}</span></label>`).join('')}</div>
        </div><footer><button class="btn" data-no>Annulla</button><button class="btn primary" data-ok>Usa questo firmware</button></footer></div>`,
        { onEsc: () => { m.close(); res(null); } });
      $('[data-no]', m.el).onclick = () => { m.close(); res(null); };
      $('[data-ok]', m.el).onclick = () => { const v = +$('input[name=fwc]:checked', m.el).value; m.close(); res(v); };
    });
  },

  // carica il firmware: { source: 'file' | 'url', url }
  async load(req) {
    let r = await api('fw/load', req, { busyText: req.source === 'url' ? 'Scaricamento del firmware…' : 'Lettura del file…' });
    if (r.state === 'choose') {
      const i = await this.choose(r.choices);
      if (i == null) return null;
      r = await api('fw/pick', { index: i }, { busyText: 'Controllo del firmware…' });
    }
    return r.state === 'ready' ? r : null;
  },

  // ------------------------------------------------------------ finestra principale
  // expect: tipo di firmware della radio da cui si apre la finestra ('anc' | 'bf' | 'rh5' | 'kdhx' | 'bj9000' | 'kdh9g' | 'k5' | 'tdh' | 'th8600' | 'btu' | 'rt890' | 'dm1701' | 'sgl'), radioKind: scheda d'origine
  open(expect, radioKind, cardId) {
    const TARGET = { anc: 'Bajeton BJ-8300 / BJ-7800 / BJ-7700', bf: 'Baofeng UV-5RM / UV-5RH e radio con lo stesso caricatore', rh5: 'Baofeng 5RH Pro / K67 Pro',
      kdhx: 'Baofeng UV-25 Plus, Radtel RT-470 / RT-495 / RT-630 e radio con il caricatore «Bootloader Pro»', bj9000: 'Bajeton BJ-9000', kdh9g: 'Baofeng UV-9G',
      k5: 'Quansheng UV-K5 / UV-K5(8) / UV-K6 / UV-5R Plus / UV-K5 V3, Retevis RA79', th8600: 'Retevis RA89 / RT85', tdh: 'TIDRADIO TD-H3 / TD-H8 o Radtel RT-730', rt890: 'Radtel RT-890', dm1701: 'Baofeng DM-1701 / Retevis RT84', sgl: 'Baofeng RD-5R / DM-1801',
      btu: 'Radtel RT-910 / RT-900 e Bajeton BJ-7700 senza Bluetooth' };

    // caricatori KDH recenti: istruzioni del costruttore e velocità
    const BOOT = {
      kdhx: { manual: 'radio spenta: tieni premuti <b>SK2 e SK3</b> (i due tasti sotto il PTT; sulle Radtel RT-470 / RT-495 / RT-630 i <b>tasti laterali 2 e 3</b>) e accendila; l\'indicatore diventa verde. È la procedura indicata da Baofeng per la UV-25 Plus e da Radtel (per le altre radio segui le istruzioni fornite con il firmware)',
        auto: 'la radio accesa viene portata nel caricatore dal programma (pulsante «自动升级»); prima 9600 baud, poi 115200' },
      bj9000: { manual: 'radio spenta: tieni premuti i <b>tasti laterali 3 e 4</b> e accendila; compare la schermata «Update» (pulsante «Flashing Mode»)',
        auto: 'la radio accesa viene portata nel caricatore dal programma (pulsante «Upgrade Mode»)' },
      kdh9g: { manual: 'radio spenta: tieni premuti i <b>tasti 12 e 13</b> e accendila; si accende la torcia. È la procedura indicata da Baofeng',
        auto: 'la radio accesa viene portata nel caricatore dal programma (prima 9600 baud, poi 38400)' },
      btu: { manual: 'radio spenta: tieni premuti i <b>due tasti laterali</b> (sotto il PTT) e accendila: il display mostra «UPDATE» (pulsante «Update» con la scritta nera del programma originale). ' +
          'Secondo Radtel, se la radio non riparte dopo un aggiornamento: ripeti così; se non basta togli la batteria per 10 minuti e riprova',
        auto: 'la radio accesa viene portata nel caricatore dal programma (pulsante «Update» con la scritta rossa); prima 57600 baud, poi 115200', },
    };
    const isBoot = k => !!BOOT[k];
    // radio per la copia di sicurezza: .BF e .kdhx insieme (stesse famiglie di radio)
    const fwFam = k => (k === 'bf' || k === 'kdhx') ? ['bf', 'kdhx'] : [k];
    const fwModels = k => {
      const seen = new Map();
      App.catalog.filter(c => fwFam(k).includes(c.fw) && (c.drivers || []).some(d => App.defs[d])).forEach(c => {
        const id = c.drivers.find(d => App.defs[d]);
        seen.set(id, seen.has(id) ? seen.get(id) + ' / ' + c.name : c.brand + ' ' + c.name);
      });
      return [...seen].map(([id, name]) => ({ id, name }));
    };
    const bfModels = fwModels('bf');
    let fw = null, running = false, timer = null, identified = null, settings = {}, rt950exp = false, rt950copy = null;
    // 4.58: Radtel RT-950 Pro, ogni scheda gestisce il proprio firmware (originale, nicFW950, Ferrite):
    // lo aggiorna (stesso firmware) o lo sostituisce con uno degli altri due
    const FL = {
      orig: { name: 'firmware originale di Radtel', file: 'il file .BTF pubblicato da Radtel (per esempio RT_950Pro_V0.29_260617.BTF)', card: 'RT-950 Pro' },
      nicfw: { name: 'nicFW950', file: 'il file .btf di nicFW950 pubblicato da nicsure (per esempio nicfw950_v6.00.19d.btf)', card: 'RT-950 Pro (firmware nicFW950)' },
      ferrite: { name: 'Ferrite', file: 'il file di aggiornamento .ffw di Ferrite pubblicato dal suo autore', card: 'RT-950 Pro (firmware Ferrite)' },
      // 4.65: Hiram, derivato da Ferrite, con la sua scheda: stesse regole di Ferrite
      hiram: { name: 'Hiram', file: 'il file di aggiornamento .ffw di Hiram pubblicato dal suo autore', card: 'RT-950 Pro (firmware Hiram)' },
      // 4.75: BARA (KG5ZZB): come nicFW950 si carica e si toglie con il solo caricatore della radio
      bara: { name: 'BARA', file: 'il file .btf di BARA pubblicato dal suo autore (per esempio rt950-bara-2.2.7-en.btf)', card: 'RT-950 Pro (firmware BARA)' },
    };
    const ferLike = k => k === 'ferrite' || k === 'hiram';
    // 4.59: quali sostituzioni si possono fare da una scheda (studio del 09/12/2026, stesse regole di
    // rt950SwapCheck sul server). Originale <-> nicFW950: sempre, con la procedura guidata qui sotto.
    // Verso Ferrite: solo nelle versioni di prova (servono funzioni ancora sperimentali). Da Ferrite: mai.
    // 4.60: nelle versioni di prova tutti i passaggi (anche da Ferrite), con la copia intera controllata dal programma
    const flAllowed = (from, to) => from !== to && (rt950exp || (!ferLike(from) && !ferLike(to)));
    const flTargets = () => Object.keys(FL).filter(k => flAllowed(cardFlavor, k));
    const FLS = {
      save: 'Leggi la radio da questa scheda e salva il file: canali e impostazioni non passano da un firmware all\'altro.',
      // 4.77 (Daniele, 22/12/2026): la copia intera che serve è una sola, quella fatta con il firmware
      // originale di Radtel; dalle schede degli altri firmware non si chiede di farne una nuova
      copyOrig: 'Fai adesso la copia intera della memoria (passo 2), con il firmware originale di Radtel ancora nella radio, e conserva il file: è la copia che serve per tornare indietro e per passare da un firmware all\'altro.',
      copyHave: 'Tieni pronta la copia intera fatta all\'inizio con il firmware originale di Radtel: per passare da un firmware all\'altro con il firmware di servizio «Backup & Restore» si ripristina quella. Una copia fatta con un altro firmware non la sostituisce.',
      copyHaveMust: 'Indica con «Usa una copia già fatta…» (passo 2) la copia intera fatta all\'inizio con il firmware originale di Radtel: è quella che si ripristina per tornare indietro. Una copia fatta con un altro firmware non la sostituisce.',
      copyOther: 'Da questa scheda la copia si può fare quando vuoi, ma fotografa la radio con il firmware di adesso: per cambiare firmware serve quella fatta con il firmware originale di Radtel.',
      cNoneAlt: 'Nessuna copia intera controllata dal programma: indica quella fatta con il firmware originale di Radtel.',
      stock: 'Tieni a portata di mano il file .BTF del firmware originale di Radtel: serve per tornare indietro.',
      pending: 'Se la radio ha ricevuto dal telefono un aggiornamento del firmware originale non ancora completato, completalo prima: altrimenti alla prossima accensione verrebbe scritto sopra Ferrite.',
      power: 'Batteria carica e cavo ben inserito. Se il caricamento si interrompe, rimetti la radio in modalità di aggiornamento e ripeti.',
      aOff: 'Se alla fine la radio non si riavvia da sola, spegnila e riaccendila.',
      aBara: 'Per avere BARA in un\'altra lingua usa il riquadro «Lingua di BARA» di questa finestra: sceglie il firmware della lingua e ne scrive i testi nella radio.',
      aNicReset: 'Al primo avvio di nicFW950 fai il suo azzeramento di fabbrica: radio spenta, accendila tenendo premuto il tasto laterale più in basso e aspetta il messaggio di fine, poi spegni e riaccendi.',
      aNicCal: 'Potenze e taratura di nicFW950 si regolano dal suo menu: la taratura di fabbrica di Radtel resta intatta.',
      aOrigData: 'Se canali o menu risultano sbagliati, fai il ripristino di fabbrica dal menu della radio.',
      aParts: 'Quando Ferrite è partito, scrivi le parti del file .ffw con il pulsante «Ferrite: scrivi le parti del file .ffw…» del passo 2.',
      aCard: 'Apri la scheda del nuovo firmware, leggi la radio e riscrivi i canali salvati.',
      // 4.68: dopo un ritorno all'originale il modulo SSB non c'è più (visto da Daniele sulla sua RT-950 Pro)
      aSsb: 'Poi installa il modulo SSB con il pulsante «Installa il modulo SSB…» di questa finestra: ogni ritorno al firmware originale lo toglie dalla radio.',
      noSwapFerrite: 'Da questa scheda Ferrite si può solo aggiornare: per tornare al firmware di Radtel o passare a nicFW950 serve il ripristino della copia intera della memoria, che il programma non fa ancora in modo provato. Per farlo usa la funzione «Back to stock» del programma Ferrite Console dell\'autore.',
      noToFerrite: 'Il passaggio a Ferrite non è offerto da qui: richiede funzioni ancora di prova, presenti solo nelle versioni di prova del programma. Per installare Ferrite usa il programma Ferrite Console dell\'autore.',
      fCopy: 'Indica con «Usa una copia già fatta…» (passo 2) la copia intera fatta con il firmware originale di Radtel, prima di installare Ferrite.',
      fService: 'Radio in modalità di aggiornamento: carica il firmware di servizio «Backup & Restore» (passo 1).',
      fRestore: 'Premi «Ripristina una copia intera della memoria…» e scegli la copia.',
      fLoad: 'Di nuovo in modalità di aggiornamento: al passo 1 scegli il firmware di arrivo e avvia.',
      cNone: 'Nessuna copia intera controllata dal programma: fai la copia intera oppure indica quella che hai già.',
      cBad: 'La copia intera registrata non è più valida: falla di nuovo o indicane un\'altra.',
      cPending: 'Nella copia intera c\'è un aggiornamento del firmware originale in sospeso: completalo prima con il firmware originale, poi rifai la copia. Verso Ferrite non si parte.',
      cNeedRestore: 'Copia intera pronta. Manca il ripristino nella radio: finché non è riuscito, il firmware di arrivo non parte.',
      cRestored: 'Copia intera ripristinata nella radio: ora puoi caricare il firmware di arrivo.',
      cOk: 'Copia intera controllata dal programma: pronta.',
      // 4.78: origine della copia (scheda da cui è stata fatta, oppure detta dall'utente)
      cFromOrig: 'Fatta con il firmware originale di Radtel.',
      cFromOther: 'Attenzione: questa copia non è stata fatta con il firmware originale di Radtel. Per passare da un firmware all\'altro serve quella fatta con l\'originale.',
      cFromUnknown: 'Il programma non sa con quale firmware è stata fatta questa copia: controlla che sia quella fatta con il firmware originale di Radtel.',
      cFromTitle: 'Origine della copia intera',
      cFromAsk: 'Con quale firmware nella radio è stata fatta questa copia?',
      cFromBtnOrig: 'Originale Radtel',
      cFromBtnOther: 'Un altro firmware',
      cFromBtnDunno: 'Non lo so',
      noReboot: 'Questo firmware di servizio non riavvia la radio da solo: spegnila e riaccendila tu.',
      // 4.61: il firmware di servizio va nominato dovunque serve (richiesta di Daniele del 14/12/2026)
      svcCopy: 'La copia intera richiede il firmware di servizio «Backup & Restore»: vedi il riquadro qui sotto.',
      svcTitle: 'Firmware di servizio «Backup & Restore»',
      svcWhat: 'Serve solo per la copia intera della memoria e per il suo ripristino.',
      svc1: 'Radio in modalità di aggiornamento: al passo 1 scegli il file del firmware di servizio e avvia.',
      svc2: 'Quando sullo schermo della radio compare «BACKUP & RESTORE», usa i pulsanti del passo 2: «Copia intera della memoria» oppure «Ripristina una copia intera della memoria».',
      svc3: 'Alla fine torna al firmware normale con «Ricarica», qui sopra.',
      svcNeed: 'Per la copia intera e per il ripristino nella radio deve essere acceso il firmware di servizio «Backup & Restore» (sullo schermo si legge «BACKUP & RESTORE»): con il firmware normale la radio non risponde.',
      svcGet: 'Scarica qui il firmware di servizio',
      linksTitle: 'Dove scaricare i firmware',
      lOrig: 'pagina dei download di Radtel, voce «Radtel RT-950 PRO Upgrading firmware» (file .BTF dentro lo zip)',
      lNic: 'pagina di nicsure su Patreon, raccolta «nicFW RT-950 Pro Releases» (file .btf)',
      lFer: 'sito dell\'autore, con il file di aggiornamento .ffw',
      lFerGit: 'pagina delle versioni su GitHub',
      lSvc: 'deposito pubblico di nicsure su GitHub (file rt950pro_flash_backup_restore.btf)',
      lHiram: 'sito dell\'autore, collegamento «Download .ffw» (firmware derivato da Ferrite, senza firma)',
      // 4.76: BARA fra i collegamenti; scelta della lingua di BARA
      lBara: 'pagina delle versioni dell\'autore su GitHub: un file .btf per ogni lingua, ognuno con il suo file dei testi .ext.bin',
      blTitle: 'Lingua di BARA',
      blWhat: 'Scegli la lingua: il programma scarica da solo dalla pagina dell\'autore il firmware e il file dei testi di quella lingua, li controlla con le impronte pubblicate dall\'autore e li installa tutti e due: il firmware quando avvii l\'aggiornamento, i testi subito dopo.',
      blManual: 'Oppure a mano, con i due file già scaricati: il firmware .btf al passo 1 («File sul PC…») e i testi .ext.bin con «Usa un file .ext.bin già scaricato…».',
      blList: '🌍 Scegli la lingua…',
      blGet: '⬇ Scarica questa lingua',
      blPack: '🈯 Scrivi i testi della lingua nella radio…',
      blFile: '📁 Usa un file .ext.bin già scaricato…',
      blReady: 'Lingua pronta. Ora avvia l\'aggiornamento: quando la radio riparte con BARA, il programma scrive da solo i testi della lingua.',
      blAsk: 'Tieni la radio accesa con BARA (non in modalità di aggiornamento) e collegata al cavo. I testi li scrive la radio stessa, nella parte di memoria che BARA riserva loro, e li controlla riga per riga. Durante la scrittura non spegnere e non scollegare.',
      blDone: 'Testi della lingua scritti e verificati: la radio ora mostra la lingua scelta.',
      blHad: 'La radio ha già i testi di questa lingua: non è stato scritto niente.',
      blNoNeed: 'Il firmware che è nella radio non ha bisogno del file dei testi.',
      blAuto: 'Firmware caricato. Ora il programma aspetta che la radio riparta con BARA e scrive i testi della lingua: se non riparte da sola, spegnila e riaccendila.',
      blLater: 'Il firmware è stato caricato. I testi della lingua si possono scrivere anche dopo, con la radio accesa, dal pulsante «Scrivi i testi della lingua nella radio…».',
      blInfo: 'I testi delle lingue stanno in una parte della memoria che il caricatore della radio non scrive: per questo vanno scritti dopo il firmware, con la radio accesa. Senza, BARA funziona in inglese e lo segnala sullo schermo. È la stessa parte di memoria delle icone del menu del firmware originale: tornando all\'originale le icone possono apparire rovinate finché non si ricarica il file ICON di Radtel con il suo programma.',
      // 4.77 (Daniele, 22/12/2026): la finestra della BJ-8300 dice che il firmware si può anche sostituire
      // con uno non originale e rimettere quello originale, e da dove si scaricano i due firmware
      b83Title: 'Bajeton BJ-8300: che cosa puoi fare da questa finestra',
      b83Upd: 'Aggiornare il firmware originale di Bajeton a una versione più recente.',
      b83Swap: 'Sostituirlo del tutto con il firmware non originale TEMPRA.',
      b83Back: 'Ripristinare il firmware originale di Bajeton al posto di TEMPRA.',
      b83How: 'Il procedimento è sempre lo stesso: al passo 1 scegli il file .anc del firmware che vuoi nella radio.',
      l83OrigName: 'Firmware originale di Bajeton',
      l83Orig: 'cartella di Bajeton su Google Drive (file BJ8300_V….anc)',
      l83Tempra: 'pagina delle versioni dell\'autore su GitHub (file BJ8300_BANK_v….anc)',
      l83Site: 'Pagina dei download Bajeton',
      // 4.63: «Ricarica», per tornare al firmware della scheda dopo il firmware di servizio
      reload: 'Ricarica',
      reloadWhat: 'rimetti il firmware di questa scheda: per uscire dal firmware di servizio o dopo un caricamento non riuscito',
      reloadHint: 'Metti la radio in modalità di aggiornamento, al passo 1 scegli il file del firmware di questa scheda e avvia.',
      fullWhat: 'Salva in un file tutta la memoria della radio (4 MiB), taratura compresa. Non scrive niente nella radio.',
      logCopy: 'Copia il registro',
      logCopied: 'Registro copiato',
      // 4.62: dalle prove dal vero del 15/12/2026
      partsNeed: 'Questo pulsante si abilita solo dopo aver scelto al passo 1 il file .ffw di Ferrite: le parti da scrivere il programma le prende da quel file.',
      wTitle: 'Operazioni che scrivono direttamente nella memoria della radio',
      dlgRestore: 'Ripristino della copia intera',
      dlgParts: 'Ferrite: parti del file .ffw',
      // 4.102 (Daniele, 29/12/2026): a ogni passo riuscito la finestra restava con il solo «Chiudi» e si
      // tornava alla scheda della radio; le procedure a più passi si fanno tutte da qui, finché non la chiude l'utente
      back: '↩ Torna alla gestione del firmware',
      stay: 'Questa finestra resta aperta finché non la chiudi tu: per il passo successivo premi «Torna alla gestione del firmware».',
    };
    // 4.66 (prove di Daniele con la 4.65, passo A6): con Hiram i testi nominano Hiram, non Ferrite
    const FLSH = {
      pending: 'Se la radio ha ricevuto dal telefono un aggiornamento del firmware originale non ancora completato, completalo prima: altrimenti alla prossima accensione verrebbe scritto sopra Hiram.',
      aParts: 'Quando Hiram è partito, scrivi le parti del file .ffw con il pulsante «Hiram: scrivi le parti del file .ffw…» del passo 2.',
      fCopy: 'Indica con «Usa una copia già fatta…» (passo 2) la copia intera fatta con il firmware originale di Radtel, prima di installare Hiram.',
      cPending: 'Nella copia intera c\'è un aggiornamento del firmware originale in sospeso: completalo prima con il firmware originale, poi rifai la copia. Verso Hiram non si parte.',
      partsNeed: 'Questo pulsante si abilita solo dopo aver scelto al passo 1 il file .ffw di Hiram: le parti da scrivere il programma le prende da quel file.',
      dlgParts: 'Hiram: parti del file .ffw',
      iParts: 'Hiram tiene testi, caratteri e logo in una parte della memoria della radio: questo pulsante li scrive dal file .ffw. Senza, Hiram funziona con i testi di riserva.',
      btnParts: '🧩 Hiram: scrivi le parti del file .ffw…',
      hiramOnly: 'Hiram è un firmware derivato da Ferrite, con file propri: qui usa solo i file .ffw di Hiram, non quelli di Ferrite.',
      copyOut: '📤 Salva la copia anche in un\'altra cartella…',
      // modulo SSB (Ferrite e Hiram)
      ssbBtn: '📡 Installa il modulo SSB…',
      ssbTitle: 'Modulo SSB',
      ssbInfo: 'Il modulo SSB serve alla radio per ricevere in SSB e nei modi che la usano: senza, riceve solo in AM e FM. Sta dentro il firmware originale di Radtel: il programma lo prende dal tuo file .BTF originale e lo consegna alla radio accesa, che lo controlla e lo conserva. Si fa una volta sola: gli aggiornamenti del firmware non lo cancellano.',
      ssbAsk: 'Tieni la radio accesa con il suo firmware (non in modalità di aggiornamento) e collegata al cavo. Ora scegli il file .BTF del firmware originale di Radtel: il programma ci cerca il modulo SSB e lo scrive nella radio. Durante la scrittura non spegnere e non scollegare.',
      ssbDone: 'Modulo SSB scritto e verificato. Se la radio segnala ancora che manca, spegnila e riaccendila.',
      ssbHad: 'La radio ha già questo modulo SSB: non è stato scritto niente.',
      ssbLost: 'Il ritorno al firmware originale (ripristino della copia intera) lo toglie: dopo, va installato di nuovo.',
    };
    const FX = (k, h) => (h && FLSH[k]) || FLS[k];
    const hiramCtx = () => (fw && fw.flavor === 'hiram') || (!(fw && fw.flavor === 'ferrite') && (cardFlavor === 'hiram' || flWanted() === 'hiram'));
    // 4.60: piccole spiegazioni (tasto «i») per chi non è esperto
    const FLI = {
      update: 'Aggiorna: carica una versione più nuova dello stesso firmware. Canali e impostazioni restano dove sono.',
      replace: 'Sostituisci: cambia il tipo di firmware. È un\'operazione più delicata: segui i passi uno alla volta e spunta ogni riga solo dopo averla fatta.',
      reload: 'Ricarica: rimette nella radio il firmware di questa scheda, anche nella stessa versione. Serve per uscire dal firmware di servizio «Backup & Restore» o per rimediare a un caricamento non riuscito.',
      copy: 'La copia intera è la fotografia di tutta la memoria della radio, taratura di fabbrica compresa. Quella che serve è la copia fatta con il firmware originale di Radtel, prima di installare altri firmware: è lei che si ripristina per passare da un firmware all\'altro e per tornare all\'originale. Conservala in un posto sicuro.',
      restore: 'Il ripristino riscrive la memoria della radio con la copia intera. Il programma confronta la taratura: se la copia è di un\'altra radio si ferma senza scrivere niente.',
      parts: 'Ferrite tiene testi, caratteri e logo in una parte della memoria della radio: questo pulsante li scrive dal file .ffw. Senza, Ferrite funziona con i testi di riserva.',
      service: 'Il firmware di servizio «Backup & Restore» è un piccolo programma di nicsure che sa fare solo due cose: leggere tutta la memoria della radio e riscriverla. Con lui acceso la radio non trasmette e non riceve. Non cancella niente: quando hai finito carichi di nuovo il firmware normale.',
      bootmode: 'Modalità di aggiornamento: radio spenta, tieni premuti i due tasti laterali in basso e accendila; sullo schermo compare «Update». In questa modalità la radio accetta sempre un firmware, anche dopo un caricamento non riuscito.',
    };
    const ib = k => ` <button type="button" class="ibtn" data-i="${k}" title="Spiegazione">i</button>`;
    const FLSI = new Map([[FLS.fService, 'bootmode'], [FLS.fLoad, 'bootmode'], [FLS.power, 'bootmode'], [FLS.copyOrig, 'copy'], [FLS.copyHave, 'copy'], [FLS.copyHaveMust, 'copy'], [FLS.fCopy, 'copy'], [FLS.fRestore, 'restore'], [FLS.aParts, 'parts'], [FLSH.aParts, 'parts'], [FLSH.fCopy, 'copy'], [FLS.svcCopy, 'service']]);
    // 4.61: pagine da cui scaricare i firmware (controllate il 14/12/2026)
    const FLLINKS = [
      ['Firmware originale di Radtel', 'https://www.radtels.com/pages/software-download', FLS.lOrig],
      ['nicFW950', 'https://www.patreon.com/collection/1816951', FLS.lNic],
      ['Ferrite', 'https://ferritefw.dev/', FLS.lFer],
      ['Ferrite', 'https://github.com/FerriteFW/ferrite/releases', FLS.lFerGit],
      ['Hiram', 'https://hiramfirmware.org/install/', FLS.lHiram],
      ['BARA', 'https://github.com/jeypnet/KG5ZZB-BARA-RT-950-Pro/releases/latest', FLS.lBara],
      ['Firmware di servizio «Backup & Restore»', 'https://github.com/nicsure/RT-950-Pro-Web-Flasher', FLS.lSvc],
    ];
    // 4.77: da dove si scaricano i firmware della BJ-8300 (gli stessi indirizzi delle schede del catalogo)
    const B83LINKS = [
      [FLS.l83OrigName, 'https://drive.google.com/drive/folders/1J4fUng8bC1uRyRvbDzZNlxdm9puzuANW', FLS.l83Orig],
      ['TEMPRA', 'https://github.com/tempraturbo/BajetonBJ8300/releases', FLS.l83Tempra],
      [FLS.l83Site, 'https://www.bajeton.com/it/download/', ''],
    ];
    const card8300 = ['bj-8300', 'bj-8300-tempra'].includes(cardId);
    const SVCURL = 'https://raw.githubusercontent.com/nicsure/RT-950-Pro-Web-Flasher/main/rt950pro_flash_backup_restore.btf';
    // la copia intera rispetto al passaggio scelto: si può partire?
    const flCopyGate = (from, to) => {
      if (from === to || (!ferLike(from) && !ferLike(to))) return { ok: true, text: '' };
      const c = rt950copy;
      if (!c) return { ok: false, text: from === 'orig' ? FLS.cNone : FLS.cNoneAlt };
      if (!c.ok) return { ok: false, text: FLS.cBad };
      if (ferLike(to) && c.pending) return { ok: false, text: FX('cPending', to === 'hiram') };
      if (ferLike(from)) return c.restored ? { ok: true, text: FLS.cRestored } : { ok: false, text: FLS.cNeedRestore };
      return { ok: true, text: FLS.cOk };
    };
    // 4.78: origine della copia registrata: testo per il riquadro e conferma prima di usarla
    const copyFromText = (from) => from === 'orig' ? FLS.cFromOrig : from ? FLS.cFromOther : FLS.cFromUnknown;
    const copyFromConfirm = async (from) => from === 'orig' || (await chooseDlg(FLS.cFromTitle, copyFromText(from),
      [{ id: 'no', label: 'Annulla', primary: true }, { id: 'ok', label: 'Continua' }])) === 'ok';
    const flSteps = (from, to) => {
      if (ferLike(from)) return { before: [FLS.save, FX('fCopy', from === 'hiram')].concat(to === 'orig' ? [FLS.stock] : [], [FLS.power, FLS.fService, FLS.fRestore, FLS.fLoad]), after: to === 'nicfw' ? [FLS.aOff, FLS.aNicReset, FLS.aCard, FLS.aNicCal] : ferLike(to) ? [FLS.aOff, FLS.aParts, FLS.aCard, FLS.aSsb] : [FLS.aOff, FLS.aCard] };
      // 4.77: dalla scheda originale la copia si fa adesso (è quella che serve); dalle altre si usa quella
      const cp = from === 'orig' ? [FLS.copyOrig, FLS.svcCopy] : ferLike(to) ? [FLS.copyHaveMust] : [FLS.copyHave];
      if (ferLike(to)) return { before: [FLS.save].concat(cp, [FLS.stock, FX('pending', to === 'hiram'), FLS.power]), after: [FLS.aOff, FX('aParts', to === 'hiram'), FLS.aCard, FLS.aSsb] };
      if (to === 'nicfw') return { before: [FLS.save].concat(cp, [FLS.stock, FLS.power]), after: [FLS.aOff, FLS.aNicReset, FLS.aCard, FLS.aNicCal] };
      if (to === 'bara') return { before: [FLS.save].concat(cp, [FLS.stock, FLS.power]), after: [FLS.aOff, FLS.aCard, FLS.aBara] };
      return { before: [FLS.save].concat(cp, [FLS.power]), after: [FLS.aOff, FLS.aOrigData, FLS.aCard] };
    };
    let flStepsKey = '';
    let baraChained = false; // i testi sono partiti da soli dopo il firmware
    let baraLang = null; // 4.76: lingua di BARA scaricata in questa finestra (impronta del suo firmware)
    const cardFlavor = expect !== 'bj9000' ? '' : radioKind === 'rtl-rt950pro-nicfw' ? 'nicfw' : radioKind === 'rtl-rt950pro-ferrite' ? 'ferrite' : radioKind === 'rtl-rt950pro-hiram' ? 'hiram' : radioKind === 'rtl-rt950pro-bara' ? 'bara' : cardId === 'rtl-rt-950-pro' ? 'orig' : '';
    const flMode = () => { const r = $('input[name=flmode]:checked', m.el); return r ? r.value : 'update'; };
    const flWanted = () => !cardFlavor ? '' : flMode() !== 'replace' ? cardFlavor : $('[data-fltarget]', m.el).value;
    // il file scelto rispetto alla scelta fatta: giusto, di servizio, non riconosciuto oppure di un altro firmware (allora non parte)
    const flCheck = () => {
      if (!cardFlavor || !fw || fw.kind !== 'bj9000' || !fw.valid) return { ok: true, html: '' };
      const w = flWanted(), f = fw.flavor || '';
      const gate = flMode() === 'replace' && f === w ? flCopyGate(cardFlavor, w) : { ok: true, text: '' };
      if (f === w && !gate.ok) return { ok: false, html: `<div class="fwbad">✖ ${esc(gate.text)}</div>` };
      if (f === w) return { ok: true, html: `<div class="fwgood">✔ ${flMode() !== 'replace' ? `Il file è ${FL[w].name}: va bene per aggiornare il firmware di questa scheda.` : `Il file è ${FL[w].name}: va bene per la sostituzione che hai scelto.`}</div>` };
      if (f === 'service') return { ok: true, html: '<div class="note">ℹ Firmware di servizio o di prova di nicsure: non è un firmware per l\'uso normale. Dopo averlo usato, carica di nuovo il firmware della radio.</div>' };
      if (!f) return { ok: true, html: `<div class="fwbad">⚠ Il programma non riconosce di quale firmware si tratta: controlla tu che sia ${FL[w].name} prima di avviare.</div>` };
      if (FL[f] && f !== cardFlavor && !flAllowed(cardFlavor, f)) return { ok: false, html: `<div class="fwbad">✖ ${esc(`Questo file è ${FL[f].name}.`)} ${esc(ferLike(cardFlavor) ? FLS.noSwapFerrite : FLS.noToFerrite)}</div>` };
      return { ok: false, html: `<div class="fwbad">✖ Questo file è ${FL[f].name}, ma qui sopra hai scelto ${flMode() !== 'replace' ? `di aggiornare ${FL[w].name}` : `di passare a ${FL[w].name}`}. Per caricarlo scegli «Sostituisci» e poi ${FL[f].name}; altrimenti scegli un altro file.</div>` };
    };
    const kind = () => (fw && fw.kind) || expect || '';
    const radioName = () => (radioKind && App.defs[radioKind] && App.defs[radioKind].name) || TARGET[expect] || 'questa radio';
    // 4.80: BJ-9000 e RT-950 Pro hanno lo stesso caricatore e lo stesso codice del modello: nella
    // conferma va il nome della radio della scheda aperta (dalla scheda della RT-950 Pro si leggeva
    // «Confermo che la radio collegata è una Bajeton BJ-9000»)
    const shownTarget = k => {
      if ((k || expect) === 'bj9000' && (!fw || fw.confirm === 'BJ9000')) {
        if (cardFlavor) return 'Radtel RT-950 Pro';
        if (/^bj-9000/.test(radioKind || '') || /^bj-9000/.test(cardId || '')) return 'Bajeton BJ-9000';
      }
      return fw ? fw.target : TARGET[k];
    };
    const m = openModal(`<div class="dialog mid fwdlg"><header>⬆ Aggiornamento del firmware${expect ? ' — ' + esc(cardFlavor ? 'Radtel ' + FL[cardFlavor].card : TARGET[expect]) : ''}</header><div class="body">
      <div data-setup>
        ${cardFlavor ? `<div data-flavor class="fwbox flbox"><b>Radtel RT-950 Pro — scheda con ${esc(FL[cardFlavor].name)}.</b> Da qui gestisci il firmware di questa scheda:
          <div class="radiolist" style="margin-top:6px"><div>
            <label><input type="radio" name="flmode" value="update" checked> <b>Aggiorna</b> — carica una versione più recente dello stesso firmware (${esc(FL[cardFlavor].name)})</label>${ib('update')}<br>
            <label><input type="radio" name="flmode" value="reload"> <b>${esc(FLS.reload)}</b> — <span>${esc(FLS.reloadWhat)}</span></label>${ib('reload')}<br>
            <label><input type="radio" name="flmode" value="replace"> <b>Sostituisci</b> — metti nella radio un altro firmware:
              <select data-fltarget></select></label>${ib('replace')}</div></div>
          <div class="note" data-flhint style="margin-top:6px"></div>
          <div class="note" data-flhiram style="display:none;margin-top:6px">ℹ <span>${esc(FLSH.hiramOnly)}</span></div>
          <div data-flsteps class="flsteps" style="display:none"></div>
          <div data-baralang class="fwbox" style="display:none;margin-top:6px"><b>🌍 ${esc(FLS.blTitle)}</b>${ib('baralang')}
            <div><span>${esc(FLS.blWhat)}</span></div>
            <div style="margin-top:6px"><button type="button" class="btn" data-bllist>${esc(FLS.blList)}</button>
              <select data-blsel style="display:none"></select>
              <button type="button" class="btn" data-blget style="display:none">${esc(FLS.blGet)}</button></div>
            <div class="note" data-blstat style="display:none;margin-top:6px"><b>✔ <span>${esc(FLS.blReady)}</span></b> <span data-blwhich></span></div>
            <div style="margin-top:6px"><button type="button" class="btn" data-blpack disabled>${esc(FLS.blPack)}</button>
              <button type="button" class="btn" data-blfile>${esc(FLS.blFile)}</button></div>
            <div class="note" style="margin-top:6px"><span>${esc(FLS.blManual)}</span></div></div>
          <details class="flsvc"><summary><b>🛟 ${esc(FLS.svcTitle)}</b></summary>
            <div><span>${esc(FLS.svcWhat)}</span>${ib('service')}</div>
            <ol><li>${esc(FLS.svc1)}${ib('bootmode')}</li><li>${esc(FLS.svc2)}</li><li>${esc(FLS.svc3)}</li></ol>
            <button type="button" class="btn" data-svcget>⬇ ${esc(FLS.svcGet)}</button></details>
          <details class="flsvc"><summary><b>🌐 ${esc(FLS.linksTitle)}</b></summary>
            <ul>${FLLINKS.map(l => `<li><a href="${l[1]}" data-ext>${esc(l[0])}</a> — <span>${esc(l[2])}</span></li>`).join('')}</ul></details></div>` : ''}
        ${card8300 ? `<div data-b83 class="fwbox flbox"><b>${esc(FLS.b83Title)}</b>
          <ul><li>${esc(FLS.b83Upd)}</li><li>${esc(FLS.b83Swap)}</li><li>${esc(FLS.b83Back)}</li></ul>
          <div><span>${esc(FLS.b83How)}</span></div>
          <div style="margin-top:6px"><b>🌐 ${esc(FLS.linksTitle)}</b>
            <ul>${B83LINKS.map(l => `<li><a href="${l[1]}" data-ext>${esc(l[0])}</a>${l[2] ? ` — <span>${esc(l[2])}</span>` : ''}</li>`).join('')}</ul></div></div>` : ''}
        <h4 class="fwh"><span class="num">1</span> Firmware</h4>
        <div class="row"><button class="btn" data-file>📂 File sul PC…</button>
          <span class="note">oppure da Internet:</span>
          <input type="text" data-url placeholder="https://… (anche link di Google Drive o Dropbox)" style="flex:1;min-width:260px">
          <button class="btn" data-down>🌐 Scarica</button></div>
        <div data-fwcard class="fwcard" style="display:none"></div>
        <div data-flres></div>

        <h4 class="fwh"><span class="num">2</span> Radio</h4>
        <div data-nokind class="note">Scegli prima il file del firmware: le opzioni dipendono dalla radio a cui è destinato.</div>
        <div data-common style="display:none">
          <div class="row"><label class="l">Porta del cavo</label><select data-port style="min-width:300px"></select>
            <button class="btn" data-refresh title="Cerca di nuovo le porte">🔄 Aggiorna</button></div>
          <div data-fullcopy class="fwbox" style="display:none"><b>Radtel RT-950 Pro: copia intera della memoria.</b>
            <span>${esc(FLS.fullWhat)}</span>
            <div class="note" style="margin-top:4px"><b>${esc(FLS.svcNeed)}</b></div>
            ${cardFlavor && cardFlavor !== 'orig' ? `<div class="note" style="margin-top:4px">ℹ <span>${esc(FLS.copyOther)}</span></div>` : ''}
            <div style="margin-top:6px"><button class="btn" data-fcbtn disabled>💾 Copia intera della memoria (4 MiB)…</button>${ib('copy')}</div>
            <div data-rt950exp style="display:none;margin-top:8px;border-top:1px dashed #b60;padding-top:6px"><b>${esc(FLS.wTitle)}</b>
              <div style="margin-top:6px"><button class="btn" data-frbtn disabled>♻ Ripristina una copia intera della memoria…</button>${ib('restore')}
                <button class="btn" data-fpbtn disabled>🧩 Ferrite: scrivi le parti del file .ffw…</button><span data-fpi>${ib('parts')}</span>
                <button class="btn" data-cpbtn>📁 Usa una copia già fatta…</button>
                <button class="btn" data-cxbtn disabled>${esc(FLSH.copyOut)}</button>
                <span data-ssbox style="display:none"><button class="btn" data-ssbtn disabled>${esc(FLSH.ssbBtn)}</button>${ib('ssb')}</span></div>
              <div class="note" data-fpneed style="display:none;margin-top:6px"></div>
              <div class="note" style="margin-top:6px"><span data-cpstat></span> <span data-cppath></span></div>
              <div data-cpfrom style="display:none;margin-top:4px"></div></div></div>
        </div>
        <div data-panel="anc" style="display:none">
          <div class="row radiolist" data-modesel><label class="l">Stato della radio</label><div>
            <label><input type="radio" name="fwmode" value="update" checked> <b>Funziona normalmente</b> — viene identificata e portata in modalità aggiornamento</label>
            <label><input type="radio" name="fwmode" value="recovery"> <b>Non si avvia</b> o un aggiornamento precedente si è interrotto — modalità di recupero</label></div></div>
          <div data-upd>
            <div class="row"><label class="l">Identificazione</label><button class="btn" data-ident>🔍 Identifica la radio</button>
              <span data-identres class="note">la radio viene comunque identificata all'avvio dell'aggiornamento</span></div>
            <div class="row"><label class="l">Sicurezza</label><label><input type="checkbox" data-backup> prima dell'aggiornamento leggi la radio e salva una copia dei canali e delle impostazioni (.dat per la BJ-8300, .img per BJ-7800 e BJ-7700)</label></div>
          </div>
          <div data-rec class="fwbox" style="display:none">
            <b>Modalità di recupero.</b> La radio non può essere identificata: il programma (come quello originale) attende per circa 12 secondi
            che la radio si presenti in modalità aggiornamento.
            <ol><li>Collega il cavo alla radio <b>spenta</b>.</li>
            <li>Premi «Avvia aggiornamento».</li>
            <li>Subito dopo porta la radio in modalità aggiornamento secondo le istruzioni del rivenditore (di solito accendendola tenendo premuto un tasto, spesso il PTT).</li></ol>
          </div>
          <div data-rec83 class="fwbox" style="display:none">
            <b>Modalità aggiornamento della BJ-8300.</b> La radio ci entra solo a mano: il programma non può portarcela, con nessun firmware.
            <ol><li>Spegni la radio e collega il cavo.</li>
            <li>Tieni premuti insieme i <b>due tasti PTT laterali</b> e accendila: la radio resta in modalità aggiornamento.</li>
            <li>Premi «Avvia aggiornamento».</li></ol>
            <div class="note">Vale per ogni passaggio: aggiornare, installare TEMPRA, tornare al firmware originale. Alla fine spegni e riaccendi la radio e usa «Identifica»: si apre la scheda del firmware installato.</div>
            <div class="note">Prima, con la radio accesa normalmente, leggi la radio e salva una copia di canali e impostazioni.</div>
          </div>
          <div class="row"><label class="l">Velocità</label><select data-baud><option value="115200">115200 baud (predefinita del programma originale)</option><option value="57600">57600 baud</option></select>
            <span class="note">velocità del trasferimento dei dati</span></div>
        </div>
        <div data-panel="bf" style="display:none">
          <div class="row radiolist"><label class="l">Stato della radio</label><div>
            <label><input type="radio" name="bfmode" value="auto" checked> <b>Accesa normalmente</b> — viene portata nel caricatore dal programma</label>
            <label><input type="radio" name="bfmode" value="manual"> <b>Già nel caricatore</b>: spenta e riaccesa tenendo premuto il <b>PTT</b> (schermo spento) — anche per una radio che non si avvia</label></div></div>
          <div class="row" data-bfbackup><label class="l">Sicurezza</label><label><input type="checkbox" data-bfbk> prima leggi la radio e salva una copia dei canali (.img) come</label>
            <select data-bfmodel>${bfModels.map(b => `<option value="${esc(b.id)}">${esc(b.name)}</option>`).join('')}</select></div>
          <div data-bfman class="fwbox" style="display:none"><b>Modalità manuale.</b>
            <ol><li>Spegni la radio e collega il cavo.</li><li>Riaccendila tenendo premuto il <b>PTT</b>: lo schermo resta spento (procedura della UV-5RM/5RH; per le altre radio segui le istruzioni fornite con il firmware).</li><li>Premi «Avvia aggiornamento».</li></ol></div>
        </div>
        <div data-panel="rh5" style="display:none">
          <div class="fwbox"><b>Porta la radio in modalità aggiornamento</b> come indicato dal costruttore (di solito: radio spenta, accenderla tenendo premuti i tasti
            laterali e il PTT; lo schermo resta spento), collega il cavo e poi premi «Avvia aggiornamento». La radio dichiara la sua elettronica (V1 o V2):
            se non è quella del firmware scelto l'aggiornamento non parte.</div>
          <div class="row"><label class="l">Velocità</label><select data-rhbaud><option value="115200">115200 baud (predefinita)</option><option value="38400">38400 baud</option></select></div>
          <p class="note">La copia dei canali, se ti serve, va fatta prima dalla scheda della radio («Leggi dalla radio»), con la radio accesa normalmente.</p>
        </div>

        <div data-panel="boot" style="display:none">
          <div class="row radiolist"><label class="l">Stato della radio</label><div>
            <label><input type="radio" name="btmode" value="manual" checked> <b>Nel caricatore</b> — <span data-btman></span>
              <span class="note">(aggiornamento manuale; anche per una radio che non si avvia)</span></label>
            <label><input type="radio" name="btmode" value="auto"> <b>Accesa normalmente</b> — <span data-btauto></span></label></div></div>
          <div class="row" data-btbackup><label class="l">Sicurezza</label><label><input type="checkbox" data-btbk> prima leggi la radio e salva una copia dei canali (.img) come</label>
            <select data-btmodel></select></div>
          <div data-btmanbox class="fwbox"><b>Modalità manuale.</b>
            <ol><li>Collega il cavo alla radio spenta.</li><li data-btmanstep></li><li>Premi «Avvia aggiornamento».</li></ol></div>
        </div>

        <div data-panel="k5" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b> (procedura di Quansheng):
            <ol><li>Spegni la radio e collega il cavo di programmazione.</li>
            <li>Riaccendila <b>tenendo premuto il PTT</b>: la torcia si accende e lo schermo resta spento.</li>
            <li>Premi «Avvia aggiornamento» (il programma aspetta la radio per 30 secondi).</li></ol>
            Se il firmware non è per questa radio il programma non scrive niente. Canali e impostazioni restano.</div>
        </div>
        <div data-panel="th8600" style="display:none">
          <div class="fwbox" data-th="ra89"><b>Porta la radio in modalità di aggiornamento</b> come indicato da Retevis (radio spenta, accesa tenendo premuti i tasti
            indicati: l'indicatore diventa verde), collega il cavo e premi «Avvia aggiornamento».
            Il file è cifrato e la radio non controlla il modello: per questo si deve scrivere il modello.
            <b>Se l'invio si interrompe non accendere la radio normalmente</b> (Retevis avverte che si blocca): lasciala in modalità di aggiornamento
            e ripeti subito l'aggiornamento.</div>
          <div class="fwbox" data-th="rt85" style="display:none"><b>Porta la radio in modalità di aggiornamento</b> (procedura di Retevis):
            <ol><li>Radio spenta: tieni premuti <b>PTT e P1</b> e accendila; l'indicatore diventa <b>verde</b>.</li>
            <li>Collega il cavo, scegli la potenza della tua RT85 e premi «Avvia aggiornamento».</li></ol>
            Il file è cifrato e la radio non controlla il modello: per questo si deve scrivere il modello.
            <b>Se l'invio si interrompe non accendere la radio</b> (Retevis avverte che si blocca per sempre): lasciala in modalità di aggiornamento
            e ripeti subito l'aggiornamento.</div>
          <div class="row" data-th="rt85" style="display:none"><label class="l">Potenza della RT85</label>
            <select data-thpower><option value="">— scegli —</option><option value="5W">5 W</option><option value="10W">10 W</option></select>
            <span class="note">come nel programma di Retevis («5W» / «10W»): la radio risponde solo alla scelta giusta, altrimenti non viene toccata.
              La RT85 descritta sul sito di Retevis è da 5 W (come la TYT TH-UV88).</span></div>
        </div>
        <div data-panel="tdh" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b> (procedura di TIDRADIO e Radtel):
            <ol><li>Collega il cavo di programmazione alla radio spenta.</li>
            <li>Premi «Avvia aggiornamento»: il programma aspetta la radio per 60 secondi.</li>
            <li>Accendi la radio <b>tenendo premuto il PTT</b>: l'invio comincia da solo.</li></ol>
            Il caricatore non controlla il modello del firmware (TD-H3, TD-H8 e RT-730 hanno file diversi): per questo si deve scrivere il modello.
            Se l'invio si interrompe la radio resta nel caricatore: riaccendila tenendo premuto il PTT e ripeti l'aggiornamento.</div>
        </div>

        <div data-panel="rt890" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b>:
            <ol><li>Collega il cavo di programmazione alla radio spenta.</li>
            <li>Accendi la radio <b>tenendo premuti i due tasti laterali</b> (lo schermo resta spento).</li>
            <li>Premi «Avvia aggiornamento» (il programma aspetta la radio per 60 secondi).</li></ol>
            Il caricatore non controlla il modello del firmware: per questo si deve scrivere il modello. Le schede PCB 2.0 e PCB 2.1 (RT-890 II)
            usano firmware diversi. Se l'invio si interrompe la radio resta nel caricatore: riaccendila tenendo premuti i due tasti laterali e ripeti l'aggiornamento.
            Dopo un firmware libero (M7OCM) i canali si gestiscono con la scheda «Radtel RT-890 (firmware M7OCM)».</div>
        </div>

        <div data-panel="dm1701" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b>:
            <ol><li>Radio spenta: tieni premuti <b>il PTT e il tasto sopra il PTT</b> e accendila (l'indicatore lampeggia, lo schermo resta spento).</li>
            <li>Collega il cavo USB di programmazione (serve il driver USB della DM-1701, come per i canali).</li>
            <li>Premi «Avvia aggiornamento».</li></ol>
            Si scrive solo la memoria del programma: il caricatore della radio resta intatto, quindi se l'invio si interrompe basta riaccendere la radio
            nel caricatore e ripetere l'aggiornamento. Le parti del file per la memoria SPI (caratteri, immagini) non si scrivono.</div>
        </div>

        <div data-panel="sgl" style="display:none">
          <div class="fwbox"><b>Porta la radio nella modalità di aggiornamento</b> (lo schermo resta spento, l'indicatore si accende o lampeggia):
            <ul><li><b>RD-5R</b>: radio spenta, tieni premuti il tasto <b>arancione S1</b> e il tasto <b>nero Fn (S2)</b>, ai due lati del PTT, e accendila.</li>
            <li><b>DM-1801</b>: radio spenta, tieni premuti <b>i due tasti piccoli sotto il PTT</b> e accendila.</li></ul>
            Poi collega il cavo USB (nessun driver da installare: è un dispositivo HID) e premi «Avvia aggiornamento».
            La radio controlla la chiave del modello prima di cancellare la memoria. Se l'invio si interrompe la radio resta nel caricatore: ripeti l'aggiornamento.</div>
        </div>

        <h4 class="fwh"><span class="num">3</span> Conferma</h4>
        <div data-warnok style="display:none" class="row"><label><input type="checkbox" data-acceptwarn> <b>Ho letto le segnalazioni sul firmware</b> e voglio usarlo comunque</label></div>
        <div class="row"><label><input type="checkbox" data-confirm> <b data-conftext>Confermo il modello della radio collegata.</b>
          <span class="note">Un firmware per un'altra radio può renderla inutilizzabile.</span></label></div>
        <div class="row" data-skiprow><label><input type="checkbox" data-skip> salta l'identificazione automatica <span class="note">(solo se la radio funziona ma non risponde alla lettura via cavo)</span></label></div>
        <div class="row" data-typerow style="display:none"><label class="l" data-typelabel>Scrivi BJ8300</label><input type="text" data-typed maxlength="10" style="width:120px" autocomplete="off">
          <span class="note">conferma richiesta quando il programma non può verificare il modello della radio</span></div>
        <p class="fwwarn">⚠ Durante l'aggiornamento <b>non spegnere la radio e non scollegare il cavo</b>; usa una batteria carica.</p>
      </div>
      <div data-run style="display:none">
        <div style="font-weight:600;margin-bottom:6px" data-phase></div>
        <div class="pbar"><div data-bar></div></div>
        <div class="note" data-msg style="margin-top:6px"></div>
        <pre class="fwlog" data-log></pre>
        <div style="margin-top:4px"><button type="button" class="btn" data-logcopy>📋 ${esc(FLS.logCopy)}</button> <span class="note" data-logcopied></span></div>
        <p data-final style="margin-top:12px;display:none"></p>
        <ul class="warnlist" data-notes style="display:none"></ul>
      </div>
      </div><footer><span class="left note" data-foot></span><button class="btn" data-no>Chiudi</button><button class="btn primary" data-ok disabled>⬆ Avvia aggiornamento</button></footer></div>`,
      { onEsc: () => { if (!running) close(); } });
    const el = m.el;
    const close = () => { clearTimeout(timer); m.close(); };
    const sel = $('[data-port]', el);
    // 4.73: la BJ-8300 entra in modalità aggiornamento solo a mano (accesa con i due tasti PTT laterali premuti),
    // con il firmware originale come con TEMPRA: il comando del programma del costruttore su questa radio non ha
    // effetto (prove di Daniele sulla radio vera). 4.74: messa a mano in aggiornamento la radio tace finché non riceve
    // il comando di avvio (06): modalità «manual» = stessa sequenza di «Funziona normalmente», senza identificazione
    // e senza copia. La sola attesa («recovery», 4.73) non inviava nulla e scadeva dopo 10 secondi
    const is8300 = () => kind() === 'anc' && (fw ? fw.confirm === 'BJ8300' : ['bj-8300', 'bj-8300-tempra'].includes(cardId));
    const mode = () => is8300() ? 'manual' : $('input[name=fwmode]:checked', el).value;
    const bfmode = () => $('input[name=bfmode]:checked', el).value;
    const btmode = () => $('input[name=btmode]:checked', el).value;
    if (radioKind && bfModels.some(b => b.id === radioKind)) $('[data-bfmodel]', el).value = radioKind;
    let btFor = '';
    // pannello dei caricatori KDH recenti per il tipo di firmware k
    const setupBoot = (k) => {
      if (btFor === k || !isBoot(k)) return;
      btFor = k;
      const b = BOOT[k];
      $('[data-btman]', el).innerHTML = b.manual;
      $('[data-btmanstep]', el).innerHTML = b.manual.charAt(0).toUpperCase() + b.manual.slice(1) + '.';
      $('[data-btauto]', el).innerHTML = b.auto;
      const ms = fwModels(k);
      $('[data-btmodel]', el).innerHTML = ms.map(x => `<option value="${esc(x.id)}">${esc(x.name)}</option>`).join('');
      if (radioKind && ms.some(x => x.id === radioKind)) $('[data-btmodel]', el).value = radioKind;
      $('[data-btbackup]', el).dataset.n = ms.length;
    };

    const needTyped = () => (kind() === 'anc' && (mode() !== 'update' || $('[data-skip]', el).checked)) ||
      kind() === 'kdh9g' || kind() === 'btu' || kind() === 'tdh' || kind() === 'rt890' || kind() === 'dm1701' || kind() === 'sgl' || kind() === 'th8600' || (kind() === 'kdhx' && btmode() === 'manual') || !!(fw && fw.typed) || otherModel();
    // radio scelta nella finestra diversa da quelle a cui è destinato il file
    const otherModel = () => {
      if (!fw || !fw.models || !fw.models.length) return false;
      const x = $(kind() === 'bf' ? '[data-bfmodel]' : '[data-btmodel]', el);
      return !!(x && x.value && !fw.models.includes(x.value));
    };
    const refresh = () => {
      const k = kind();
      // 4.10: DM-1701, RD-5R e DM-1801 via USB (nessuna porta seriale)
      const usb = k === 'dm1701' ? 'DFU:0483:DF11' : k === 'sgl' ? 'HID:15A2:0073' : '';
      if (usb && sel.value !== usb) {
        if (sel.dataset.prev == null) sel.dataset.prev = sel.innerHTML;
        sel.innerHTML = `<option value="${usb}">${k === 'sgl' ? 'USB (HID) — RD-5R / DM-1801' : 'USB (DFU) — DM-1701'}</option>`;
      } else if (!usb && sel.dataset.prev != null) {
        sel.innerHTML = sel.dataset.prev;
        delete sel.dataset.prev;
      }
      $('[data-nokind]', el).style.display = k ? 'none' : '';
      $('[data-common]', el).style.display = k ? '' : 'none';
      setupBoot(k);
      $$('[data-panel]', el).forEach(p => p.style.display = p.dataset.panel === (isBoot(k) ? 'boot' : k) ? '' : 'none');
      const rec = mode() !== 'update';
      $('[data-upd]', el).style.display = rec ? 'none' : '';
      $('[data-rec]', el).style.display = rec && !is8300() ? '' : 'none';
      $('[data-rec83]', el).style.display = is8300() ? '' : 'none';
      $('[data-modesel]', el).style.display = is8300() ? 'none' : '';
      $('[data-skiprow]', el).style.display = k === 'anc' && !rec ? '' : 'none';
      $('[data-typerow]', el).style.display = needTyped() ? '' : 'none';
      $('[data-bfbackup]', el).style.display = bfmode() === 'auto' && bfModels.length ? '' : 'none';
      $('[data-bfman]', el).style.display = bfmode() === 'manual' ? '' : 'none';
      $('[data-btbackup]', el).style.display = btmode() === 'auto' && +($('[data-btbackup]', el).dataset.n || 0) ? '' : 'none';
      $('[data-btmanbox]', el).style.display = btmode() === 'manual' ? '' : 'none';
      $('[data-warnok]', el).style.display = fw && fw.warnings ? '' : 'none';
      const rt85 = k === 'th8600' && !!(fw && fw.power);
      $$('[data-th]', el).forEach(x => x.style.display = (x.dataset.th === 'rt85') === rt85 ? '' : 'none');
      const target = shownTarget(k);
      $('[data-conftext]', el).textContent = k === 'kdh9g' || k === 'btu'
        ? `Confermo che la radio collegata è una ${target}${fw && fw.hw ? ' (' + fw.hw + ')' : ''}: il suo caricatore non controlla il firmware che riceve.`
        : k === 'bf'
        ? `Confermo che la radio collegata è una ${target}${fw && fw.platform ? ' con chip radio ' + fw.platform : ''} e che questo firmware è quello adatto.`
        : k === 'k5'
        ? `Confermo che la radio collegata è una ${target} ed è nel caricatore (accesa tenendo premuto il PTT).`
        : k === 'tdh'
        ? `Confermo che la radio collegata è una ${target}: dopo l'avvio la accenderò tenendo premuto il PTT.`
        : k === 'rt890'
        ? `Confermo che la radio collegata è una ${target} ed è nel caricatore (accesa tenendo premuti i due tasti laterali).`
        : k === 'dm1701'
        ? `Confermo che la radio collegata via USB è una ${target} ed è nel caricatore (accesa tenendo premuti il PTT e il tasto sopra il PTT).`
        : k === 'sgl'
        ? `Confermo che la radio collegata via USB è una ${target} ed è nella modalità di aggiornamento (schermo spento).`
        : k === 'th8600'
        ? `Confermo che la radio collegata è una ${target}${rt85 && $('[data-thpower]', el).value ? ' da ' + $('[data-thpower]', el).value.replace('W', ' W') : ''} ed è in modalità di aggiornamento.`
        : target ? `Confermo che la radio collegata è una ${target}.` : 'Confermo il modello della radio collegata.';
      const want = (fw && fw.confirm) || (k === 'anc' || !k ? 'BJ8300' : '');
      $('[data-typelabel]', el).textContent = want ? 'Scrivi ' + want : 'Scrivi il modello indicato dal file';
      const typedOk = !needTyped() || $('[data-typed]', el).value.toUpperCase().replace(/[\s\-_.]/g, '') === want;
      // 4.61: con nicFW950 o Ferrite il programma non può portare la radio nel caricatore (il comando è del
      // firmware originale): resta solo la modalità manuale, che è quella della procedura guidata
      if (cardFlavor === 'nicfw' || ferLike(cardFlavor)) {
        const au = $('input[name=btmode][value=auto]', el);
        if (au.checked) $('input[name=btmode][value=manual]', el).checked = true;
        au.closest('label').style.display = 'none';
      }
      const fl = flCheck();
      $('[data-flres]', el).innerHTML = fl.html;
      let stepsOk = true;
      if (cardFlavor) {
        // 4.59: destinazioni ammesse (cambiano quando arriva la risposta su «versione di prova»)
        const tg = flTargets(), tsel = $('[data-fltarget]', el), rrep = $('input[name=flmode][value=replace]', el);
        if (tsel.dataset.tg !== tg.join()) {
          const keep = tsel.value;
          tsel.innerHTML = tg.map(k => `<option value="${k}">${esc(FL[k].name)}</option>`).join('');
          if (tg.includes(keep)) tsel.value = keep;
          tsel.dataset.tg = tg.join();
        }
        if (!tg.length && rrep.checked) $('input[name=flmode][value=update]', el).checked = true;
        rrep.disabled = !tg.length || running;
        const w = flWanted();
        $('[data-flhiram]', el).style.display = cardFlavor === 'hiram' || w === 'hiram' ? '' : 'none';
        // procedura guidata della sostituzione: le righe «prima» vanno spuntate tutte
        const box = $('[data-flsteps]', el), key = flMode() === 'replace' ? cardFlavor + '>' + w : '';
        if (key !== flStepsKey) {
          flStepsKey = key;
          if (!key) box.innerHTML = '';
          else {
            const st = flSteps(cardFlavor, w);
            box.innerHTML = '<b>Procedura guidata: prima di caricare il nuovo firmware</b>' +
              '<ol>' + st.before.map(t => `<li><label><input type="checkbox" data-flstep> ${esc(t)}</label>${FLSI.has(t) ? ib(FLSI.get(t)) : ''}</li>`).join('') + '</ol>' +
              '<b>Dopo il caricamento</b><ol>' + st.after.map(t => `<li>${esc(t)}</li>`).join('') + '</ol>';
            $$('[data-flstep]', box).forEach(x => x.addEventListener('change', refresh));
          }
          box.style.display = key ? '' : 'none';
        }
        // 4.60: il firmware di servizio si carica durante la procedura, prima che le righe siano tutte spuntate
        stepsOk = (fw && fw.flavor === 'service') || $$('[data-flstep]', box).every(x => x.checked);
        $$('[data-flstep]', box).forEach(x => { x.disabled = running; });
        $('[data-fltarget]', el).disabled = flMode() !== 'replace' || running;
        $('[data-flhint]', el).textContent = flMode() === 'reload' ? FLS.reloadHint : flMode() === 'update'
          ? `Al passo 1 scegli ${FL[w].file}. Canali e impostazioni restano in questa scheda.`
          : `Al passo 1 scegli ${FL[w].file}. Dopo la sostituzione la radio si gestisce dalla scheda «${FL[w].card}».`;
        // «Ricarica»: la radio va messa a mano in modalità di aggiornamento
        if (flMode() === 'reload') { const man = $('input[name=btmode][value=manual]', el); if (man && !man.checked) man.checked = true; }
        if (flMode() === 'update' && !tg.length) $('[data-flhint]', el).textContent += ' ' + FLS.noSwapFerrite;
        else if (flMode() === 'update' && !ferLike(cardFlavor) && !rt950exp) $('[data-flhint]', el).textContent += ' ' + FLS.noToFerrite;
      }
      const ok = fw && fw.valid && fl.ok && stepsOk && sel.value && $('[data-confirm]', el).checked && typedOk && (!fw.warnings || $('[data-acceptwarn]', el).checked) &&
        (!rt85 || !!$('[data-thpower]', el).value);
      // 4.102: a lavoro finito il pulsante è «Torna alla gestione del firmware» e resta sempre premibile
      $('[data-ok]', el).disabled = $('[data-ok]', el).dataset.back ? running : !ok || running;
      $('[data-ident]', el).disabled = !sel.value || running || k === 'dm1701' || k === 'sgl';
      $('[data-fullcopy]', el).style.display = k === 'bj9000' ? '' : 'none';
      $('[data-fcbtn]', el).disabled = !sel.value || running;
      $('[data-rt950exp]', el).style.display = rt950exp ? '' : 'none';
      $('[data-frbtn]', el).disabled = !sel.value || running;
      $('[data-fpbtn]', el).disabled = !sel.value || running || !(fw && fw.ffwParts);
      // 4.58: le parti del file .ffw solo dove c'entra Ferrite (la sua scheda, o il passaggio a Ferrite)
      $('[data-fpbtn]', el).style.display = cardFlavor && !ferLike(flWanted()) ? 'none' : '';
      $('[data-fpi]', el).style.display = $('[data-fpbtn]', el).style.display;
      // 4.66: con Hiram il pulsante e i suoi testi nominano Hiram
      $('[data-fpbtn]', el).textContent = hiramCtx() ? FLSH.btnParts : '🧩 Ferrite: scrivi le parti del file .ffw…';
      $('[data-fpneed]', el).textContent = FX('partsNeed', hiramCtx());
      $('[data-cxbtn]', el).disabled = running || !(rt950copy && rt950copy.ok);
      $('[data-ssbox]', el).style.display = ferLike(cardFlavor) || (cardFlavor && ferLike(flWanted())) ? '' : 'none';
      $('[data-ssbtn]', el).disabled = !sel.value || running;
      // 4.76: lingua di BARA, nella scheda BARA e nel passaggio verso BARA
      if (cardFlavor) {
        $('[data-baralang]', el).style.display = cardFlavor === 'bara' || flWanted() === 'bara' ? '' : 'none';
        $('[data-blpack]', el).disabled = !sel.value || running;
        for (const x of ['[data-bllist]', '[data-blget]', '[data-blfile]', '[data-blsel]']) $(x, el).disabled = running;
        $('[data-blstat]', el).style.display = baraLang && fw && fw.sha256 === baraLang.sha ? '' : 'none';
      }
      // 4.62: perché il pulsante delle parti è spento (prova D.2 del 15/12/2026)
      $('[data-fpneed]', el).style.display = $('[data-fpbtn]', el).style.display !== 'none' && !(fw && fw.ffwParts) ? '' : 'none';
      // 4.60: stato della copia intera controllata dal programma
      $('[data-cpbtn]', el).disabled = running;
      $('[data-cpstat]', el).textContent = !rt950copy ? (cardFlavor && cardFlavor !== 'orig' ? FLS.cNoneAlt : FLS.cNone) : !rt950copy.ok ? FLS.cBad : rt950copy.pending && !ferLike(cardFlavor) ? FX('cPending', hiramCtx()) : rt950copy.restored ? FLS.cRestored : FLS.cOk;
      const cpf = $('[data-cpfrom]', el);
      cpf.style.display = rt950copy && rt950copy.ok ? '' : 'none';
      cpf.className = rt950copy && rt950copy.from === 'orig' ? 'note' : 'fwwarn';
      cpf.textContent = rt950copy && rt950copy.ok ? (rt950copy.from === 'orig' ? '✔ ' : '⚠ ') + copyFromText(rt950copy.from) : '';
      $('[data-cppath]', el).textContent = rt950copy ? rt950copy.path : '';
    };
    $$('input,select', el).forEach(x => x.addEventListener('change', refresh));
    // cambiando porta l'esito dell'identificazione precedente non vale più
    sel.addEventListener('change', () => {
      identified = null;
      const res = $('[data-identres]', el);
      res.className = 'note';
      res.textContent = 'la radio viene comunque identificata all\'avvio dell\'aggiornamento';
    });
    $('[data-typed]', el).addEventListener('input', refresh);

    const showFw = (r) => {
      fw = r.firmware;
      const card = $('[data-fwcard]', el);
      const icon = { ok: '✔', warn: '⚠', bad: '✖' };
      card.style.display = '';
      card.className = 'fwcard ' + (!fw.valid ? 'bad' : fw.warnings ? 'warn' : 'ok');
      // radio della scheda d'origine diversa da quella indicata dal file
      const other = radioKind && fw.models && fw.models.length ? !fw.models.includes(radioKind) : expect && fw.kind !== expect;
      card.innerHTML = `<div class="fwtitle">${fw.valid ? (fw.warnings ? '⚠' : '✅') : '❌'} <b>${esc(fw.name)}</b>
          ${fw.version ? `<span class="tag">${esc(fw.version)}</span>` : ''}${fw.date ? `<span class="tag">${esc(fw.date)}</span>` : ''}</div>
        <div class="note">Per: <b>${esc(fw.target)}</b>${fw.hw ? ' · ' + esc(fw.hw) : ''}</div>
        ${other ? `<div class="fwbad">Attenzione: questo firmware è per ${esc(fw.target)}, non per ${esc(radioName())} (la radio della scheda da cui hai aperto questa finestra).</div>` : ''}
        <div class="note">${esc(fmtSize(fw.size))} · da ${esc(fw.origin)}${fw.saved ? ' · copia salvata in ' + esc(fw.saved) : ''}</div>
        <div class="note">SHA-256 ${esc(fw.sha256)}</div>
        <ul class="fwchecks">${fw.checks.map(c => `<li class="${c.level}"><span>${icon[c.level]}</span> ${esc(c.text)}</li>`).join('')}</ul>
        ${r.skipped && r.skipped.length ? `<div class="note">File non usati: ${esc(r.skipped.join('; '))}</div>` : ''}
        ${!fw.valid ? '<p style="margin:6px 0 0"><b>Questo file non può essere inviato alla radio.</b></p>' : ''}`;
      $('[data-acceptwarn]', el).checked = false;
      $('[data-confirm]', el).checked = false;
      $('[data-typed]', el).value = '';
      $('[data-thpower]', el).value = '';
      refresh();
      // copia di sicurezza: la radio indicata dal file, se non si è partiti da una scheda
      const pre = (fw.models || []).find(id => id === radioKind) || (fw.models || [])[0];
      for (const s of ['[data-bfmodel]', '[data-btmodel]']) {
        const x = $(s, el);
        if (pre && x && [...x.options].some(o => o.value === pre) && !(radioKind && [...x.options].some(o => o.value === radioKind))) x.value = pre;
      }
    };
    const loadFw = async (req) => {
      try {
        const r = await Firmware.load(req);
        if (r) showFw(r);
      } catch (e) { reportError(e); }
    };
    $('[data-file]', el).onclick = () => loadFw({ source: 'file' });
    $('[data-down]', el).onclick = () => {
      const u = $('[data-url]', el).value.trim();
      if (!u) { toast('Scrivi l\'indirizzo del firmware.', true); return; }
      loadFw({ source: 'url', url: u });
    };
    $('[data-url]', el).addEventListener('keydown', e => { if (e.key === 'Enter') $('[data-down]', el).click(); });

    const loadInfo = async () => {
      try { const i = await api('fw/info', {}, { quiet: true }); rt950exp = !!i.rt950exp; rt950copy = i.rt950copy || null; } catch (e) { rt950exp = false; rt950copy = null; }
    };
    const loadPorts = async () => {
      const r = await api('cable/ports', {}, { quiet: true });
      settings = r.settings || {};
      // 4.51: le funzioni sperimentali della RT-950 Pro compaiono solo in una versione di prova
      await loadInfo();
      refresh(); // 4.59: le destinazioni di «Sostituisci» dipendono da questa risposta
      const cur = sel.value || (kind() === 'anc' ? settings.bajPort : kind() === 'rh5' ? settings.k67Port || settings.genPort : settings.genPort) || settings.bajPort;
      sel.innerHTML = r.ports.map(p => `<option value="${esc(p.name)}">${esc(portLabel(p))}</option>`).join('');
      if (r.ports.some(p => p.name === cur)) sel.value = cur;
      if (!r.ports.length) sel.innerHTML = '<option value="">nessuna porta trovata: collega il cavo e premi Aggiorna</option>';
      refresh();
    };
    loadPorts().then(() => {
      $('[data-url]', el).value = settings.fwURL || '';
      $('[data-baud]', el).value = String(settings.fwBaud === 57600 ? 57600 : 115200);
      $('[data-backup]', el).checked = !settings.fwNoBackup;
      $('[data-bfbk]', el).checked = !settings.fwNoBackup;
      $('[data-btbk]', el).checked = !settings.fwNoBackup;
    }).catch(reportError);
    $('[data-refresh]', el).onclick = () => loadPorts().catch(reportError);

    // ---------------------------------------------------------- operazioni in background
    const poll = (onDone, onTick) => {
      const tick = async () => {
        let st;
        try { st = await api('cable/status', {}, { quiet: true }); } catch (e) { timer = setTimeout(tick, 500); return; }
        if (onTick) onTick(st);
        if (st.state === 'running') { timer = setTimeout(tick, 250); return; }
        onDone(st);
      };
      tick();
    };

    $('[data-ident]', el).onclick = async () => {
      const res = $('[data-identres]', el);
      try {
        running = true; refresh();
        res.className = 'note'; res.textContent = 'Identificazione in corso: accendi la radio…';
        await api('fw/identify', { port: sel.value }, { quiet: true });
        poll(st => {
          running = false;
          if (st.state === 'done') {
            identified = st.result;
            res.className = 'fwok';
            res.textContent = `✔ Risponde al protocollo ${st.result.proto || 'Bajeton BT-11'} su ${st.result.port} — identificativo «${st.result.id}»`;
          } else {
            identified = null;
            res.className = 'fwbad';
            res.textContent = '✖ ' + (st.error || 'Identificazione non riuscita');
          }
          refresh();
        });
      } catch (e) { running = false; refresh(); res.textContent = ''; reportError(e); }
    };

    const setNotes = (notes) => {
      const ul = $('[data-notes]', el);
      ul.style.display = notes && notes.length ? '' : 'none';
      ul.innerHTML = (notes || []).map(x => '<li>' + esc(x) + '</li>').join('');
    };
    const showLog = (log) => {
      const pre = $('[data-log]', el);
      const atEnd = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 4;
      pre.textContent = (log || []).join('\n');
      if (atEnd) pre.scrollTop = pre.scrollHeight;
    };
    const tick = (st) => {
      $('[data-phase]', el).textContent = st.phase || '';
      const pct = st.total ? Math.round(st.done * 100 / st.total) : 0;
      $('[data-bar]', el).style.width = pct + '%';
      $('[data-msg]', el).textContent = (st.msg || '') + (st.total > 1 ? ` ${pct}%` : '');
      showLog(st.log);
      const no = $('[data-no]', el);
      no.disabled = !st.canStop;
      no.textContent = 'Interrompi';
      $('[data-foot]', el).textContent = st.state === 'running' && !st.canStop ? 'Non spegnere la radio e non scollegare il cavo!' : '';
    };
    const done = (st) => {
      running = false;
      tick(st);
      const ok = st.state === 'done';
      const fin = $('[data-final]', el);
      fin.style.display = '';
      $('[data-bar]', el).classList.toggle('err', !ok);
      if (ok && st.result && st.result.fullRestore) {
        // 4.51 (sperimentale): ripristino della copia intera
        const fr = st.result.fullRestore;
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = 'Ripristino completato';
        fin.innerHTML = '✅ <b>Copia intera riportata nella radio.</b> ' + esc('Blocchi scritti e verificati: ' + fr.written + '; già uguali: ' + fr.same + '.') +
          '<br><span class="note">' + esc('La memoria che c\'era prima è salvata in: ' + fr.before) + '<br>Ora carica di nuovo nella radio il firmware normale.</span>' +
          (fr.noSave ? '<br><b>' + esc(FLS.noReboot) + '</b>' : '');
        loadInfo().then(refresh);
      } else if (ok && st.result && st.result.ssb) {
        // 4.66: modulo SSB consegnato alla radio (Ferrite, Hiram)
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = FLSH.ssbTitle;
        fin.textContent = '✅ ' + (st.result.already ? FLSH.ssbHad : FLSH.ssbDone);
      } else if (ok && st.result && st.result.baraPack) {
        // 4.76: testi della lingua di BARA scritti dalla radio
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = FLS.blTitle;
        fin.textContent = '✅ ' + (st.result.noNeed ? FLS.blNoNeed : st.result.already ? FLS.blHad : FLS.blDone);
      } else if (ok && st.result && st.result.ferriteParts) {
        // 4.51 (sperimentale): parti di Ferrite nella memoria esterna
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = 'Parti scritte';
        fin.innerHTML = (st.result.hiram ? '✅ <b>Parti di Hiram scritte e verificate.</b>' : '✅ <b>Parti di Ferrite scritte e verificate.</b>') + ' La radio si riavvia da sola con i suoi testi e il suo logo.';
      } else if (ok && st.result && st.result.fullCopy) {
        // 4.49: copia intera della memoria della RT-950 Pro (nessun firmware scritto)
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = 'Copia completata';
        fin.innerHTML = '✅ <b>Copia intera della memoria salvata.</b> ' + esc('File: ' + st.result.fullCopy) +
          '<br><span class="note">Conserva questo file: è la copia di questa radio e non va usata su un\'altra. Ora carica di nuovo nella radio il firmware normale.</span>';
        loadInfo().then(refresh);
      } else if (ok) {
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = 'Aggiornamento completato';
        fin.innerHTML = '✅ <b>Aggiornamento del firmware completato.</b> Scollega il cavo, spegni e riaccendi la radio e controlla la versione all\'accensione.' +
          (cardFlavor && fw && fw.kind === 'bj9000' && FL[fw.flavor] && fw.flavor !== cardFlavor ? '<br><b>' + esc(`Ora la radio ha ${FL[fw.flavor].name}: per i canali e le impostazioni usa la scheda «${FL[fw.flavor].card}».`) + '</b>' : '') +
          (cardFlavor && fw && fw.kind === 'bj9000' && FL[fw.flavor] && fw.flavor !== cardFlavor ? '<br><b>Passi successivi</b><ol>' + flSteps(cardFlavor, fw.flavor).after.map(t => `<li>${esc(t)}</li>`).join('') + '</ol>' : '') +
          (st.result && st.result.backup ? '<br><span class="note">Se canali o impostazioni fossero cambiati, scrivi nella radio la copia salvata prima dell\'aggiornamento.</span>' : '');
      } else {
        fin.innerHTML = (st.state === 'cancelled' ? '⏹ ' : '❌ ') + esc(st.error || 'Operazione non riuscita');
      }
      setNotes(st.notes);
      $('[data-msg]', el).textContent = '';
      $('[data-foot]', el).textContent = '';
      const no = $('[data-no]', el);
      no.textContent = 'Chiudi'; no.disabled = false; no.classList.remove('primary');
      const okb = $('[data-ok]', el);
      okb.style.display = '';
      okb.textContent = FLS.back;
      okb.disabled = false;
      okb.dataset.back = ok ? 'ok' : '1';
      if (ok) { const x = document.createElement('div'); x.className = 'note'; x.style.marginTop = '6px'; x.textContent = FLS.stay; fin.appendChild(x); }
      setTimeout(() => { if (!running) okb.focus(); }, 30);
      // 4.76: dopo il firmware di una lingua di BARA scelta qui, i suoi testi (la radio riparte da sola)
      if (ok && baraLang && baraLang.pack && fw && fw.sha256 === baraLang.sha && !(st.result && (st.result.baraPack || st.result.fullCopy || st.result.fullRestore || st.result.ssb || st.result.ferriteParts))) {
        const port = sel.value;
        baraLang = Object.assign({}, baraLang, { pack: false });
        baraChained = true;
        runExp('fw/bara/pack', { port, wait: true });
        setNotes([FLS.blAuto]);
      } else if (baraChained) {
        // il firmware è già nella radio: se i testi non sono andati, si possono scrivere dopo
        baraChained = false;
        if (!ok) { const x = document.createElement('div'); x.className = 'note'; x.textContent = FLS.blLater; fin.appendChild(x); }
      }
    };

    $('[data-no]', el).onclick = async () => {
      if (!running) { close(); return; }
      try { await api('cable/cancel', {}, { quiet: true }); } catch (e) { reportError(e); }
    };
    $('[data-ok]', el).onclick = async () => {
      const okb = $('[data-ok]', el);
      if (okb.dataset.back) {
        const wasOk = okb.dataset.back === 'ok';
        delete okb.dataset.back;
        okb.textContent = '⬆ Avvia aggiornamento';
        $('[data-setup]', el).style.display = ''; $('[data-run]', el).style.display = 'none';
        const no = $('[data-no]', el); no.textContent = 'Chiudi'; no.classList.remove('primary');
        // dopo un passo riuscito le conferme si danno di nuovo: il passo dopo è un'altra operazione
        if (wasOk) { $('[data-confirm]', el).checked = false; $('[data-acceptwarn]', el).checked = false; $('[data-typed]', el).value = ''; }
        refresh();
        // lo stato della copia intera (fatta, ripristinata) può essere cambiato con il passo appena finito
        loadInfo().then(refresh);
        return;
      }
      if (running || !fw) return;
      const k = fw.kind;
      const base = { port: sel.value, card: cardFlavor, sha256: fw.sha256, confirmModel: $('[data-confirm]', el).checked, acceptWarnings: $('[data-acceptwarn]', el).checked };
      let req, how;
      if (k === 'bf') {
        const auto = bfmode() === 'auto';
        req = Object.assign(base, { mode: bfmode(), backup: auto && bfModels.length > 0 && $('[data-bfbk]', el).checked, model: $('[data-bfmodel]', el).value, confirmText: $('[data-typed]', el).value });
        how = auto ? 'La radio accesa verrà portata nel caricatore' + (req.backup ? ' dopo averne salvato una copia dei canali' : '') + '.\n'
          : 'La radio deve essere già nel caricatore (accesa tenendo premuto il PTT, schermo spento).\n';
      } else if (isBoot(k)) {
        const auto = btmode() === 'auto';
        req = Object.assign(base, { mode: btmode(), backup: auto && +($('[data-btbackup]', el).dataset.n || 0) > 0 && $('[data-btbk]', el).checked,
          model: $('[data-btmodel]', el).value, confirmText: $('[data-typed]', el).value });
        how = auto ? 'La radio accesa verrà portata nel caricatore' + (req.backup ? ' dopo averne salvato una copia dei canali' : '') + '.\n'
          : 'La radio deve essere già nel caricatore (' + htmlText(BOOT[k].manual) + ').\n';
      } else if (k === 'k5') {
        req = Object.assign(base, { mode: 'manual' });
        how = 'La radio deve essere nel caricatore (spenta e riaccesa tenendo premuto il PTT: torcia accesa, schermo spento).\n';
      } else if (k === 'th8600') {
        req = Object.assign(base, { mode: 'manual', confirmText: $('[data-typed]', el).value, power: fw.power ? $('[data-thpower]', el).value : '' });
        how = (fw.power ? `Potenza scelta: ${req.power.replace('W', ' W')}. La radio deve essere già in modalità di aggiornamento (accesa tenendo premuti PTT e P1: indicatore verde).`
          : 'La radio deve essere già in modalità di aggiornamento (indicatore verde).') + ' Se l\'invio si interrompe non accenderla normalmente: ripeti subito l\'aggiornamento.\n';
      } else if (k === 'sgl') {
        req = Object.assign(base, { mode: 'manual', confirmText: $('[data-typed]', el).value });
        how = 'La radio deve essere collegata via USB e accesa nella modalità di aggiornamento (schermo spento).\n';
      } else if (k === 'dm1701') {
        req = Object.assign(base, { mode: 'manual', confirmText: $('[data-typed]', el).value });
        how = 'La radio deve essere collegata via USB e accesa nel caricatore (tenendo premuti il PTT e il tasto sopra il PTT).\n';
      } else if (k === 'rt890') {
        req = Object.assign(base, { mode: 'manual', confirmText: $('[data-typed]', el).value });
        how = 'La radio deve essere nel caricatore (spenta e riaccesa tenendo premuti i due tasti laterali, schermo spento).\n';
      } else if (k === 'tdh') {
        req = Object.assign(base, { mode: 'manual', confirmText: $('[data-typed]', el).value });
        how = 'Dopo l\'avvio spegni la radio e riaccendila tenendo premuto il PTT (il programma la aspetta per 60 secondi).\n';
      } else if (k === 'rh5') {
        req = Object.assign(base, { mode: 'update', baud: +$('[data-rhbaud]', el).value });
        how = 'La radio deve essere già in modalità aggiornamento.\n';
      } else {
        const rec = mode() !== 'update';
        req = Object.assign(base, { mode: mode(), baud: +$('[data-baud]', el).value, backup: !rec && $('[data-backup]', el).checked,
          skipIdentify: !rec && $('[data-skip]', el).checked, confirmText: $('[data-typed]', el).value });
        how = is8300() ? 'La radio deve essere già in modalità aggiornamento (spenta e riaccesa tenendo premuti insieme i due tasti PTT laterali).\n'
          : rec ? 'Modalità di recupero: dopo aver premuto «Aggiorna», porta subito la radio in modalità aggiornamento.\n'
          : 'La radio verrà prima identificata' + (req.skipIdentify ? ' (identificazione saltata su tua richiesta)' : '') + (req.backup ? ' e ne verrà salvata una copia' : '') + '; poi verrà portata in modalità aggiornamento.\n';
      }
      // 4.78: un passaggio che usa la copia intera, con una copia non fatta con l'originale: lo dice prima
      if (cardFlavor && flMode() === 'replace' && (ferLike(cardFlavor) || ferLike(flWanted())) && rt950copy && rt950copy.ok && !(await copyFromConfirm(rt950copy.from))) return;
      const what = `${fw.name}${fw.version ? ' (' + fw.version + ')' : ''}`;
      const c = await chooseDlg('Conferma l\'aggiornamento del firmware',
        `Vuoi installare ${what} nella ${shownTarget(kind())} collegata a ${req.port}?\n` + how +
        'Durante l\'aggiornamento non spegnere la radio e non scollegare il cavo.',
        [{ id: 'no', label: 'Annulla' }, { id: 'ok', label: 'Aggiorna', primary: true }]);
      if (c !== 'ok') return;
      try {
        running = true;
        $('[data-setup]', el).style.display = 'none'; $('[data-run]', el).style.display = '';
        $('[data-final]', el).style.display = 'none';
        $('[data-bar]', el).classList.remove('err');
        $('[data-bar]', el).style.width = '0%';
        $('[data-log]', el).textContent = '';
        setNotes([]);
        okb.disabled = true;
        $('[data-no]', el).classList.remove('primary');
        await api('fw/start', req, { quiet: true });
        poll(done, tick);
      } catch (e) {
        running = false;
        $('[data-setup]', el).style.display = ''; $('[data-run]', el).style.display = 'none';
        $('[data-no]', el).textContent = 'Chiudi';
        refresh();
        reportError(e);
      }
    };
    // 4.49: copia intera della memoria (solo lettura) della RT-950 Pro con il firmware di servizio «Backup & Restore»
    $('[data-fcbtn]', el).onclick = async () => {
      if (running || !sel.value) return;
      const c = await chooseDlg('Copia intera della memoria',
        `Vuoi leggere l'intera memoria (4 MiB) della Radtel RT-950 Pro collegata a ${sel.value} e salvarla in un file?\n` +
        'Prima carica nella radio, da questa finestra, il firmware di servizio «Backup & Restore» di nicsure (rt950pro_flash_backup_restore.btf) e lascia la radio accesa.\n' +
        'La copia dura alcuni minuti e non scrive niente nella radio. Alla fine carica di nuovo il firmware normale.',
        [{ id: 'no', label: 'Annulla' }, { id: 'ok', label: 'Avvia la copia', primary: true }]);
      if (c !== 'ok') return;
      try {
        running = true;
        $('[data-setup]', el).style.display = 'none'; $('[data-run]', el).style.display = '';
        $('[data-final]', el).style.display = 'none';
        $('[data-bar]', el).classList.remove('err');
        $('[data-bar]', el).style.width = '0%';
        $('[data-log]', el).textContent = '';
        setNotes([]);
        $('[data-ok]', el).disabled = true;
        $('[data-no]', el).classList.remove('primary');
        await api('fw/fullcopy', { port: sel.value, card: cardFlavor }, { quiet: true });
        poll(done, tick);
      } catch (e) {
        running = false;
        $('[data-setup]', el).style.display = ''; $('[data-run]', el).style.display = 'none';
        $('[data-no]', el).textContent = 'Chiudi';
        refresh();
        reportError(e);
      }
    };
    // 4.51 (sperimentali, solo nelle versioni di prova): avvio comune dei due lavori
    const runExp = async (name, req) => {
      try {
        running = true;
        $('[data-setup]', el).style.display = 'none'; $('[data-run]', el).style.display = '';
        $('[data-final]', el).style.display = 'none';
        $('[data-bar]', el).classList.remove('err');
        $('[data-bar]', el).style.width = '0%';
        $('[data-log]', el).textContent = '';
        setNotes([]);
        $('[data-ok]', el).disabled = true;
        $('[data-no]', el).classList.remove('primary');
        await api(name, req, { quiet: true });
        poll(done, tick);
      } catch (e) {
        running = false;
        $('[data-setup]', el).style.display = ''; $('[data-run]', el).style.display = 'none';
        $('[data-no]', el).textContent = 'Chiudi';
        refresh();
        reportError(e);
      }
    };
    // 4.60: tasto «i»: apre e chiude una breve spiegazione sotto la riga
    el.addEventListener('click', ev => {
      const b = ev.target.closest && ev.target.closest('[data-i]');
      if (!b) return;
      ev.preventDefault();
      const host = b.closest('li') || b.parentElement, old = $('.ibanner', host);
      if (old) { old.remove(); return; }
      const d = document.createElement('div');
      d.className = 'ibanner';
      d.textContent = (b.dataset.i === 'baralang' ? FLS.blInfo : b.dataset.i === 'ssb' ? FLSH.ssbInfo : b.dataset.i === 'parts' && hiramCtx() ? FLSH.iParts : FLI[b.dataset.i]) || '';
      if (b.dataset.i === 'ssb') {
        // 4.68: riga a parte (un nodo di testo suo, così ha la sua traduzione)
        const x = document.createElement('div');
        x.textContent = FLSH.ssbLost;
        d.appendChild(x);
      }
      host.appendChild(d);
    });
    // 4.61: collegamenti alle pagine degli autori, firmware di servizio dal deposito pubblico, copia del registro
    el.addEventListener('click', ev => {
      const a = ev.target.closest && ev.target.closest('a[data-ext]');
      if (!a) return;
      ev.preventDefault();
      Info.open(a.getAttribute('href'));
    });
    if ($('[data-svcget]', el)) $('[data-svcget]', el).onclick = () => {
      if (running) return;
      $('[data-url]', el).value = SVCURL;
      $('[data-down]', el).click();
    };
    $('[data-logcopy]', el).onclick = async () => {
      const t = $('[data-log]', el).textContent, out = $('[data-logcopied]', el);
      try { await navigator.clipboard.writeText(t); }
      catch (e) {
        const ta = document.createElement('textarea');
        ta.value = t; document.body.appendChild(ta); ta.select();
        try { document.execCommand('copy'); } finally { ta.remove(); }
      }
      out.textContent = FLS.logCopied;
      setTimeout(() => { out.textContent = ''; }, 2500);
    };
    $('[data-cpbtn]', el).onclick = async () => {
      if (running) return;
      try {
        rt950copy = await api('fw/fullcopy/pick', {}, { quiet: true }); refresh();
        // 4.78: di una copia indicata a mano il programma non conosce l'origine: la chiede una volta
        if (rt950copy && rt950copy.ok && !rt950copy.from) {
          const o = await chooseDlg(FLS.cFromTitle, FLS.cFromAsk, [{ id: 'orig', label: FLS.cFromBtnOrig, primary: true }, { id: 'other', label: FLS.cFromBtnOther }, { id: 'dunno', label: FLS.cFromBtnDunno }]);
          if (o === 'orig' || o === 'other') { rt950copy = await api('fw/fullcopy/origin', { from: o }, { quiet: true }); refresh(); }
        }
      } catch (e) { reportError(e); }
    };
    $('[data-ssbtn]', el).onclick = async () => {
      if (running || !sel.value) return;
      const c = await chooseDlg(FLSH.ssbTitle, FLSH.ssbAsk, [{ id: 'no', label: 'Annulla' }, { id: 'ok', label: 'Continua', primary: true }]);
      if (c !== 'ok') return;
      let pick;
      try { pick = await api('fw/ssb/pick', {}, { busyText: 'Lettura del file…' }); } catch (e) { reportError(e); return; }
      if (!pick || !pick.path) return;
      runExp('fw/ssb', { port: sel.value });
    };
    $('[data-cxbtn]', el).onclick = async () => {
      if (running) return;
      try { const r = await api('fw/fullcopy/export', {}); if (r && r.to) toast('Esportato: ' + r.to); } catch (e) { reportError(e); }
    };
    $('[data-frbtn]', el).onclick = async () => {
      if (running || !sel.value) return;
      let pick;
      try { pick = await api('fw/fullrestore/pick', {}, { busyText: 'Lettura del file…' }); } catch (e) { reportError(e); return; }
      if (!pick || !pick.path) return;
      if (!(await copyFromConfirm(pick.from || ''))) return; // 4.78
      const c = await chooseDlg(FLS.dlgRestore,
        `Stai per riscrivere TUTTA la memoria della Radtel RT-950 Pro collegata a ${sel.value}, taratura di fabbrica compresa, con il file:\n${pick.path}\n` +
        'La radio deve avere caricato il firmware di servizio «Backup & Restore» di nicsure ed essere accesa.\n' +
        'Usa SOLO la copia fatta da questa stessa radio: con la copia di un\'altra radio la radio resta starata o non parte.\n' +
        'Prima di scrivere il programma salva la memoria che c\'è ora; poi scrive solo i blocchi diversi e li rilegge uno per uno. Durante la scrittura non spegnere, non scollegare e non chiudere il programma.',
        [{ id: 'no', label: 'Annulla', primary: true }, { id: 'ok', label: 'Continua' }]);
      if (c !== 'ok') return;
      const typed = await promptDlg(FLS.dlgRestore, 'Per confermare scrivi ' + pick.word, '');
      if (typed == null) return;
      let force = '';
      const f = await chooseDlg(FLS.dlgRestore,
        'Se la taratura di fabbrica della radio è diversa da quella del file, il ripristino si ferma senza scrivere niente (è il segno che la copia non è di questa radio).\n' +
        'Solo se sei sicuro che la copia è di QUESTA radio e la taratura è stata cambiata da un altro firmware, puoi chiedere di proseguire lo stesso.',
        [{ id: 'stop', label: 'Fermati se la taratura è diversa', primary: true }, { id: 'force', label: 'Prosegui anche con la taratura diversa…' }]);
      if (f == null) return;
      if (f === 'force') {
        force = await promptDlg(FLS.dlgRestore, 'Per confermare scrivi ' + pick.forceWord, '');
        if (force == null) return;
      }
      runExp('fw/fullrestore', { port: sel.value, path: pick.path, sha256: pick.sha256, typed, force });
    };
    $('[data-fpbtn]', el).onclick = async () => {
      if (running || !sel.value || !(fw && fw.ffwParts)) return;
      const hir = fw.flavor === 'hiram';
      const c = await chooseDlg(FX('dlgParts', hir),
        (hir ? `Stai per scrivere nella memoria esterna della Radtel RT-950 Pro collegata a ${sel.value} le ${fw.ffwParts} parti del file di aggiornamento di Hiram (testi, logo, caratteri).\n` +
        'Prima carica il firmware di Hiram con «Avvia aggiornamento» e aspetta che la radio sia ripartita con Hiram: il programma la aspetta fino a 45 secondi.\n'
        : `Stai per scrivere nella memoria esterna della Radtel RT-950 Pro collegata a ${sel.value} le ${fw.ffwParts} parti del file di aggiornamento di Ferrite (testi, logo, caratteri).\n` +
        'Prima carica il firmware di Ferrite con «Avvia aggiornamento» e aspetta che la radio sia ripartita con Ferrite: il programma la aspetta fino a 45 secondi.\n') +
        'Si scrivono solo le zone previste per le parti, mai la taratura; ogni parte viene riletta e confrontata. Durante la scrittura non spegnere e non scollegare.',
        [{ id: 'no', label: 'Annulla', primary: true }, { id: 'ok', label: 'Continua' }]);
      if (c !== 'ok') return;
      const typed = await promptDlg(FX('dlgParts', hir), 'Per confermare scrivi ' + (hir ? 'HIRAM' : 'FERRITE'), '');
      if (typed == null) return;
      runExp('fw/ferrite/parts', { port: sel.value, typed });
    };
    // 4.76: lingua di BARA: elenco dalla pagina dell'autore, scaricamento controllato, testi nella radio
    if ($('[data-bllist]', el)) {
      $('[data-bllist]', el).onclick = async () => {
        if (running) return;
        let r;
        try { r = await api('fw/bara/langs', {}, { busyText: 'Scaricamento del firmware…' }); } catch (e) { reportError(e); return; }
        const bs = $('[data-blsel]', el);
        bs.innerHTML = r.langs.map(l => `<option value="${esc(l.code)}">${esc(l.name)} — BARA ${esc(r.version)}</option>`).join('');
        const mine = (I18N.lang || 'it').slice(0, 2);
        if (r.langs.some(l => l.code === mine)) bs.value = mine;
        bs.style.display = ''; $('[data-blget]', el).style.display = '';
      };
      $('[data-blget]', el).onclick = async () => {
        if (running || !$('[data-blsel]', el).value) return;
        let r;
        try { r = await api('fw/bara/get', { lang: $('[data-blsel]', el).value }, { busyText: 'Scaricamento del firmware…' }); } catch (e) { reportError(e); return; }
        if (r.fw && r.fw.state === 'choose') r.fw = await api('fw/pick', { index: 0 });
        baraLang = { sha: r.fw.firmware.sha256, pack: !!r.pack, name: r.name, version: r.version };
        $('[data-blwhich]', el).textContent = `${r.name} — BARA ${r.version}`;
        showFw(r.fw);
      };
      $('[data-blfile]', el).onclick = async () => {
        if (running) return;
        try { const r = await api('fw/bara/pack/pick', {}, { busyText: 'Lettura del file…' }); if (r && r.path) toast(r.path); } catch (e) { reportError(e); }
      };
      $('[data-blpack]', el).onclick = async () => {
        if (running || !sel.value) return;
        const c = await chooseDlg(FLS.blTitle, FLS.blAsk, [{ id: 'no', label: 'Annulla' }, { id: 'ok', label: 'Continua', primary: true }]);
        if (c !== 'ok') return;
        runExp('fw/bara/pack', { port: sel.value });
      };
    }
    refresh();
  },
};

function fmtSize(n) {
  if (n >= 1048576) return (n / 1048576).toFixed(2).replace('.', ',') + ' MB';
  if (n >= 1024) return (n / 1024).toFixed(1).replace('.', ',') + ' KB';
  return n + ' byte';
}
