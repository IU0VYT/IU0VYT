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
    const PROTO = {
      anc: 'quello del programma originale «BinTe ANC Bootloader» V1.1',
      bf: 'quello del programma originale «BF Upgrade Tool for TFT 330L Series» (KDH Bootloader V1.0)',
      rh5: 'quello del programma originale di aggiornamento della 5RH Pro (Radio.exe)',
      kdhx: 'quello del programma originale «Baofeng Bootloader Pro» (per le Radtel «JJCC Bootloader Pro», stesso programma con la piattaforma JJCC)',
      bj9000: 'quello del programma originale «BJ9000_EnUPDATE» (BJ9000_UPDATE_V02)',
      kdh9g: 'quello del programma originale «Bootloader_BaudRate38400» della UV-9G',
      btu: 'quello del programma originale «Radtel Bootload Tools» (caricatore KDH V1.0, presentazione «PROGRAMBT80U»)',
      k5: 'quello del caricatore della UV-K5 documentato dai programmi liberi k5prog e uvtools, riscritto da zero',
      th8600: 'quello del programma originale «RA89-update-software» di Retevis («TH8600-UpDAta Soft» 2.3)',
      th8600rt85: 'quello del programma originale «RT85 10W_5W_UpData» di Retevis («TH8600-UpDAta Soft» 2.1)',
      tdh: 'quello dei programmi originali «H8_IAP» di TIDRADIO e «RT730 Update tool» di Radtel (documentato da nicsure, TD-H3-Engineering), riscritto da zero',
      rt890: 'quello del caricatore della RT-890 documentato dal programma libero «rt_890_flasher» di JuantAldea, riscritto da zero',
      dm1701: 'quello del caricatore DFU della DM-1701 usato dal programma libero «radio_tool» (provato da quel progetto su radio vere), riscritto da zero',
      sgl: 'quello del caricatore della famiglia GD-77 usato dal «FirmwareLoader» di OpenGD77 e da radio_tool, riscritto da zero',
    };
    // caricatori KDH recenti: istruzioni del costruttore e velocità
    const BOOT = {
      kdhx: { manual: 'radio spenta: tieni premuti <b>SK2 e SK3</b> (i due tasti sotto il PTT; sulle Radtel RT-470 / RT-495 / RT-630 i <b>tasti laterali 2 e 3</b>) e accendila; l\'indicatore diventa verde. È la procedura indicata da Baofeng per la UV-25 Plus e da Radtel (per le altre radio segui le istruzioni fornite con il firmware)',
        auto: 'la radio accesa viene portata nel caricatore dal programma (pulsante «自动升级»); prima 9600 baud, poi 115200', speed: 'Velocità come nel programma originale: 9600 baud per la richiesta, 115200 per il firmware.' },
      bj9000: { manual: 'radio spenta: tieni premuti i <b>tasti laterali 3 e 4</b> e accendila; compare la schermata «Update» (pulsante «Flashing Mode»)',
        auto: 'la radio accesa viene portata nel caricatore dal programma (pulsante «Upgrade Mode»)', speed: 'Velocità fissa 115200 baud, come nel programma originale. La radio controlla che il firmware sia per il suo modello prima di cancellare la memoria.' },
      kdh9g: { manual: 'radio spenta: tieni premuti i <b>tasti 12 e 13</b> e accendila; si accende la torcia. È la procedura indicata da Baofeng',
        auto: 'la radio accesa viene portata nel caricatore dal programma (prima 9600 baud, poi 38400)', speed: 'Velocità come nel programma originale: 38400 baud per il firmware.' },
      btu: { manual: 'radio spenta: tieni premuti i <b>due tasti laterali</b> (sotto il PTT) e accendila: il display mostra «UPDATE» (pulsante «Update» con la scritta nera del programma originale). ' +
          'Secondo Radtel, se la radio non riparte dopo un aggiornamento: ripeti così; se non basta togli la batteria per 10 minuti e riprova',
        auto: 'la radio accesa viene portata nel caricatore dal programma (pulsante «Update» con la scritta rossa); prima 57600 baud, poi 115200',
        speed: 'Velocità come nel programma originale: 57600 baud per la richiesta, 115200 per il firmware. Il caricatore non controlla il modello: serve la conferma scritta.' },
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
    };
    // 4.59: quali sostituzioni si possono fare da una scheda (studio del 09/12/2026, stesse regole di
    // rt950SwapCheck sul server). Originale <-> nicFW950: sempre, con la procedura guidata qui sotto.
    // Verso Ferrite: solo nelle versioni di prova (servono funzioni ancora sperimentali). Da Ferrite: mai.
    // 4.60: nelle versioni di prova tutti i passaggi (anche da Ferrite), con la copia intera controllata dal programma
    const flAllowed = (from, to) => from !== to && (rt950exp || (from !== 'ferrite' && to !== 'ferrite'));
    const flTargets = () => Object.keys(FL).filter(k => flAllowed(cardFlavor, k));
    const FLS = {
      save: 'Salva canali e impostazioni: chiudi questa finestra, leggi la radio da questa scheda e salva il file. Canali e impostazioni non passano da un firmware all\'altro: dopo la sostituzione si riscrivono dalla scheda del nuovo firmware.',
      copy: 'Consigliato: salva anche la copia intera della memoria con il pulsante qui sotto, al passo 2, e conserva il file. Serve a chi vuole riportare la radio esattamente com\'è adesso. Spunta questa riga anche se scegli di proseguire senza.',
      copyMust: 'Salva la copia intera della memoria con il pulsante qui sotto, al passo 2, e conserva il file: Ferrite al primo avvio cancella canali e impostazioni del firmware precedente, e per tornare indietro serve questa copia.',
      stock: 'Procurati e conserva il file .BTF del firmware originale di Radtel per questa radio: serve per tornare indietro e per rimediare a un caricamento non riuscito.',
      pending: 'Se la radio ha ricevuto dal telefono un aggiornamento del firmware originale non ancora completato, completalo prima: altrimenti alla prossima accensione verrebbe scritto sopra Ferrite.',
      power: 'Batteria carica e cavo ben inserito. Se il caricamento si interrompe la radio non è persa: riportala in modalità di aggiornamento e ripeti.',
      aOff: 'Se alla fine la radio non si riavvia da sola, spegnila e riaccendila.',
      aNicReset: 'Al primo avvio di nicFW950 fai il suo azzeramento di fabbrica: radio spenta, accendila tenendo premuto il tasto laterale più in basso e aspetta il messaggio di fine, poi spegni e riaccendi.',
      aNicCal: 'nicFW950 non usa la taratura di fabbrica di Radtel, che resta nella radio senza essere toccata: potenze e taratura si regolano dal suo menu, come spiega la documentazione dell\'autore.',
      aOrigData: 'Il firmware originale riparte con i dati lasciati da nicFW950 nella memoria: se canali o menu risultano sbagliati, fai il ripristino di fabbrica dal menu della radio. Per tornare esattamente allo stato di fabbrica l\'autore di nicFW950 indica il ripristino della copia intera della memoria prima di caricare il firmware originale.',
      aParts: 'Quando Ferrite è partito, scrivi le parti del file .ffw con il pulsante «Ferrite: scrivi le parti del file .ffw…» del passo 2.',
      aCard: 'Apri la scheda del nuovo firmware, leggi la radio e riscrivi i canali salvati al primo passo: con «Converti» si portano da una scheda all\'altra.',
      noSwapFerrite: 'Da questa scheda Ferrite si può solo aggiornare: per tornare al firmware di Radtel o passare a nicFW950 serve il ripristino della copia intera della memoria, che il programma non fa ancora in modo provato. Per farlo usa la funzione «Back to stock» del programma Ferrite Console dell\'autore.',
      noToFerrite: 'Il passaggio a Ferrite non è offerto da qui: richiede funzioni ancora di prova, presenti solo nelle versioni di prova del programma. Per installare Ferrite usa il programma Ferrite Console dell\'autore.',
      fCopy: 'Serve la copia intera della memoria fatta PRIMA di installare Ferrite: indicala al programma con «Usa una copia già fatta…» qui sotto, al passo 2. Senza quella copia da qui non si torna indietro.',
      fService: 'Primo caricamento: metti la radio in modalità di aggiornamento, al passo 1 scegli il firmware di servizio «Backup & Restore» (rt950pro_flash_backup_restore.btf) e caricalo con il pulsante di avvio.',
      fRestore: 'Con il firmware di servizio acceso premi «Ripristina una copia intera della memoria…» e scegli la copia: il programma controlla che sia di questa radio e riporta la memoria com\'era.',
      fLoad: 'Secondo caricamento: rimetti la radio in modalità di aggiornamento, al passo 1 scegli il firmware di arrivo e avvia. Il file del firmware originale viene allungato dal programma, per ripulire una pagina che Ferrite può aver usato.',
      cNone: 'Nessuna copia intera controllata dal programma: fai la copia intera oppure indica quella che hai già.',
      cBad: 'La copia intera registrata non è più valida: falla di nuovo o indicane un\'altra.',
      cPending: 'Nella copia intera c\'è un aggiornamento del firmware originale in sospeso: completalo prima con il firmware originale, poi rifai la copia. Verso Ferrite non si parte.',
      cNeedRestore: 'Copia intera pronta. Manca il ripristino nella radio: finché non è riuscito, il firmware di arrivo non parte.',
      cRestored: 'Copia intera ripristinata nella radio: ora puoi caricare il firmware di arrivo.',
      cOk: 'Copia intera controllata dal programma: pronta.',
      noReboot: 'Questo firmware di servizio non riavvia la radio da solo: spegnila e riaccendila tu.',
      // 4.61: il firmware di servizio va nominato dovunque serve (richiesta di Daniele del 14/12/2026)
      svcCopy: 'La copia intera si fa con il firmware di servizio «Backup & Restore»: mettilo nella radio come spiega il riquadro «Firmware di servizio» qui sotto, fai la copia con il pulsante del passo 2, poi rimetti la radio in modalità di aggiornamento e prosegui da qui.',
      svcTitle: 'Firmware di servizio «Backup & Restore»: quando serve e come si usa',
      svcWhat: 'La copia intera della memoria e il suo ripristino non si fanno con il firmware normale della radio (originale, nicFW950 o Ferrite): serve il firmware di servizio «Backup & Restore» di nicsure, file rt950pro_flash_backup_restore.btf. Si carica come un firmware qualsiasi e resta nella radio finché non ne carichi un altro.',
      svc1: 'Metti la radio in modalità di aggiornamento, al passo 1 scegli il file del firmware di servizio e premi «Avvia aggiornamento». Vale da ogni scheda della RT-950 Pro, qualunque cosa sia scelta fra «Aggiorna» e «Sostituisci»: il programma lo riconosce da solo.',
      svc2: 'Quando sullo schermo della radio compare «BACKUP & RESTORE», usa i pulsanti del passo 2: «Copia intera della memoria» oppure «Ripristina una copia intera della memoria».',
      svc3: 'Il firmware di servizio non fa altro: alla fine rimetti la radio in modalità di aggiornamento e carica il firmware che vuoi usare.',
      svcNeed: 'Per la copia intera e per il ripristino nella radio deve essere acceso il firmware di servizio «Backup & Restore» (sullo schermo si legge «BACKUP & RESTORE»): con il firmware normale la radio non risponde.',
      svcGet: 'Scarica qui il firmware di servizio',
      linksTitle: 'Dove scaricare i firmware: controlla sempre di avere l\'ultima versione',
      linksNote: 'I collegamenti si aprono nel browser e portano alle pagine degli autori. Scarica il file, poi sceglilo al passo 1 con «File sul PC…».',
      lOrig: 'pagina dei download di Radtel, voce «Radtel RT-950 PRO Upgrading firmware» (file .BTF dentro lo zip)',
      lNic: 'pagina di nicsure su Patreon, raccolta «nicFW RT-950 Pro Releases» (file .btf)',
      lFer: 'sito dell\'autore, con il file di aggiornamento .ffw',
      lFerGit: 'pagina delle versioni su GitHub',
      lSvc: 'deposito pubblico di nicsure su GitHub (file rt950pro_flash_backup_restore.btf)',
      logCopy: 'Copia il registro',
      logCopied: 'Registro copiato',
      untested: 'Questa procedura è stata provata dal vero a dicembre 2026 su una Radtel RT-950 Pro (firmware originale V0.30, nicFW950, Ferrite 0.9.12). Resta un\'operazione delicata: segui i passi uno alla volta.',
      // 4.62: dalle prove dal vero del 15/12/2026
      partsNeed: 'Questo pulsante si abilita solo dopo aver scelto al passo 1 il file .ffw di Ferrite: le parti da scrivere il programma le prende da quel file.',
      svcWarn: 'Non caricare il firmware di servizio se non ti serve la copia intera o il ripristino: con lui la radio non funziona come radio. Se dopo averlo caricato non riesci a rimettere direttamente il firmware originale di Radtel, carica prima nicFW950 (oppure Ferrite) e poi il firmware originale: è il rimedio trovato nelle prove dal vero.',
      wTitle: 'Operazioni che scrivono direttamente nella memoria della radio',
      wNote: 'Sono state provate dal vero su una RT-950 Pro, ma restano delicate: usale seguendo la procedura guidata e conserva sempre la copia intera.',
      dlgRestore: 'Ripristino della copia intera',
      dlgParts: 'Ferrite: parti del file .ffw',
    };
    // 4.60: piccole spiegazioni (tasto «i») per chi non è esperto
    const FLI = {
      update: 'Aggiorna: carica una versione più nuova dello stesso firmware. Canali e impostazioni restano dove sono.',
      replace: 'Sostituisci: cambia il tipo di firmware. È un\'operazione più delicata: segui i passi uno alla volta e spunta ogni riga solo dopo averla fatta.',
      copy: 'La copia intera è la fotografia di tutta la memoria della radio, taratura di fabbrica compresa. È l\'unico modo per riportare la radio esattamente com\'era: conservala in un posto sicuro.',
      restore: 'Il ripristino riscrive la memoria della radio con la copia intera. Il programma confronta la taratura: se la copia è di un\'altra radio si ferma senza scrivere niente.',
      parts: 'Ferrite tiene testi, caratteri e logo in una parte della memoria della radio: questo pulsante li scrive dal file .ffw. Senza, Ferrite funziona con i testi di riserva.',
      service: 'Il firmware di servizio «Backup & Restore» è un piccolo programma di nicsure che sa fare solo due cose: leggere tutta la memoria della radio e riscriverla. Con lui acceso la radio non trasmette e non riceve. Non cancella niente: quando hai finito carichi di nuovo il firmware normale.',
      bootmode: 'Modalità di aggiornamento: radio spenta, tieni premuti i due tasti laterali in basso e accendila; sullo schermo compare «Update». In questa modalità la radio accetta sempre un firmware, anche dopo un caricamento non riuscito.',
    };
    const ib = k => ` <button type="button" class="ibtn" data-i="${k}" title="Spiegazione">i</button>`;
    const FLSI = new Map([[FLS.fService, 'bootmode'], [FLS.fLoad, 'bootmode'], [FLS.power, 'bootmode'], [FLS.copy, 'copy'], [FLS.copyMust, 'copy'], [FLS.fCopy, 'copy'], [FLS.fRestore, 'restore'], [FLS.aParts, 'parts'], [FLS.svcCopy, 'service']]);
    // 4.61: pagine da cui scaricare i firmware (controllate il 14/12/2026)
    const FLLINKS = [
      ['Firmware originale di Radtel', 'https://www.radtels.com/pages/software-download', FLS.lOrig],
      ['nicFW950', 'https://www.patreon.com/collection/1816951', FLS.lNic],
      ['Ferrite', 'https://ferritefw.dev/', FLS.lFer],
      ['Ferrite', 'https://github.com/FerriteFW/ferrite/releases', FLS.lFerGit],
      ['Firmware di servizio «Backup & Restore»', 'https://github.com/nicsure/RT-950-Pro-Web-Flasher', FLS.lSvc],
    ];
    const SVCURL = 'https://raw.githubusercontent.com/nicsure/RT-950-Pro-Web-Flasher/main/rt950pro_flash_backup_restore.btf';
    // la copia intera rispetto al passaggio scelto: si può partire?
    const flCopyGate = (from, to) => {
      if (from === to || (from !== 'ferrite' && to !== 'ferrite')) return { ok: true, text: '' };
      const c = rt950copy;
      if (!c) return { ok: false, text: FLS.cNone };
      if (!c.ok) return { ok: false, text: FLS.cBad };
      if (to === 'ferrite' && c.pending) return { ok: false, text: FLS.cPending };
      if (from === 'ferrite') return c.restored ? { ok: true, text: FLS.cRestored } : { ok: false, text: FLS.cNeedRestore };
      return { ok: true, text: FLS.cOk };
    };
    const flSteps = (from, to) => {
      if (from === 'ferrite') return { before: [FLS.save, FLS.fCopy].concat(to === 'orig' ? [FLS.stock] : [], [FLS.power, FLS.fService, FLS.fRestore, FLS.fLoad]), after: to === 'nicfw' ? [FLS.aOff, FLS.aNicReset, FLS.aCard, FLS.aNicCal] : [FLS.aOff, FLS.aCard] };
      if (to === 'ferrite') return { before: [FLS.save, FLS.copyMust, FLS.svcCopy, FLS.stock, FLS.pending, FLS.power], after: [FLS.aOff, FLS.aParts, FLS.aCard] };
      if (to === 'nicfw') return { before: [FLS.save, FLS.copy, FLS.svcCopy, FLS.stock, FLS.power], after: [FLS.aOff, FLS.aNicReset, FLS.aCard, FLS.aNicCal] };
      return { before: [FLS.save, FLS.copy, FLS.svcCopy, FLS.power], after: [FLS.aOff, FLS.aOrigData, FLS.aCard] };
    };
    let flStepsKey = '';
    const cardFlavor = expect !== 'bj9000' ? '' : radioKind === 'rtl-rt950pro-nicfw' ? 'nicfw' : radioKind === 'rtl-rt950pro-ferrite' ? 'ferrite' : cardId === 'rtl-rt-950-pro' ? 'orig' : '';
    const flMode = () => { const r = $('input[name=flmode]:checked', m.el); return r ? r.value : 'update'; };
    const flWanted = () => !cardFlavor ? '' : flMode() === 'update' ? cardFlavor : $('[data-fltarget]', m.el).value;
    // il file scelto rispetto alla scelta fatta: giusto, di servizio, non riconosciuto oppure di un altro firmware (allora non parte)
    const flCheck = () => {
      if (!cardFlavor || !fw || fw.kind !== 'bj9000' || !fw.valid) return { ok: true, html: '' };
      const w = flWanted(), f = fw.flavor || '';
      const gate = flMode() === 'replace' && f === w ? flCopyGate(cardFlavor, w) : { ok: true, text: '' };
      if (f === w && !gate.ok) return { ok: false, html: `<div class="fwbad">✖ ${esc(gate.text)}</div>` };
      if (f === w) return { ok: true, html: `<div class="fwgood">✔ ${flMode() === 'update' ? `Il file è ${FL[w].name}: va bene per aggiornare il firmware di questa scheda.` : `Il file è ${FL[w].name}: va bene per la sostituzione che hai scelto.`}</div>` };
      if (f === 'service') return { ok: true, html: '<div class="note">ℹ Firmware di servizio o di prova di nicsure: non è un firmware per l\'uso normale. Dopo averlo usato, carica di nuovo il firmware della radio.</div>' };
      if (!f) return { ok: true, html: `<div class="fwbad">⚠ Il programma non riconosce di quale firmware si tratta: controlla tu che sia ${FL[w].name} prima di avviare.</div>` };
      if (FL[f] && f !== cardFlavor && !flAllowed(cardFlavor, f)) return { ok: false, html: `<div class="fwbad">✖ ${esc(`Questo file è ${FL[f].name}.`)} ${esc(cardFlavor === 'ferrite' ? FLS.noSwapFerrite : FLS.noToFerrite)}</div>` };
      return { ok: false, html: `<div class="fwbad">✖ Questo file è ${FL[f].name}, ma qui sopra hai scelto ${flMode() === 'update' ? `di aggiornare ${FL[w].name}` : `di passare a ${FL[w].name}`}. Per caricarlo scegli «Sostituisci» e poi ${FL[f].name}; altrimenti scegli un altro file.</div>` };
    };
    const kind = () => (fw && fw.kind) || expect || '';
    const radioName = () => (radioKind && App.defs[radioKind] && App.defs[radioKind].name) || TARGET[expect] || 'questa radio';
    const m = openModal(`<div class="dialog mid fwdlg"><header>⬆ Aggiornamento del firmware${expect ? ' — ' + esc(cardFlavor ? 'Radtel ' + FL[cardFlavor].card : TARGET[expect]) : ''}</header><div class="body">
      <div data-setup>
        ${cardFlavor ? `<div data-flavor class="fwbox flbox"><b>Radtel RT-950 Pro — scheda con ${esc(FL[cardFlavor].name)}.</b> Da qui gestisci il firmware di questa scheda:
          <div class="radiolist" style="margin-top:6px"><div>
            <label><input type="radio" name="flmode" value="update" checked> <b>Aggiorna</b> — carica una versione più recente dello stesso firmware (${esc(FL[cardFlavor].name)})</label>${ib('update')}<br>
            <label><input type="radio" name="flmode" value="replace"> <b>Sostituisci</b> — metti nella radio un altro firmware:
              <select data-fltarget></select></label>${ib('replace')}</div></div>
          <div class="note" data-flhint style="margin-top:6px"></div>
          <div data-flsteps class="flsteps" style="display:none"></div>
          <div class="flsvc"><b>🛟 ${esc(FLS.svcTitle)}</b>${ib('service')}
            <div>${esc(FLS.svcWhat)}</div>
            <ol><li>${esc(FLS.svc1)}${ib('bootmode')}</li><li>${esc(FLS.svc2)}</li><li>${esc(FLS.svc3)}</li></ol>
            <div class="note"><b>${esc(FLS.svcWarn)}</b></div>
            <button type="button" class="btn" data-svcget>⬇ ${esc(FLS.svcGet)}</button></div>
          <div class="flsvc"><b>🌐 ${esc(FLS.linksTitle)}</b>
            <ul>${FLLINKS.map(l => `<li><a href="${l[1]}" data-ext>${esc(l[0])}</a> — <span>${esc(l[2])}</span></li>`).join('')}</ul>
            <div class="note">${esc(FLS.linksNote)}</div></div></div>` : ''}
        <h4 class="fwh"><span class="num">1</span> Firmware</h4>
        <div class="row"><button class="btn" data-file>📂 File sul PC…</button>
          <span class="note">oppure da Internet:</span>
          <input type="text" data-url placeholder="https://… (anche link di Google Drive o Dropbox)" style="flex:1;min-width:260px">
          <button class="btn" data-down>🌐 Scarica</button></div>
        <p class="note" style="margin-top:-4px">Firmware riconosciuti: <b>.anc</b> delle Bajeton BJ-8300, BJ-7800 e BJ-7700 con Bluetooth (es. BJ8300_V0.12_20251112.anc, BJ7700PRO_V0.06_251124.anc),
          <b>.Firmware</b> della Bajeton BJ-9000 (BJ9000_V0.27_260313.Firmware), <b>.BF</b> delle Baofeng UV-5RM/UV-5RH (es. 5RH_BK_V0.14_231123.BF), <b>.dat</b> della Baofeng 5RH Pro
          (es. BF_5RH_501_v2_0_9.dat), <b>.kdhx</b> della UV-25 Plus (UV25Pro_NRF_401+_V0.23_250522.kdhx) e delle Radtel RT-470 / RT-495 / RT-630, <b>.kdh</b> della UV-9G (T52GMRS_M8_V02_231004.kdh)
          <b>.bin</b> delle Quansheng UV-K5, UV-K5(8), UV-K6, UV-5R Plus e UV-K5 V3 e della Retevis RA79 (es. k5_v2.01.26_publish.bin, RA79 V3.bin),
          <b>.bin</b> della Retevis RA89 (Eng_RA89_Upadat_20250524_B91.38.bin), <b>.hex</b> della Retevis RT85 (RT85-Firmware-V1.53.hex)
          <b>.BIN</b> di TIDRADIO TD-H3 / TD-H8 e Radtel RT-730 (es. 730Step improvement.BIN)
          e <b>.BTU</b> delle Radtel RT-910 e RT-900 e della Bajeton BJ-7700 senza Bluetooth (es. RT910_H1.00G_V0.11_260305.BTU).
          Possono essere anche dentro archivi <b>.zip</b> o <b>.rar</b>, pure uno dentro l'altro.</p>
        <div data-fwcard class="fwcard" style="display:none"></div>
        <div data-flres></div>

        <h4 class="fwh"><span class="num">2</span> Radio</h4>
        <div data-nokind class="note">Scegli prima il file del firmware: le opzioni dipendono dalla radio a cui è destinato.</div>
        <div data-common style="display:none">
          <div class="row"><label class="l">Porta del cavo</label><select data-port style="min-width:300px"></select>
            <button class="btn" data-refresh title="Cerca di nuovo le porte">🔄 Aggiorna</button></div>
          <div data-fullcopy class="fwbox" style="display:none"><b>Radtel RT-950 Pro: copia intera della memoria.</b>
            Salva in un file tutta la memoria della radio (4 MiB), taratura compresa: serve per tornare al firmware di Radtel dopo aver provato un firmware non originale. Non scrive niente nella radio.
            <div class="note" style="margin-top:4px"><b>${esc(FLS.svcNeed)}</b></div>
            <div style="margin-top:6px"><button class="btn" data-fcbtn disabled>💾 Copia intera della memoria (4 MiB)…</button>${ib('copy')}</div>
            <div data-rt950exp style="display:none;margin-top:8px;border-top:1px dashed #b60;padding-top:6px"><b>${esc(FLS.wTitle)}</b>
              <span>${esc(FLS.wNote)}</span>
              <div style="margin-top:6px"><button class="btn" data-frbtn disabled>♻ Ripristina una copia intera della memoria…</button>${ib('restore')}
                <button class="btn" data-fpbtn disabled>🧩 Ferrite: scrivi le parti del file .ffw…</button><span data-fpi>${ib('parts')}</span>
                <button class="btn" data-cpbtn>📁 Usa una copia già fatta…</button></div>
              <div class="note" data-fpneed style="display:none;margin-top:6px">${esc(FLS.partsNeed)}</div>
              <div class="note" style="margin-top:6px"><span data-cpstat></span> <span data-cppath></span></div></div></div>
        </div>
        <div data-panel="anc" style="display:none">
          <div class="row radiolist"><label class="l">Stato della radio</label><div>
            <label><input type="radio" name="fwmode" value="update" checked> <b>Funziona normalmente</b> — viene identificata e portata in modalità aggiornamento
              <span class="note">(pulsante «Update» del programma originale)</span></label>
            <label><input type="radio" name="fwmode" value="recovery"> <b>Non si avvia</b> o un aggiornamento precedente si è interrotto — modalità di recupero
              <span class="note">(pulsante «Click Here If Your Radio Can't Work»)</span></label></div></div>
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
          <div class="row"><label class="l">Velocità</label><select data-baud><option value="115200">115200 baud (predefinita del programma originale)</option><option value="57600">57600 baud</option></select>
            <span class="note">velocità del trasferimento dei dati</span></div>
        </div>
        <div data-panel="bf" style="display:none">
          <div class="row radiolist"><label class="l">Stato della radio</label><div>
            <label><input type="radio" name="bfmode" value="auto" checked> <b>Accesa normalmente</b> — viene portata nel caricatore dal programma
              <span class="note">(pulsante «自动升级», aggiornamento automatico)</span></label>
            <label><input type="radio" name="bfmode" value="manual"> <b>Già nel caricatore</b>: spenta e riaccesa tenendo premuto il <b>PTT</b> (schermo spento) — anche per una radio che non si avvia
              <span class="note">(pulsante «手动升级», aggiornamento manuale)</span></label></div></div>
          <div class="row" data-bfbackup><label class="l">Sicurezza</label><label><input type="checkbox" data-bfbk> prima leggi la radio e salva una copia dei canali (.img) come</label>
            <select data-bfmodel>${bfModels.map(b => `<option value="${esc(b.id)}">${esc(b.name)}</option>`).join('')}</select></div>
          <div data-bfman class="fwbox" style="display:none"><b>Modalità manuale.</b>
            <ol><li>Spegni la radio e collega il cavo.</li><li>Riaccendila tenendo premuto il <b>PTT</b>: lo schermo resta spento (procedura della UV-5RM/5RH; per le altre radio segui le istruzioni fornite con il firmware).</li><li>Premi «Avvia aggiornamento».</li></ol></div>
          <p class="note">Velocità fissa 115200 baud, come nel programma originale.</p>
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
          <p class="note" data-btspeed></p>
        </div>

        <div data-panel="k5" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b> (procedura di Quansheng):
            <ol><li>Spegni la radio e collega il cavo di programmazione.</li>
            <li>Riaccendila <b>tenendo premuto il PTT</b>: la torcia si accende e lo schermo resta spento.</li>
            <li>Premi «Avvia aggiornamento» (il programma aspetta la radio per 30 secondi).</li></ol>
            Prima di scrivere il programma controlla che il caricatore sia del tipo del firmware (2 = UV-K5, 3 = UV-K5(8)/UV-K6, 4 = UV-5R Plus,
            7 = UV-K5 V3 / UV-K1 / Retevis RA79 V3, con la stessa versione principale del caricatore, es. 7.00):
            altrimenti la radio non viene toccata. Canali, impostazioni e taratura non vengono cancellati.</div>
          <p class="note">Velocità fissa 38400 baud. Caricatore 7.x (4.4): protocollo come pubblicato da quansheng_toolkit e Multi-UVTools,
            riscritto da zero e provato con una radio simulata.</p>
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
          <p class="note" data-thnote>Velocità 57600 baud, blocchi da 128 byte confermati dalla radio uno per uno, come nel programma di Retevis
            (confrontato byte per byte con il suo codice).</p>
        </div>
        <div data-panel="tdh" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b> (procedura di TIDRADIO e Radtel):
            <ol><li>Collega il cavo di programmazione alla radio spenta.</li>
            <li>Premi «Avvia aggiornamento»: il programma aspetta la radio per 60 secondi.</li>
            <li>Accendi la radio <b>tenendo premuto il PTT</b>: l'invio comincia da solo.</li></ol>
            Il caricatore non controlla il modello del firmware (TD-H3, TD-H8 e RT-730 hanno file diversi): per questo si deve scrivere il modello.
            Se l'invio si interrompe la radio resta nel caricatore: riaccendila tenendo premuto il PTT e ripeti l'aggiornamento.</div>
          <p class="note">Velocità fissa 115200 baud, blocchi da 32 byte confermati dalla radio uno per uno.</p>
        </div>

        <div data-panel="rt890" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b>:
            <ol><li>Collega il cavo di programmazione alla radio spenta.</li>
            <li>Accendi la radio <b>tenendo premuti i due tasti laterali</b> (lo schermo resta spento).</li>
            <li>Premi «Avvia aggiornamento» (il programma aspetta la radio per 60 secondi).</li></ol>
            Il caricatore non controlla il modello del firmware: per questo si deve scrivere il modello. Le schede PCB 2.0 e PCB 2.1 (RT-890 II)
            usano firmware diversi. Se l'invio si interrompe la radio resta nel caricatore: riaccendila tenendo premuti i due tasti laterali e ripeti l'aggiornamento.
            Dopo un firmware libero (M7OCM) i canali si gestiscono con la scheda «Radtel RT-890 (firmware M7OCM)».</div>
          <p class="note">Velocità fissa 115200 baud: cancellazione della memoria del programma, poi blocchi da 128 byte confermati dalla radio uno per uno.</p>
        </div>

        <div data-panel="dm1701" style="display:none">
          <div class="fwbox"><b>Porta la radio nel caricatore</b>:
            <ol><li>Radio spenta: tieni premuti <b>il PTT e il tasto sopra il PTT</b> e accendila (l'indicatore lampeggia, lo schermo resta spento).</li>
            <li>Collega il cavo USB di programmazione (serve il driver USB della DM-1701, come per i canali).</li>
            <li>Premi «Avvia aggiornamento».</li></ol>
            Si scrive solo la memoria del programma: il caricatore della radio resta intatto, quindi se l'invio si interrompe basta riaccendere la radio
            nel caricatore e ripetere l'aggiornamento. Le parti del file per la memoria SPI (caratteri, immagini) non si scrivono.</div>
          <p class="note">Collegamento USB DFU (STMicroelectronics 0483:DF11): settori cancellati prima di scrivere, blocchi da 1024 byte.</p>
        </div>

        <div data-panel="sgl" style="display:none">
          <div class="fwbox"><b>Porta la radio nella modalità di aggiornamento</b> (lo schermo resta spento, l'indicatore si accende o lampeggia):
            <ul><li><b>RD-5R</b>: radio spenta, tieni premuti il tasto <b>arancione S1</b> e il tasto <b>nero Fn (S2)</b>, ai due lati del PTT, e accendila.</li>
            <li><b>DM-1801</b>: radio spenta, tieni premuti <b>i due tasti piccoli sotto il PTT</b> e accendila.</li></ul>
            Poi collega il cavo USB (nessun driver da installare: è un dispositivo HID) e premi «Avvia aggiornamento».
            La radio controlla la chiave del modello prima di cancellare la memoria. Se l'invio si interrompe la radio resta nel caricatore: ripeti l'aggiornamento.</div>
          <p class="note">Collegamento USB HID (15A2:0073): blocchi da 32 byte con la somma di controllo a ogni KB, confermati dalla radio.</p>
        </div>

        <h4 class="fwh"><span class="num">3</span> Conferma</h4>
        <div data-warnok style="display:none" class="row"><label><input type="checkbox" data-acceptwarn> <b>Ho letto le segnalazioni sul firmware</b> e voglio usarlo comunque</label></div>
        <div class="row"><label><input type="checkbox" data-confirm> <b data-conftext>Confermo il modello della radio collegata.</b>
          <span class="note">Un firmware per un'altra radio può renderla inutilizzabile.</span></label></div>
        <div class="row" data-skiprow><label><input type="checkbox" data-skip> salta l'identificazione automatica <span class="note">(solo se la radio funziona ma non risponde alla lettura via cavo)</span></label></div>
        <div class="row" data-typerow style="display:none"><label class="l" data-typelabel>Scrivi BJ8300</label><input type="text" data-typed maxlength="10" style="width:120px" autocomplete="off">
          <span class="note">conferma richiesta quando il programma non può verificare il modello della radio</span></div>
        <p class="fwwarn">⚠ Durante l'aggiornamento <b>non spegnere la radio e non scollegare il cavo</b>; usa una batteria carica. Il produttore non documenta la procedura:
          il protocollo è <span data-proto>quello del programma originale del costruttore</span><span data-protohow>, ricavato dal suo codice</span> e verificato con radio simulate.</p>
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
    const mode = () => $('input[name=fwmode]:checked', el).value;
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
      $('[data-btspeed]', el).textContent = b.speed;
      const ms = fwModels(k);
      $('[data-btmodel]', el).innerHTML = ms.map(x => `<option value="${esc(x.id)}">${esc(x.name)}</option>`).join('');
      if (radioKind && ms.some(x => x.id === radioKind)) $('[data-btmodel]', el).value = radioKind;
      $('[data-btbackup]', el).dataset.n = ms.length;
    };

    const needTyped = () => (kind() === 'anc' && (mode() === 'recovery' || $('[data-skip]', el).checked)) ||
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
      const rec = mode() === 'recovery';
      $('[data-upd]', el).style.display = rec ? 'none' : '';
      $('[data-rec]', el).style.display = rec ? '' : 'none';
      $('[data-skiprow]', el).style.display = k === 'anc' && !rec ? '' : 'none';
      $('[data-typerow]', el).style.display = needTyped() ? '' : 'none';
      $('[data-bfbackup]', el).style.display = bfmode() === 'auto' && bfModels.length ? '' : 'none';
      $('[data-bfman]', el).style.display = bfmode() === 'manual' ? '' : 'none';
      $('[data-btbackup]', el).style.display = btmode() === 'auto' && +($('[data-btbackup]', el).dataset.n || 0) ? '' : 'none';
      $('[data-btmanbox]', el).style.display = btmode() === 'manual' ? '' : 'none';
      $('[data-warnok]', el).style.display = fw && fw.warnings ? '' : 'none';
      const rt85 = k === 'th8600' && !!(fw && fw.power);
      $$('[data-th]', el).forEach(x => x.style.display = (x.dataset.th === 'rt85') === rt85 ? '' : 'none');
      $('[data-thnote]', el).textContent = 'Velocità 57600 baud, blocchi da ' + (rt85 ? '64 byte (4 righe del file .hex con la loro somma)' : '128 byte') +
        ' confermati dalla radio uno per uno, come nel programma di Retevis (confrontato byte per byte con il suo codice).';
      $('[data-proto]', el).textContent = (rt85 ? PROTO.th8600rt85 : PROTO[k]) || 'quello del programma originale del costruttore';
      $('[data-protohow]', el).textContent = k === 'k5' || k === 'tdh' || k === 'rt890' || k === 'dm1701' || k === 'sgl' ? '' : ', ricavato dal suo codice';
      const target = fw ? fw.target : TARGET[k];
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
      if (cardFlavor === 'nicfw' || cardFlavor === 'ferrite') {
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
        // procedura guidata della sostituzione: le righe «prima» vanno spuntate tutte
        const box = $('[data-flsteps]', el), key = flMode() === 'replace' ? cardFlavor + '>' + w : '';
        if (key !== flStepsKey) {
          flStepsKey = key;
          if (!key) box.innerHTML = '';
          else {
            const st = flSteps(cardFlavor, w);
            box.innerHTML = '<b>Procedura guidata: prima di caricare il nuovo firmware</b>' +
              '<ol>' + st.before.map(t => `<li><label><input type="checkbox" data-flstep> ${esc(t)}</label>${FLSI.has(t) ? ib(FLSI.get(t)) : ''}</li>`).join('') + '</ol>' +
              '<b>Dopo il caricamento</b><ol>' + st.after.map(t => `<li>${esc(t)}</li>`).join('') + '</ol>' +
              `<div class="note">${esc(FLS.untested)}</div>`;
            $$('[data-flstep]', box).forEach(x => x.addEventListener('change', refresh));
          }
          box.style.display = key ? '' : 'none';
        }
        // 4.60: il firmware di servizio si carica durante la procedura, prima che le righe siano tutte spuntate
        stepsOk = (fw && fw.flavor === 'service') || $$('[data-flstep]', box).every(x => x.checked);
        $$('[data-flstep]', box).forEach(x => { x.disabled = running; });
        $('[data-fltarget]', el).disabled = flMode() !== 'replace' || running;
        $('[data-flhint]', el).textContent = flMode() === 'update'
          ? `Al passo 1 scegli ${FL[w].file}. Canali e impostazioni restano in questa scheda.`
          : `Al passo 1 scegli ${FL[w].file}. Dopo la sostituzione canali e impostazioni si gestiscono dalla scheda «${FL[w].card}», non più da questa. Prima di sostituire il firmware conviene salvare la copia intera della memoria (al passo 2).`;
        if (flMode() === 'update' && !tg.length) $('[data-flhint]', el).textContent += ' ' + FLS.noSwapFerrite;
        else if (flMode() === 'update' && cardFlavor !== 'ferrite' && !rt950exp) $('[data-flhint]', el).textContent += ' ' + FLS.noToFerrite;
      }
      const ok = fw && fw.valid && fl.ok && stepsOk && sel.value && $('[data-confirm]', el).checked && typedOk && (!fw.warnings || $('[data-acceptwarn]', el).checked) &&
        (!rt85 || !!$('[data-thpower]', el).value);
      $('[data-ok]', el).disabled = !ok || running;
      $('[data-ident]', el).disabled = !sel.value || running || k === 'dm1701' || k === 'sgl';
      $('[data-fullcopy]', el).style.display = k === 'bj9000' ? '' : 'none';
      $('[data-fcbtn]', el).disabled = !sel.value || running;
      $('[data-rt950exp]', el).style.display = rt950exp ? '' : 'none';
      $('[data-frbtn]', el).disabled = !sel.value || running;
      $('[data-fpbtn]', el).disabled = !sel.value || running || !(fw && fw.ffwParts);
      // 4.58: le parti del file .ffw solo dove c'entra Ferrite (la sua scheda, o il passaggio a Ferrite)
      $('[data-fpbtn]', el).style.display = cardFlavor && flWanted() !== 'ferrite' ? 'none' : '';
      $('[data-fpi]', el).style.display = $('[data-fpbtn]', el).style.display;
      // 4.62: perché il pulsante delle parti è spento (prova D.2 del 15/12/2026)
      $('[data-fpneed]', el).style.display = $('[data-fpbtn]', el).style.display !== 'none' && !(fw && fw.ffwParts) ? '' : 'none';
      // 4.60: stato della copia intera controllata dal programma
      $('[data-cpbtn]', el).disabled = running;
      $('[data-cpstat]', el).textContent = !rt950copy ? FLS.cNone : !rt950copy.ok ? FLS.cBad : rt950copy.pending && cardFlavor !== 'ferrite' ? FLS.cPending : rt950copy.restored ? FLS.cRestored : FLS.cOk;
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
      } else if (ok && st.result && st.result.ferriteParts) {
        // 4.51 (sperimentale): parti di Ferrite nella memoria esterna
        $('[data-bar]', el).style.width = '100%';
        $('[data-phase]', el).textContent = 'Parti scritte';
        fin.innerHTML = '✅ <b>Parti di Ferrite scritte e verificate.</b> La radio si riavvia da sola con i suoi testi e il suo logo.';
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
      no.textContent = 'Chiudi'; no.disabled = false; no.classList.add('primary');
      const okb = $('[data-ok]', el);
      okb.style.display = ok ? 'none' : '';
      okb.textContent = '↩ Torna alle impostazioni';
      okb.disabled = false;
      okb.dataset.back = '1';
    };

    $('[data-no]', el).onclick = async () => {
      if (!running) { close(); return; }
      try { await api('cable/cancel', {}, { quiet: true }); } catch (e) { reportError(e); }
    };
    $('[data-ok]', el).onclick = async () => {
      const okb = $('[data-ok]', el);
      if (okb.dataset.back) {
        delete okb.dataset.back;
        okb.textContent = '⬆ Avvia aggiornamento';
        $('[data-setup]', el).style.display = ''; $('[data-run]', el).style.display = 'none';
        const no = $('[data-no]', el); no.textContent = 'Chiudi'; no.classList.remove('primary');
        refresh();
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
        const rec = mode() === 'recovery';
        req = Object.assign(base, { mode: mode(), baud: +$('[data-baud]', el).value, backup: !rec && $('[data-backup]', el).checked,
          skipIdentify: !rec && $('[data-skip]', el).checked, confirmText: $('[data-typed]', el).value });
        how = rec ? 'Modalità di recupero: dopo aver premuto «Aggiorna», porta subito la radio in modalità aggiornamento.\n'
          : 'La radio verrà prima identificata' + (req.skipIdentify ? ' (identificazione saltata su tua richiesta)' : '') + (req.backup ? ' e ne verrà salvata una copia' : '') + '; poi verrà portata in modalità aggiornamento.\n';
      }
      const what = `${fw.name}${fw.version ? ' (' + fw.version + ')' : ''}`;
      const c = await chooseDlg('Conferma l\'aggiornamento del firmware',
        `Vuoi installare ${what} nella ${fw.target} collegata a ${req.port}?\n` + how +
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
        await api('fw/fullcopy', { port: sel.value }, { quiet: true });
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
      d.textContent = FLI[b.dataset.i] || '';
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
      try { rt950copy = await api('fw/fullcopy/pick', {}, { quiet: true }); refresh(); } catch (e) { reportError(e); }
    };
    $('[data-frbtn]', el).onclick = async () => {
      if (running || !sel.value) return;
      let pick;
      try { pick = await api('fw/fullrestore/pick', {}, { busyText: 'Lettura del file…' }); } catch (e) { reportError(e); return; }
      if (!pick || !pick.path) return;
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
      const c = await chooseDlg(FLS.dlgParts,
        `Stai per scrivere nella memoria esterna della Radtel RT-950 Pro collegata a ${sel.value} le ${fw.ffwParts} parti del file di aggiornamento di Ferrite (testi, logo, caratteri).\n` +
        'Prima carica il firmware di Ferrite con «Avvia aggiornamento» e aspetta che la radio sia ripartita con Ferrite: il programma la aspetta fino a 45 secondi.\n' +
        'Si scrivono solo le zone previste per le parti, mai la taratura; ogni parte viene riletta e confrontata. Durante la scrittura non spegnere e non scollegare.',
        [{ id: 'no', label: 'Annulla', primary: true }, { id: 'ok', label: 'Continua' }]);
      if (c !== 'ok') return;
      const typed = await promptDlg(FLS.dlgParts, 'Per confermare scrivi FERRITE', '');
      if (typed == null) return;
      runExp('fw/ferrite/parts', { port: sel.value, typed });
    };
    refresh();
  },
};

function fmtSize(n) {
  if (n >= 1048576) return (n / 1048576).toFixed(2).replace('.', ',') + ' MB';
  if (n >= 1024) return (n / 1024).toFixed(1).replace('.', ',') + ' KB';
  return n + ' byte';
}
