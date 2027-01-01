'use strict';
// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Scheda di una radio: tabella dei canali, zone (Bajeton), operazioni.

const Clipboard = { kind: null, items: [] }; // kind: 'k67' | 'baj' | 'ponti'

const RADIO_DEF = {
  k67: { kind: 'k67', name: 'Baofeng K67 Pro', ext: '.xlc', slots: 640, nameMax: 16, powers: [0, 2], hasScan: true, zones: 0, perZone: 0, first: 1, narrow: true, fw: 'rh5', settings: true },
  baj: { kind: 'baj', name: 'Bajeton 8300', ext: '.dat', slots: 960, nameMax: 12, powers: [0, 1, 2], hasScan: true, zones: 15, perZone: 64, first: 1, narrow: true, fw: 'anc', settings: true },
};

// definizione di una radio gestita con i driver di CHIRP (dalla risposta di /api/catalog)
// estensione dei file di firmware per tipo (pulsante «Aggiorna firmware» della scheda)
const FW_EXT = { anc: '.anc', bf: '.BF', rh5: '.dat', kdhx: '.kdhx', bj9000: '.Firmware', kdh9g: '.kdh', k5: '.bin', tdh: '.BIN', th8600: '.bin / .hex', btu: '.BTU' };

function genRadioDef(g, fw) {
  const powers = [], labels = {};
  for (const p of g.powerLevels || []) {
    if (!(p.sem in labels)) { powers.push(p.sem); labels[p.sem] = p.label; }
  }
  powers.sort((a, b) => a - b);
  return {
    kind: g.kind, name: g.name, ext: '.img', slots: g.slots, nameMax: g.nameMax || 0, powers, powerLabels: labels,
    hasScan: g.hasScan, zones: g.zones || 0, perZone: g.perZone || 0, first: g.first, narrow: g.narrow, bands: g.bands || [],
    dcs: new Set(g.dcs || []), charset: g.charset || '', noTxOff: g.noTxOff, notes: g.notes || '', generic: true, fw: fw || '', digital: g.digital || '',
    conn: g.conn || '', settings: !!g.settings,
    divide: g.divide || '', divideAll: g.divideAll || '', divideZones: g.divideZones || '',
    zoneNames: !!g.zoneNames,
    chanZones: g.chanZones || 0, zoneCap: g.zoneCap || 0, // 4.66: la zona è un dato del canale (Ferrite, Hiram)
    chanLoc: !!g.chanLoc, // 4.71: la radio tiene la posizione del ponte per ogni canale (Ferrite, Hiram, OpenGD77)
    dmrCols: !!g.dmrCols, // 4.103: colonne «Codice colore», «Slot» e «Contatto» dei canali DMR
    dmrRx: g.dmrRx || 0, // 4.104: colonna «Gruppi RX» dei canali DMR: quanti gruppi tiene un canale
    dmrCont: g.dmrCont || '', // 4.104: '' = il contatto che manca viene aggiunto, 'pick' = solo quelli della radio, 'none' = senza colonna
    banksZones: !!g.banksZones, // 4.103: quei banchi sono le zone della radio (Ailunce HD1 e HD2)
    chanBanks: g.chanBanks || 0, // 4.72: numero dei banchi, nelle radio dove un canale può stare in più banchi (BJ-8300 con TEMPRA)
  };
}

function powerLabel(d, p) { return (d.powerLabels && d.powerLabels[p]) || POWERS[p] || 'Alta'; }

// nome adattato ai caratteri ammessi dalla radio
function cleanNameFor(d, s) {
  let n = asciiName(s);
  if (d.charset) {
    if (!/[a-z]/.test(d.charset)) n = n.toUpperCase();
    // 4.9: senza lo spazio tra i caratteri della radio si usa «-» (Wouxun KG-UVD1P…)
    const rep = d.charset.includes(' ') ? ' ' : (d.charset.includes('-') ? '-' : '');
    if (rep !== ' ') n = n.replace(/\s+$/, '');
    n = Array.from(n).map(c => d.charset.includes(c) ? c : rep).join('').replace(/\s+$/, '');
  }
  if (d.nameMax && n.length > d.nameMax) n = n.slice(0, d.nameMax);
  return n;
}

class RadioView {
  constructor(kind, page, def) {
    this.def = def || RADIO_DEF[kind];
    this.baseDef = this.def; // 4.3: zone originali (la vista può passare all'elenco unico)
    this.kind = kind;
    this.page = page;
    this.loaded = false;
    this.path = '';
    this.chans = [];
    this.bands = [];
    this.dirty = false;
    this.undoStack = [];
    this.redoStack = [];
    this.zone = 0;
    this.zoneNames = null; // 4.11: nomi delle zone (null = la radio o il file non li hanno)
    this.showEmpty = true;
    // canali spuntati (3.9.3): si ricordano gli oggetti canale, così la spunta segue il
    // canale quando viene spostato, ordinato o compattato
    this.chk = new WeakSet();
    this.card = '';
    this.build();
    // 4.6: nome della radio scelta l'ultima volta tra quelle con questa gestione
    const dc = App.defaultCard ? App.defaultCard(kind) : null;
    if (dc) this.setCard(dc.id, false);
  }

  // 4.6: radio della galleria (scheda del catalogo) di cui la scheda porta il nome;
  // save: la scelta si ricorda (anche per l'identificazione)
  setCard(id, save) {
    const c = App.cardsFor(this.kind).find(x => x.id === id);
    if (!c) return;
    this.card = id;
    const name = App.cardLabel(c, this.kind);
    this.def = Object.assign({}, this.def, { name });
    this.baseDef = Object.assign({}, this.baseDef, { name });
    App.retitle(this.kind);
    if (save && App.init && App.init.settings) {
      App.init.settings.modelCards = Object.assign({}, App.init.settings.modelCards || {}, { [this.kind]: id });
      api('radio/card', { kind: this.kind, card: id }, { quiet: true }).catch(() => {});
    }
    if (this.grid) this.render();
    App.saveSession();
  }

  // ------------------------------------------------------------ spunte (3.9.3)
  isChecked(i) { const c = this.chans[i]; return !!c && this.chk.has(c); }
  checkedSlots() { const out = []; this.chans.forEach((c, i) => { if (c && this.chk.has(c)) out.push(i); }); return out; }
  setChecked(ids, on) {
    for (const i of ids) {
      const c = typeof i === 'number' ? this.chans[i] : null;
      if (!c) continue;
      if (on) this.chk.add(c); else this.chk.delete(c);
    }
    this.grid.render();
    this.renderStatus();
  }
  // «Seleziona tutti» / «Deseleziona tutti»: tutti i canali della radio, in tutte le zone
  checkAll(on) {
    const used = this.chans.filter(Boolean);
    if (!used.length) { toast('Non ci sono canali.'); return; }
    if (on) used.forEach(c => this.chk.add(c)); else this.chk = new WeakSet();
    this.grid.render();
    this.renderStatus();
    toast(on ? `Spuntati tutti i ${used.length} canali${this.def.zones ? ' (di tutte le zone)' : ''}.` : 'Tolta la spunta a tutti i canali.');
  }
  // canali scelti per un'operazione: quelli spuntati, altrimenti quelli selezionati con il clic
  chosenSlots() {
    const c = this.checkedSlots();
    return c.length ? { slots: c, how: 'spuntati' } : { slots: this.selected().filter(i => this.chans[i]), how: 'selezionati' };
  }

  // ------------------------------------------------------------ interfaccia
  build() {
    const d = this.def;
    this.page.innerHTML = `
      <div class="toolbar">
        <button class="btn" data-a="open" title="Apri un file ${d.ext}${d.generic ? ' (anche salvato con CHIRP)' : ''} (Ctrl+O)">📂 Apri…</button>
        ${d.generic ? '' : '<button class="btn" data-a="new" title="Nuovo file vuoto con le impostazioni predefinite">Nuovo</button>'}
        <button class="btn primary" data-a="save" title="Salva (Ctrl+S)">💾 Salva</button>
        <button class="btn" data-a="saveas">Salva con nome…</button>
        <span class="sep"></span>
        <button class="btn primary" data-a="cread" title="Legge i canali dalla radio collegata con il cavo di programmazione">📻 Leggi dalla radio…</button>
        <button class="btn primary" data-a="cwrite" title="Scrive i canali di questa tabella nella radio collegata con il cavo">📻 Scrivi nella radio…</button>
        ${FW_EXT[d.fw] ? `<button class="btn" data-a="firmware" title="Aggiorna il firmware della radio (file ${FW_EXT[d.fw]}, anche dentro archivi .zip o .rar, dal PC o da Internet)">⬆ Aggiorna firmware…</button>` : ''}
        ${d.settings ? '<button class="btn" data-a="settings" title="Impostazioni della radio (menu, display, VOX, DTMF…), con la descrizione di ogni voce">⚙ Impostazioni…</button>' : ''}
        ${d.zoneNames ? '<button class="btn" data-a="zonenames" title="Dà un nome a ogni zona al posto di «Zona 1», «Zona 2»…, come il programma del costruttore">✎ Nomi delle zone…</button>' : ''}
        ${d.chanZones ? '<button class="btn" data-a="chanzone">Assegna alla zona…</button>' : ''}
        ${this.kind === 'baj' ? `<label class="note" style="white-space:nowrap" title="Il programma Bajeton BT-11_CPS v1.0.9 salva i file .dat in un formato diverso dalla v1.0.8 e le due versioni non aprono i file dell'altra. Scegli la versione installata sul tuo PC: il file aperto viene convertito (canali e impostazioni restano gli stessi) e i nuovi file e le letture dalla radio useranno questo formato.">File per BT-11_CPS
          <select data-datver><option value="1.0.8">v1.0.8</option><option value="1.0.9">v1.0.9</option></select></label>
          <label class="note" data-dividebox style="white-space:nowrap;display:none" title="Come nel programma BT-11_CPS v1.0.9 (Channel Divide): canali divisi in 15 zone da 64 oppure tutti i 960 canali in un unico elenco. Cambia anche il modo in cui la radio mostra i canali.">Canali
          <select data-divide><option value="0">in 15 zone da 64</option><option value="1">tutti (960)</option></select></label>` : ''}
        ${d.generic && d.divide ? `<label class="note" data-dividebox style="white-space:nowrap" title="Come il programma del costruttore: canali divisi in ${d.zones} zone da ${d.perZone} oppure tutti i ${d.slots} canali in un unico elenco. È un'impostazione della radio: cambia anche il modo in cui la radio mostra i canali.">Canali
          <select data-divide><option value="0">in ${d.zones} zone da ${d.perZone}</option><option value="1">tutti (${d.slots})</option></select></label>` : ''}
        <span class="sep"></span>
        <span class="info" data-info></span>
      </div>
      <div class="toolbar" data-edit>
        <button class="btn" data-a="add" title="Aggiunge un canale nella prima posizione libera">＋ Aggiungi</button>
        <button class="btn" data-a="insert" title="Inserisce una riga vuota spostando in basso i canali (Ins)">Inserisci riga</button>
        <button class="btn" data-a="del" title="Cancella i canali selezionati lasciando la posizione vuota (Canc)">Cancella</button>
        <button class="btn" data-a="delc" title="Elimina i canali selezionati e fa risalire quelli successivi">Elimina e compatta</button>
        <span class="sep"></span>
        <button class="btn" data-a="up" title="Sposta su (Alt+↑)">↑</button>
        <button class="btn" data-a="down" title="Sposta giù (Alt+↓)">↓</button>
        <button class="btn" data-a="sort" title="Riordina i canali della vista (o solo quelli selezionati) secondo il dato scelto: chi non ha quel dato va in fondo">Ordina ▾</button>
        <button class="btn" data-a="compact" title="Elimina le posizioni vuote tra i canali">Compatta</button>
        ${d.zones ? '<button class="btn" data-a="tozone">Sposta in zona ▾</button>' : ''}
        <span class="sep"></span>
        <button class="btn" data-a="copy" title="Copia (Ctrl+C)">Copia</button>
        <button class="btn" data-a="cut" title="Taglia (Ctrl+X)">Taglia</button>
        <button class="btn" data-a="paste" title="Incolla nella posizione selezionata (Ctrl+V)">Incolla</button>
        <span class="sep"></span>
        <button class="btn" data-a="undo" title="Annulla (Ctrl+Z)">↶</button>
        <button class="btn" data-a="redo" title="Ripeti (Ctrl+Y)">↷</button>
        <span class="sep"></span>
        <button class="btn" data-a="checkall" title="Spunta tutti i canali della radio${d.zones ? ' (di tutte le zone)' : ''}">☑ Seleziona tutti</button>
        <button class="btn" data-a="uncheckall" title="Toglie la spunta a tutti i canali">☐ Deseleziona tutti</button>
        <button class="btn" data-a="bulk" title="Cambia insieme potenza, banda, scansione, subtoni o shift dei canali spuntati (o selezionati): il resto di ogni canale resta com'è">✎ Modifica in blocco…</button>
        <button class="btn primary" data-a="forward" title="Scrive i canali spuntati (o selezionati) in un'altra radio collegata con il cavo: scegli marca e modello, poi il programma controlla la compatibilità, adatta i canali, salva una copia di sicurezza della radio, scrive e verifica">📻 Inoltra ad altra radio…</button>
        <button class="btn" data-a="toarch" title="Aggiunge all'archivio ponti i canali spuntati (o selezionati)">→ Archivio</button>
        <button class="btn" data-a="import" title="Inserisce i canali di un altro file: K67 (.xlc), Bajeton (.dat), immagini .img di qualsiasi radio (anche di CHIRP), CSV di CHIRP, tabelle Excel/CSV">📥 Importa…</button>
        <button class="btn" data-a="export" title="Esporta i canali in Excel, CSV o CSV di CHIRP, oppure nel formato di un'altra radio">Esporta…</button>
        <label style="margin-left:6px;white-space:nowrap"><input type="checkbox" data-empty checked> mostra posizioni vuote</label>
      </div>
      ${d.zones ? '<div class="zonebar" data-zones></div>' : ''}
      <div class="content"><div class="gridwrap" data-grid></div></div>
      <div class="statusbar" data-status></div>`;
    $$('[data-a]', this.page).forEach(b => {
      const a = b.dataset.a;
      if (a === 'sort') {
        // 4.84: una voce per ogni dato che la radio tiene per canale (zona, locatore, banchi, modo…)
        attachMenu(b, chanSortKinds(d).map(k => ({ label: k.label, run: () => this.sort(k.key) })));
      } else if (a === 'tozone') {
        const items = [];
        for (let z = 0; z < d.zones; z++) items.push({ label: 'Zona ' + (z + 1), run: () => this.moveToZone(z) });
        attachMenu(b, items);
      } else b.addEventListener('click', () => this.action(a));
    });
    $('[data-empty]', this.page).addEventListener('change', e => { this.showEmpty = e.target.checked; this.render(); });
    const dv = $('[data-datver]', this.page);
    if (dv) {
      dv.value = (App.init.settings && App.init.settings.bajVer) || '1.0.8';
      dv.addEventListener('change', async () => {
        const ver = dv.value;
        try {
          const rv = await api('radio/datver', { ver }, { busyText: 'Conversione del file…' });
          if (App.init.settings) App.init.settings.bajVer = ver;
          if (this.loaded && rv.single !== undefined) this.setLayout(rv.single);
          if (this.loaded && this.datVer && this.datVer !== ver) {
            this.datVer = ver;
            this.syncDivide();
            this.dirty = true;
            App.onDirty();
            this.render();
            toast(`File convertito per BT-11_CPS v${ver}: salvalo per usarlo con quella versione del programma.`);
          } else toast(`I nuovi file e le letture dalla radio saranno nel formato di BT-11_CPS v${ver}.`);
        } catch (e) { dv.value = this.datVer || '1.0.8'; reportError(e); }
      });
    }
    const dvd = $('[data-divide]', this.page);
    if (dvd) {
      dvd.addEventListener('change', async () => {
        try {
          const b = this.baseDef;
          const values = b.generic ? { [b.divide]: dvd.value === '1' ? b.divideAll : b.divideZones } : { divide_ch: dvd.value };
          const res = await api('radio/settings/set', { kind: this.kind, values }, { busyText: 'Applicazione…' });
          this.dirty = true;
          App.onDirty();
          this.setLayout(!!res.single);
          this.render();
          toast(res.single ? `Canali in un unico elenco (${b.slots}): salva il file o scrivi nella radio per conservare la scelta.`
            : `Canali divisi in ${b.zones} zone da ${b.perZone}: salva il file o scrivi nella radio per conservare la scelta.`);
        } catch (e) { reportError(e); this.syncDivide(); }
      });
    }
    this.grid = new Grid($('[data-grid]', this.page), {
      columns: this.columns(),
      checkbox: true,
      onCheck: (ids, on) => this.setChecked(ids, on),
      onCheckAll: on => this.setChecked(this.rows().filter(r => r.ch).map(r => r.id), on),
      getRows: () => this.rows(),
      onEdit: (row, col, val) => this.edit(row, col, val),
      onKey: e => this.onKey(e),
      onSelChange: () => this.renderStatus(),
      editRedirect: (row, col) => (!row.ch && col.key !== 'rx') ? 'rx' : null,
      emptyText: () => this.loaded ? 'Nessun canale in questa vista.' : '',
    });
    this.grid.wrap.addEventListener('contextmenu', e => this.contextMenu(e));
    this.render();
  }

  columns() {
    const d = this.def;
    const cols = [
      { key: 'pos', title: d.zones ? 'Pos.' : 'N°', width: 58, cls: 'pos', text: r => this.posText(r.id) },
      { key: 'name', title: 'Nome', width: d.nameMax * 9 + 30, cls: 'name', text: r => r.ch ? r.ch.name : '',
        edit: { type: 'text', value: r => r.ch ? r.ch.name : '', maxlength: () => d.nameMax } },
      { key: 'rx', title: 'RX (MHz)', width: 100, cls: 'num', text: r => r.ch ? fmtMHz(r.ch.rx) : '',
        bad: r => r.ch && this.outOfBand(r.ch.rx), cellTip: r => r.ch && this.outOfBand(r.ch.rx) ? 'Fuori dalle gamme della radio' : '',
        edit: { type: 'text', value: r => r.ch ? fmtMHz(r.ch.rx) : '' } },
      { key: 'shift', title: 'Shift', width: 72, cls: 'num', text: r => r.ch && !r.ch.txOff ? fmtShift(r.ch.rx, r.ch.tx) : '', tip: 'Shift in MHz (es. -0.6, +1.6, +5); vuoto = isofrequenza',
        edit: { type: 'text', value: r => r.ch ? fmtShift(r.ch.rx, r.ch.tx).replace('split', '') : '' } },
      { key: 'tx', title: 'TX (MHz)', width: 100, cls: 'num', text: r => r.ch ? (r.ch.txOff ? 'OFF' : fmtMHz(r.ch.tx)) : '',
        tip: d.generic && !d.noTxOff ? 'Frequenza di trasmissione; OFF = canale di sola ricezione' : '',
        bad: r => r.ch && !r.ch.txOff && this.outOfBand(r.ch.tx), edit: { type: 'text', value: r => r.ch ? (r.ch.txOff ? 'OFF' : fmtMHz(r.ch.tx)) : '' } },
      { key: 'txTone', title: 'Tono TX', width: 76, cls: 'num', text: r => r.ch ? (r.ch.dig ? '—' : fmtTone(r.ch.txTone)) : '', tip: 'Subtono trasmesso (per aprire il ponte): CTCSS es. 88.5, oppure DCS es. D023N / D023I',
        edit: { type: 'tone', value: r => r.ch ? r.ch.txTone : '' } },
      { key: 'rxTone', title: 'Tono RX', width: 76, cls: 'num', text: r => r.ch ? (r.ch.dig ? '—' : fmtTone(r.ch.rxTone)) : '', tip: 'Subtono in ricezione (squelch a tono): CTCSS es. 88.5, oppure DCS es. D023N / D023I',
        edit: { type: 'tone', value: r => r.ch ? r.ch.rxTone : '' } },
      { key: 'power', title: 'Potenza', width: d.powerLabels ? 96 : 72, text: r => r.ch ? powerLabel(d, r.ch.power) : '',
        edit: { type: 'select', options: () => d.powers.map(p => ({ value: p, label: powerLabel(d, p) })), value: r => r.ch ? r.ch.power : 0 } },
    ];
    if (d.digital) cols.splice(2, 0, { key: 'mode', title: 'Modo', width: 86, text: r => r.ch ? (r.ch.dig ? d.digital : 'Analogico') : '',
      tip: 'Canale analogico (FM) o digitale (' + d.digital + '); sui canali digitali i subtoni non si usano e le impostazioni digitali restano quelle della radio',
      edit: { type: 'select', options: [{ value: '0', label: 'Analogico' }, { value: '1', label: d.digital }], value: r => r.ch && r.ch.dig ? '1' : '0' } });
    if (d.narrow !== false) cols.push({ key: 'narrow', title: 'Banda', width: 70, text: r => r.ch ? (r.ch.narrow ? 'Stretta' : 'Larga') : '', tip: 'Larghezza di banda: Larga 25 kHz, Stretta 12,5 kHz',
      edit: { type: 'select', options: [{ value: '0', label: 'Larga' }, { value: '1', label: 'Stretta' }], value: r => r.ch && r.ch.narrow ? '1' : '0' } });
    if (d.hasScan) cols.push({ key: 'scan', title: 'Scan', width: 52, text: r => r.ch ? (r.ch.scan ? 'Sì' : 'No') : '',
      edit: { type: 'select', options: [{ value: '1', label: 'Sì' }, { value: '0', label: 'No' }], value: r => r.ch && r.ch.scan ? '1' : '0' } });
    // 4.66: zona del canale (Ferrite, Hiram): sul display la radio mostra i canali per zona
    if (d.chanZones) cols.push({ key: 'czone', title: 'Zona', width: 150, text: r => r.ch ? this.chanZoneText(r.ch.zone) : '',
      tip: 'Zona del canale: sul display la radio mostra i canali per zona',
      edit: { type: 'select', options: () => this.chanZoneOptions(), value: r => r.ch && r.ch.zone ? String(r.ch.zone) : '0' } });
    // 4.71: posizione del ponte (Ferrite, Hiram, OpenGD77): la radio la usa per la distanza e per i canali vicini
    if (d.chanLoc) cols.push({ key: 'loc', title: 'Locatore', width: 150, text: r => r.ch ? (r.ch.loc || '') : '',
      tip: 'Posizione del ponte: locatore (es. JN61FV) oppure latitudine e longitudine in gradi (es. 41.9028, 12.4964); vuoto = nessuna. La radio la usa per le funzioni legate alla distanza dal ponte, come la «Local zone» di Ferrite e Hiram',
      edit: { type: 'text', value: r => r.ch ? (r.ch.loc || '') : '', maxlength: () => 26 } });
    // 4.72: banchi del canale (BJ-8300 con TEMPRA): un canale può stare in più banchi
    // 4.103: dati dei canali DMR (Ailunce HD1 e HD2); vuoti sui canali analogici
    if (d.dmrCols) {
      const dv = (r, k) => r.ch && r.ch.dig && r.ch[k] != null ? String(r.ch[k]) : '';
      cols.push({ key: 'cc', title: 'Codice colore', width: 112, text: r => dv(r, 'cc'),
        tip: 'Codice colore del canale DMR, da 0 a 15: deve essere quello del ponte',
        edit: { type: 'text', value: r => dv(r, 'cc'), maxlength: () => 2 } });
      cols.push({ key: 'slot', title: 'Slot', width: 52, text: r => dv(r, 'slot'),
        tip: 'Slot del canale DMR: 1 oppure 2',
        edit: { type: 'text', value: r => dv(r, 'slot'), maxlength: () => 1 } });
      // 4.104: su alcune radio il contatto si sceglie solo fra quelli che ci sono già; su altre la colonna non c'è
      if (d.dmrCont !== 'none') cols.push({ key: 'contact', title: 'Contatto', width: 110, text: r => dv(r, 'contact'),
        tip: d.dmrCont === 'pick'
          ? 'Chi chiama il canale DMR: il numero del gruppo (es. 222), «P» e il numero per una chiamata privata (es. P2221234), «*» per la chiamata a tutti; vuoto = nessun contatto. Deve essere un contatto che la radio ha già: il programma non ne aggiunge'
          : 'Chi chiama il canale DMR: il numero del gruppo (es. 222), «P» e il numero per una chiamata privata (es. P2221234), «*» per la chiamata a tutti; vuoto = nessun contatto. Un contatto che manca nella radio viene aggiunto',
        edit: { type: 'text', value: r => dv(r, 'contact'), maxlength: () => 9 } });
      // 4.104: gruppi di ricezione del canale
      if (d.dmrRx) cols.push({ key: 'rxGroups', title: 'Gruppi RX', width: 130, text: r => dv(r, 'rxGroups'),
        tip: `Gruppi che il canale DMR ascolta (lista di ricezione): i numeri dei gruppi separati da virgole (es. 222, 2221), al massimo ${d.dmrRx}; vuoto = nessuno. Liste e contatti che mancano nella radio vengono aggiunti`,
        edit: { type: 'text', value: r => dv(r, 'rxGroups'), maxlength: () => d.dmrRx * 9 } });
    }
    if (d.chanBanks) cols.push({ key: 'banks', title: d.banksZones ? 'Zone' : 'Banchi', width: 110, text: r => r.ch ? (r.ch.banks || '') : '',
      tip: d.banksZones ? 'Zone di cui fa parte il canale: i numeri separati da una virgola (es. 1,3); vuoto = nessuna. Un canale può stare in più zone'
        : 'Banchi di cui fa parte il canale: i numeri separati da una virgola (es. 1,3); vuoto = nessuno. Un canale può stare in più banchi',
      edit: { type: 'text', value: r => r.ch ? (r.ch.banks || '') : '', maxlength: () => d.banksZones ? 120 : 48 } });
    return cols;
  }

  // 4.66: zona del canale (0 = nessuna); senza i nomi letti dalla radio resta il numero
  chanZoneText(z) { return !z ? '' : this.zoneNames && this.zoneNames[z - 1] ? z + ' · ' + this.zoneNames[z - 1] : 'Zona ' + z; }
  chanZoneOptions() {
    const out = [{ value: '0', label: '—' }];
    (this.zoneNames || []).forEach((n, z) => out.push({ value: String(z + 1), label: (z + 1) + ' · ' + n }));
    return out;
  }

  // 4.66: i canali scelti passano tutti nella stessa zona (o in nessuna)
  async assignChanZone() {
    if (!this.loaded) { toast('Leggi prima la radio o apri un suo file.'); return; }
    if (this.grid.editing) await this.grid.commitEdit();
    const cs = this.checkedSlots(), picked = cs.length ? cs : this.selected().filter(i => this.chans[i]);
    if (!picked.length) { toast('Seleziona prima i canali da spostare.'); return; }
    const r = await api('radio/zonenames', { kind: this.kind });
    if (!r.available) { await alertDlg('Nomi delle zone', r.reason); return; }
    this.zoneNames = r.names;
    if (!r.names.length) { toast('Crea prima una zona con «✎ Nomi delle zone…».', true); return; }
    const opts = this.chanZoneOptions().map(o => `<option value="${o.value}">${esc(o.label)}</option>`).join('');
    const m = openModal(`<div class="dialog"><header>Assegna alla zona…</header><div class="body">
      <div class="row"><label class="l">Zona</label><select data-cz style="flex:1" class="notr">${opts}</select></div></div>
      <footer><button class="btn" data-no>Annulla</button><button class="btn primary" data-ok>Applica</button></footer></div>`);
    $('[data-cz]', m.el).value = '1';
    m.el.querySelector('[data-no]').onclick = () => m.close();
    m.el.querySelector('[data-ok]').onclick = () => {
      const z = +$('[data-cz]', m.el).value;
      const inZone = this.chans.filter((c, i) => c && c.zone === z && !picked.includes(i)).length;
      if (z && this.def.zoneCap && inZone + picked.length > this.def.zoneCap) { toast(`Nella zona ${z} ci sono solo ${this.def.zoneCap - inZone} posizioni libere.`, true); return; }
      m.close();
      this.snapshot();
      picked.forEach(i => {
        const old = this.chans[i], ch = Object.assign({}, old);
        if (z) ch.zone = z; else delete ch.zone;
        if (this.chk.has(old)) this.chk.add(ch);
        this.chans[i] = ch;
      });
      this.changed();
      if (z) toast(`Spostati ${picked.length} canali nella zona ${z}.`);
    };
  }

  posText(i) {
    const d = this.def;
    if (!d.zones) return String(i + (d.first == null ? 1 : d.first));
    const z = Math.floor(i / d.perZone) + 1, n = i % d.perZone + 1;
    return this.zone < 0 ? z + '/' + n : String(n);
  }

  range() {
    const d = this.def;
    if (!d.zones || this.zone < 0) return [0, d.slots];
    return [this.zone * d.perZone, (this.zone + 1) * d.perZone];
  }

  rows() {
    if (!this.loaded) return [];
    const [a, b] = this.range();
    const out = [];
    for (let i = a; i < b; i++) {
      if (this.def.zones && this.zone < 0 && i % this.def.perZone === 0) {
        const n = this.usedIn(i, i + this.def.perZone);
        if (this.showEmpty || n) out.push({ head: 'Zona ' + (i / this.def.perZone + 1) + ' — ' + n + ' canali', id: 'z' + i });
      }
      const ch = this.chans[i];
      if (!ch && !this.showEmpty) continue;
      out.push({ id: i, ch, cls: ch ? '' : 'empty', checked: !!ch && this.chk.has(ch), nochk: !ch });
    }
    return out;
  }

  usedIn(a, b) { let n = 0; for (let i = a; i < b; i++) if (this.chans[i]) n++; return n; }

  outOfBand(hz) {
    const bands = this.def.generic ? this.def.bands : this.kind === 'k67' ? this.bands : null;
    if (!bands || !bands.length) return false;
    return !bands.some(b => hz >= b.lo && hz <= b.hi);
  }

  render() {
    const info = $('[data-info]', this.page);
    if (this.loaded) {
      info.innerHTML = this.path ? `File: <b>${esc(this.path)}</b>${this.dirty ? ' — <span style="color:#b26a00">modificato, non salvato</span>' : ''}`
        : this.fromRadio ? `<b>Canali della radio</b> ${this.dirty ? '<span style="color:#b26a00">— modificati, non ancora scritti nella radio né salvati in un file</span>' : '(gli stessi della radio; non ancora salvati in un file)'}`
        : `<b>Nuovo file</b> (non ancora salvato)`;
    } else info.textContent = 'Nessun file aperto';
    $$('[data-edit] .btn', this.page).forEach(b => b.disabled = !this.loaded);
    $$('[data-a="save"],[data-a="saveas"],[data-a="cwrite"]', this.page).forEach(b => b.disabled = !this.loaded);
    if (this.loaded) {
      $('[data-a="undo"]', this.page).disabled = !this.undoStack.length;
      $('[data-a="redo"]', this.page).disabled = !this.redoStack.length;
    }
    this.renderZones();
    if (!this.loaded && this.def.generic) {
      const d = this.def;
      this.grid.wrap.innerHTML = `<div class="welcome"><h2>${esc(d.name)}</h2>
        <p>Leggi i canali dalla radio con il cavo di programmazione, oppure apri un file <b>.img</b> della radio (anche salvato con CHIRP).
        Le impostazioni della radio restano quelle lette: qui si modificano canali e ponti, poi li puoi scrivere nella radio e salvare in un file .img
        (apribile anche con CHIRP).</p>
        <p class="note">${d.slots} canali · nomi fino a ${d.nameMax} caratteri · potenze: ${esc(d.powers.map(p => powerLabel(d, p)).join(', '))}${d.notes ? '<br>' + esc(d.notes) : ''}</p>
        <div class="actions"><button class="btn primary" data-w="cread">📻 Leggi dalla radio…</button><button class="btn" data-w="open">📂 Apri file .img…</button></div></div>`;
      $('[data-w="cread"]', this.grid.wrap).onclick = () => this.action('cread');
      $('[data-w="open"]', this.grid.wrap).onclick = () => this.action('open');
    } else if (!this.loaded) {
      this.grid.wrap.innerHTML = `<div class="welcome"><h2>${esc(this.def.name)}</h2>
        <p>Leggi i canali direttamente dalla radio con il cavo di programmazione, oppure apri un file ${esc(this.def.ext)}
        salvato con il programma della radio, oppure crea un file nuovo. Dopo le modifiche puoi scrivere i canali nella radio
        e salvarli in un file ${esc(this.def.ext)}.</p>
        <div class="actions"><button class="btn primary" data-w="cread">📻 Leggi dalla radio…</button><button class="btn" data-w="open">📂 Apri file ${esc(this.def.ext)}…</button><button class="btn" data-w="new">Nuovo file vuoto</button></div></div>`;
      $('[data-w="cread"]', this.grid.wrap).onclick = () => this.action('cread');
      $('[data-w="open"]', this.grid.wrap).onclick = () => this.action('open');
      $('[data-w="new"]', this.grid.wrap).onclick = () => this.action('new');
    } else this.grid.render();
    this.renderStatus();
    const dot = document.getElementById('dot-' + this.kind);
    if (dot) dot.className = 'dot' + (this.dirty ? ' dirty' : '');
  }

  renderZones() {
    const bar = $('[data-zones]', this.page);
    if (!bar) return;
    if (!this.loaded) { bar.innerHTML = ''; return; }
    const d = this.def;
    let html = '';
    const ztip = this.zoneNames ? 'Doppio clic per dare un nome alla zona' : '';
    for (let z = 0; z < d.zones; z++) {
      const n = this.usedIn(z * d.perZone, (z + 1) * d.perZone);
      html += `<button class="zonebtn ${this.zone === z ? 'active' : ''}" data-z="${z}"${ztip ? ` title="${ztip}"` : ''}>${this.zoneLabelHTML(z)}<span class="n">${n}</span></button>`;
    }
    html += `<button class="zonebtn ${this.zone < 0 ? 'active' : ''}" data-z="-1">Tutte</button>`;
    bar.innerHTML = html;
    $$('[data-z]', bar).forEach(b => {
      b.onclick = () => { this.zone = +b.dataset.z; this.grid.sel.clear(); this.grid.cur.r = 0; this.render(); this.grid.wrap.focus(); };
      if (this.zoneNames && +b.dataset.z >= 0) b.ondblclick = () => this.editZoneNames(+b.dataset.z).catch(reportError);
    });
  }

  // 4.11: nome della zona z: quello dato alla zona, altrimenti «Zona N»
  zoneName(z) { return (this.zoneNames && this.zoneNames[z]) || ''; }
  zoneLabel(z) { const n = this.zoneName(z); return n ? `${z + 1} · ${n}` : `Zona ${z + 1}`; }
  zoneLabelHTML(z) { const n = this.zoneName(z); return n ? `${z + 1} · <span class="notr">${esc(n)}</span>` : `Zona ${z + 1}`; }

  // 4.11: nomi delle zone della memoria aperta (se la radio e il file li hanno)
  async refreshZoneNames() {
    const had = !!this.zoneNames;
    this.zoneNames = null;
    if (this.baseDef.zoneNames && this.loaded) {
      try {
        const r = await api('radio/zonenames', { kind: this.kind }, { quiet: true });
        if (r.available) this.zoneNames = r.names;
      } catch (e) { /* restano «Zona 1», «Zona 2»… */ }
    }
    if (had || this.zoneNames) { this.renderZones(); this.renderStatus(); if (this.baseDef.chanZones && this.grid) this.grid.render(true); }
  }

  // 4.11: «Modifica in blocco»: le voci scelte cambiano in tutti i canali spuntati
  // (o selezionati); le altre voci di ogni canale restano come sono
  async bulkEdit() {
    if (!this.loaded) return;
    if (this.grid.editing) await this.grid.commitEdit();
    const { slots, how } = this.chosenSlots();
    if (!slots.length) { toast('Spunta prima i canali da modificare (oppure selezionali con clic, Maiusc+clic, Ctrl+clic).'); return; }
    const d = this.def;
    const keep = '<option value="">— non cambiare —</option>';
    const sel = (key, label, opts) => `<div class="row"><label class="l">${esc(label)}</label><select data-b="${key}" style="flex:1">${keep}${opts.map(o => `<option value="${esc(String(o[0]))}">${esc(o[1])}</option>`).join('')}</select></div>`;
    const inp = (key, label, ph) => `<div class="row"><label class="l">${esc(label)}</label><input type="text" data-b="${key}" style="flex:1" placeholder="${esc(ph)}" spellcheck="false"></div>`;
    let rows = sel('power', 'Potenza', d.powers.map(p => [p, powerLabel(d, p)]));
    if (d.narrow !== false) rows += sel('narrow', 'Banda', [['0', 'Larga'], ['1', 'Stretta']]);
    if (d.hasScan) rows += sel('scan', 'Scan', [['1', 'Sì'], ['0', 'No']]);
    rows += inp('txTone', 'Tono TX', 'non cambiare (OFF = nessun tono; es. 88.5, D023N)');
    rows += inp('rxTone', 'Tono RX', 'non cambiare (OFF = nessun tono; es. 88.5, D023N)');
    rows += inp('shift', 'Shift', 'non cambiare (es. -0.6, +1.6, 0)');
    if (d.generic && !d.noTxOff) rows += sel('txOff', 'Trasmissione', [['0', 'consentita'], ['1', 'solo ricezione (TX OFF)']]);
    const m = openModal(`<div class="dialog mid"><header>Modifica in blocco: ${plural(slots.length, 'canale', 'canali')} ${how}</header><div class="body">
      <p class="note">Si cambiano solo le voci scelte; nomi, frequenze e le altre voci restano come sono. I subtoni non si mettono sui canali digitali.</p>
      ${rows}<p class="note" data-berr style="color:var(--bad)"></p></div>
      <footer><button class="btn" data-no>Annulla</button><button class="btn primary" data-ok>Applica</button></footer></div>`);
    const val = k => { const e = m.el.querySelector(`[data-b="${k}"]`); return e ? e.value.trim() : ''; };
    const err = t => { m.el.querySelector('[data-berr]').textContent = t; };
    m.el.querySelector('[data-no]').onclick = () => m.close();
    m.el.querySelector('[data-ok]').onclick = () => {
      const ch = {};
      for (const k of ['power', 'narrow', 'scan', 'txOff']) if (val(k) !== '') ch[k] = val(k);
      for (const k of ['txTone', 'rxTone']) {
        const v = val(k);
        if (v === '') continue;
        const t = normTone(v);
        if (t == null) { err(`${k === 'txTone' ? 'Tono TX' : 'Tono RX'}: tono non valido (es. 88.5, D023N, D023I, OFF).`); return; }
        if (t.startsWith('D') && this.kind === 'baj' && !(App.init.dcsBaj || []).includes(t)) { err(`Codice DCS ${t} non disponibile sulla Bajeton 8300.`); return; }
        if (t.startsWith('D') && d.generic && !d.dcs.has(t)) { err(`Codice DCS ${t} non disponibile sulla ${d.name}.`); return; }
        ch[k] = t;
      }
      if (val('shift') !== '') {
        const off = parseShift(val('shift'));
        if (off == null) { err('Shift non valido (es. -0.6, +1.6, +5, 0).'); return; }
        ch.shift = off;
      }
      if (!Object.keys(ch).length) { m.close(); return; }
      let changed = 0, skipped = 0;
      const out = new Map();
      for (const i of slots) {
        const old = this.chans[i];
        if (!old) continue;
        const c = clone(old);
        if ('power' in ch) c.power = +ch.power;
        if ('narrow' in ch) c.narrow = ch.narrow === '1';
        if ('scan' in ch) c.scan = ch.scan === '1';
        if ('txTone' in ch || 'rxTone' in ch) {
          if (c.dig) skipped++;
          else { if ('txTone' in ch) c.txTone = ch.txTone; if ('rxTone' in ch) c.rxTone = ch.rxTone; }
        }
        if ('txOff' in ch) { if (ch.txOff === '1') { c.txOff = true; c.tx = c.rx; } else if (c.txOff) { delete c.txOff; c.tx = c.rx; } }
        if ('shift' in ch && !c.txOff) {
          const tx = c.rx + ch.shift;
          if (tx <= 0 || tx >= 1e9) { err(`Shift non valido per il canale ${this.posText(i)} (${fmtMHz(c.rx)} MHz).`); return; }
          c.tx = tx;
        }
        if (JSON.stringify(c) !== JSON.stringify(old)) { out.set(i, c); changed++; }
      }
      m.close();
      if (!changed) { toast(skipped ? 'Nessun canale cambiato (i subtoni non si mettono sui canali digitali).' : 'Nessun canale cambiato: avevano già questi valori.'); return; }
      this.snapshot();
      for (const [i, c] of out) { const old = this.chans[i]; if (this.chk.has(old)) this.chk.add(c); this.chans[i] = c; }
      this.changed();
      const bad = [...out.keys()].filter(i => this.outOfBand(out.get(i).tx) && !out.get(i).txOff).length;
      toast(`Modificati ${plural(changed, 'canale', 'canali')}` + (skipped ? ` (subtoni non messi su ${plural(skipped, 'canale digitale', 'canali digitali')})` : '') +
        (bad ? ` · attenzione: ${bad} con la trasmissione fuori dalle gamme della radio` : '') + '.', !!bad);
    };
  }

  // 4.11: finestra «Nomi delle zone» (focus: zona da modificare)
  async editZoneNames(focus) {
    if (!this.loaded) { toast('Leggi prima la radio o apri un suo file.'); return; }
    if (this.grid.editing) await this.grid.commitEdit();
    const r = await api('radio/zonenames', { kind: this.kind });
    if (!r.available) { await alertDlg('Nomi delle zone', r.reason); return; }
    const d = this.baseDef;
    const usedOf = z => d.chanZones ? this.chans.filter(c => c && c.zone === z + 1).length : d.zones && d.perZone ? this.usedIn(z * d.perZone, (z + 1) * d.perZone) : -1;
    const row = (v, z) => {
      const n = usedOf(z), used = n >= 0 ? ` <span class="note">(${plural(n, 'canale', 'canali')})</span>` : '';
      return `<div class="row"><label class="l">Zona ${z + 1}${used}</label><input type="text" data-zn="${z}" maxlength="${r.max}" value="${esc(v)}"
        placeholder="${r.required ? '' : 'nessun nome'}" style="flex:1" spellcheck="false"></div>`;
    };
    const note = (r.gb ? `Fino a ${r.max} caratteri: lettere senza accenti, cifre, simboli e caratteri cinesi (un carattere cinese conta come 2).`
      : `Fino a ${r.max} caratteri: lettere senza accenti, cifre e simboli.`) +
      (r.required ? ' Ogni zona deve avere un nome.' : ' Una zona senza nome resta come la mostra la radio.');
    // 4.66: elenco che si allunga e si accorcia (Ferrite, Hiram)
    const resize = r.resize ? `<div style="margin-top:8px"><button class="btn" data-zadd>＋ Aggiungi una zona</button> <button class="btn" data-zdel>− Togli l'ultima zona</button></div>
      <p class="note">Una zona tolta lascia i suoi canali senza zona.</p>` : '';
    const m = openModal(`<div class="dialog mid"><header>Nomi delle zone — ${esc(this.def.name)}</header><div class="body">
      <p class="note">${esc(note)}</p><div class="zonenames" style="max-height:60vh;overflow:auto">${r.names.map(row).join('')}</div>${resize}
      <p class="note">I nomi si scrivono nella radio con «📻 Scrivi nella radio…», insieme ai canali, e si salvano nel file.</p></div>
      <footer><button class="btn" data-no>Annulla</button><button class="btn primary" data-ok>Applica</button></footer></div>`);
    let inputs = $$('[data-zn]', m.el);
    if (focus >= 0 && inputs[focus]) setTimeout(() => { inputs[focus].focus(); inputs[focus].select(); }, 40);
    m.el.querySelector('[data-no]').onclick = () => m.close();
    const apply = async () => {
      const names = inputs.map(i => i.value.trim());
      if (names.length === r.names.length && names.every((n, z) => n === r.names[z])) { m.close(); return; }
      try {
        const res = await api('radio/zonenames', { kind: this.kind, set: true, names }, { busyText: 'Applicazione…' });
        m.close();
        this.zoneNames = res.names;
        // 4.66: i canali delle zone tolte restano senza zona, come nella memoria
        if (d.chanZones) this.chans.forEach((c, i) => {
          if (c && c.zone > res.names.length) { const ch = Object.assign({}, c); delete ch.zone; if (this.chk.has(c)) this.chk.add(ch); this.chans[i] = ch; }
        });
        this.dirty = true;
        App.onDirty();
        this.render();
        App.saveSession();
        toast('Nomi delle zone applicati alla memoria della radio: salva il file o scrivi nella radio per conservarli.');
      } catch (e) { reportError(e); }
    };
    const onEnter = i => i.addEventListener('keydown', e => { if (e.key === 'Enter') apply(); });
    if (r.resize) {
      const box = $('.zonenames', m.el);
      const relist = (names, focusLast) => {
        box.innerHTML = names.map(row).join('');
        inputs = $$('[data-zn]', m.el);
        inputs.forEach(onEnter);
        if (focusLast && inputs.length) { inputs[inputs.length - 1].focus(); box.scrollTop = box.scrollHeight; }
      };
      $('[data-zadd]', m.el).onclick = () => {
        if (inputs.length >= r.resize) return; // la radio ne tiene al massimo r.resize
        relist(inputs.map(i => i.value).concat(['Zona ' + (inputs.length + 1)]), true);
        inputs[inputs.length - 1].select();
      };
      $('[data-zdel]', m.el).onclick = () => { if (inputs.length) relist(inputs.map(i => i.value).slice(0, -1), true); };
    }
    m.el.querySelector('[data-ok]').onclick = apply;
    inputs.forEach(onEnter);
  }

  renderStatus() {
    const st = $('[data-status]', this.page);
    if (!this.loaded) { st.textContent = ''; return; }
    const used = this.chans.filter(Boolean).length;
    const sel = this.grid.sel.size;
    // 4.11: ogni pezzo nel suo elemento, così si traduce da solo (e il nome della
    // zona scritto dall'utente resta com'è)
    const dot = '<span aria-hidden="true"> · </span>';
    let s = `<span>Canali programmati: ${used} su ${this.def.slots}</span>`;
    if (this.def.zones && this.zone >= 0) s += `${dot}<span>${this.zoneLabelHTML(this.zone)}</span><span>: </span><span>${this.usedIn(...this.range())} su ${this.def.perZone} canali in uso</span>`;
    const nChk = this.chans.filter(c => c && this.chk.has(c)).length;
    if (nChk) s += `${dot}<span>Spuntati: ${nChk}</span>`;
    if (sel) s += `${dot}<span>Selezionati: ${sel}</span>`;
    st.innerHTML = `<span>${s}</span><span>Doppio clic o Invio per modificare · tasto destro per il menu</span>`;
  }

  // ------------------------------------------------------------ stato e annulla
  snapshot() {
    this.undoStack.push(JSON.stringify(this.chans));
    if (this.undoStack.length > 60) this.undoStack.shift();
    this.redoStack = [];
  }
  changed() {
    this.dirty = true;
    App.onDirty();
    this.render();
    App.saveSession();
  }
  undo() {
    if (!this.undoStack.length) return;
    this.redoStack.push(JSON.stringify(this.chans));
    this.chans = JSON.parse(this.undoStack.pop());
    this.chk = new WeakSet();
    this.changed();
  }
  redo() {
    if (!this.redoStack.length) return;
    this.undoStack.push(JSON.stringify(this.chans));
    this.chans = JSON.parse(this.redoStack.pop());
    this.chk = new WeakSet();
    this.changed();
  }

  // Bajeton: scelta «Canali» visibile solo per i file della v1.0.9
  syncDivide() {
    const box = $('[data-dividebox]', this.page), sel = $('[data-divide]', this.page);
    if (!box) return;
    box.style.display = this.loaded && (this.baseDef.generic || this.datVer === '1.0.9') ? '' : 'none';
    sel.value = this.single ? '1' : '0';
  }

  // Bajeton: canali in 15 zone da 64 oppure in un unico elenco di 960 («tutti i
  // canali» dei file della v1.0.9 di BT-11_CPS, cbB_DivideCH), come il programma originale
  setLayout(single) {
    const base = this.baseDef;
    if (this.kind !== 'baj' && !(base.generic && base.divide)) return;
    const zones = single ? 0 : base.zones;
    this.single = !!single;
    if ((this.def.zones || 0) === zones) { this.syncDivide(); return; }
    this.def = Object.assign({}, base, { zones, perZone: single ? 0 : base.perZone });
    this.single = !!single;
    this.zone = 0;
    this.build();
    const dv = $('[data-datver]', this.page);
    if (dv && this.datVer) dv.value = this.datVer;
    this.syncDivide();
  }

  load(resp) {
    this.setLayout(!!resp.single);
    this.loaded = true;
    this.path = resp.path || '';
    this.fromRadio = false;
    this.chans = resp.channels.map(c => c || null);
    while (this.chans.length < this.def.slots) this.chans.push(null);
    this.chk = new WeakSet();
    this.bands = resp.bands || [];
    this.datVer = resp.datVer || '';
    const dv = $('[data-datver]', this.page);
    if (dv && this.datVer) dv.value = this.datVer;
    this.syncDivide();
    this.dirty = false;
    this.undoStack = []; this.redoStack = [];
    this.zone = this.def.zones ? 0 : 0;
    this.grid.sel.clear();
    this.grid.cur = { r: 0, c: 1 };
    App.onDirty();
    this.render();
    App.saveSession();
    this.refreshZoneNames();
  }

  // ------------------------------------------------------------ azioni
  async action(a) {
    try {
      switch (a) {
        case 'open': return await this.open();
        case 'new': return await this.newFile();
        case 'save': return await this.save(false);
        case 'saveas': return await this.save(true);
        case 'add': return this.add();
        case 'insert': return this.insertRow();
        case 'del': return this.deleteSel(false);
        case 'delc': return this.deleteSel(true);
        case 'up': return this.move(-1);
        case 'down': return this.move(1);
        case 'compact': return this.compact();
        case 'copy': return this.copy();
        case 'cut': return this.cut();
        case 'paste': return await this.paste();
        case 'undo': return this.undo();
        case 'redo': return this.redo();
        case 'forward': return await this.forward();
        case 'checkall': return this.checkAll(true);
        case 'uncheckall': return this.checkAll(false);
        case 'toarch': return await this.toArchive();
        case 'export': return await Dialogs.exportRadio(this);
        case 'import': return await this.importFile();
        case 'cread': return await this.cableRead();
        case 'cwrite': return await this.cableWrite();
        case 'firmware': return Firmware.open(this.def.fw, this.kind, (App.defaultCard(this.kind) || {}).id);
        case 'settings': return await RadioSettings.open(this);
        case 'zonenames': return await this.editZoneNames();
        case 'chanzone': return await this.assignChanZone();
        case 'bulk': return await this.bulkEdit();
      }
    } catch (e) { reportError(e); }
  }

  // canali da un file qualsiasi (3.7): adattati a questa radio e inseriti dove scegli
  async importFile() {
    let r;
    try { r = await api('radio/import', { kind: this.kind }, { busyText: 'Lettura del file…' }); } catch (e) { if (!e.cancel) reportError(e); return; }
    if (r.warnings && r.warnings.length) await alertDlg('Importa canali', `${r.desc}: alcune righe non sono state lette.`, r.warnings);
    toast(`${r.desc}: ${r.channels.length} canali da inserire.`);
    await Dialogs.insertInto(this, r.channels, r.kind);
  }

  async confirmDiscard() {
    if (!this.dirty) return true;
    return confirmDlg('Modifiche non salvate', `Le modifiche ai canali del ${this.def.name} non sono state salvate. Vuoi abbandonarle?`, 'Abbandona le modifiche');
  }

  async open(path) {
    if (!(await this.confirmDiscard())) return;
    const r = await api('radio/open', { radio: this.kind, path: path || '' }, { busyText: 'Apertura del file…' });
    const v = Views[r.kind] || App.openRadio(r.kind);
    if (r.kind !== this.kind) {
      if (!(await v.confirmDiscard())) return;
      toast(`Il file è della ${v.def.name}: aperto nella sua scheda.`);
    }
    v.load(r);
    App.showTab(r.kind);
    if (r.warnings && r.warnings.length) await alertDlg('File aperto con alcune segnalazioni', `${v.def.name}: controlla questi canali.`, r.warnings);
  }

  async newFile() {
    if (!(await this.confirmDiscard())) return;
    const r = await api('radio/new', { radio: this.kind });
    this.load(r);
    // 4.6: un file nuovo non contiene ancora nulla da perdere
    this.dirty = false;
    App.onDirty();
    this.render();
  }

  async save(saveAs) {
    if (!this.loaded) return;
    if (this.grid.editing) await this.grid.commitEdit();
    const r = await api('radio/save', { radio: this.kind, channels: this.chans, saveAs: !!saveAs }, { save: true, suggest: this.path, busyText: 'Salvataggio…' });
    this.path = r.path;
    this.dirty = false;
    this.fromRadio = false;
    App.onDirty();
    this.render();
    App.saveSession();
    if (r.warnings && r.warnings.length) await alertDlg('File salvato', `Salvato in ${r.path}. Segnalazioni:`, r.warnings);
    else toast('Salvato: ' + r.path);
  }

  // ------------------------------------------------------------ radio via cavo
  async cableRead() {
    if (!(await this.confirmDiscard())) return;
    const r = await Dialogs.cable(this, 'read');
    if (!r || !r.radio) return;
    // 4.6: la radio letta è l'altra versione della stessa radio (es. RT-950 Pro con
    // il firmware fino a 0.23 o dalla 0.24): i canali vanno nella sua scheda
    let v = this;
    if (r.radio.kind && r.radio.kind !== this.kind) {
      v = App.openRadio(r.radio.kind, false, this.card || '');
      if (!(await v.confirmDiscard())) return;
      toast(`La radio letta è una ${v.def.name}: canali aperti nella sua scheda.`);
    }
    v.load(r.radio);
    // dati letti dalla radio: non ancora salvati in un file, ma sono nella radio
    // (4.6: nessun avviso di dati non salvati finché non si modificano)
    v.path = '';
    v.fromRadio = true;
    v.dirty = false;
    App.onDirty();
    if (v !== this) App.showTab(v.kind);
    v.render();
    App.saveSession();
  }

  async cableWrite() {
    if (!this.loaded) return;
    if (this.grid.editing) await this.grid.commitEdit();
    if (!this.chans.some(Boolean)) { toast('Non ci sono canali da scrivere nella radio.', true); return; }
    await Dialogs.cable(this, 'write');
  }

  selected() {
    return this.grid.selectedIds().filter(i => typeof i === 'number').sort((a, b) => a - b);
  }
  cursorSlot() {
    const id = this.grid.curId();
    if (typeof id === 'number') return id;
    const s = this.selected();
    return s.length ? s[0] : this.range()[0];
  }
  setSel(ids, cur) { this.grid.setSelection(ids, cur != null ? cur : ids[0]); }

  freeSlots(from, n) {
    const [a, b] = this.range();
    const out = [];
    for (let i = Math.max(from, a); i < b && out.length < n; i++) if (!this.chans[i]) out.push(i);
    return out;
  }

  add() {
    const [a, b] = this.range();
    let slot = this.freeSlots(this.cursorSlot(), 1)[0];
    if (slot == null) slot = this.freeSlots(a, 1)[0];
    if (slot == null) { toast(this.def.zones && this.zone >= 0 ? 'Nessuna posizione libera in questa zona.' : 'Nessuna posizione libera.', true); return; }
    if (!this.showEmpty) { this.showEmpty = true; $('[data-empty]', this.page).checked = true; }
    this.setSel([slot], slot);
    this.grid.cur.c = 2;
    this.render();
    this.grid.ensureVisible();
    this.grid.startEdit();
  }

  insertRow() {
    const [a, b] = this.range();
    const c = this.cursorSlot();
    let gap = -1;
    for (let i = c; i < b; i++) if (!this.chans[i]) { gap = i; break; }
    if (gap < 0) { toast('Non ci sono posizioni libere dopo quella selezionata per far scorrere i canali.', true); return; }
    this.snapshot();
    for (let i = gap; i > c; i--) this.chans[i] = this.chans[i - 1];
    this.chans[c] = null;
    this.setSel([c], c);
    this.changed();
  }

  deleteSel(compactAfter) {
    const s = this.selected().filter(i => this.chans[i] || compactAfter);
    if (!s.length) { toast('Seleziona prima uno o più canali.'); return; }
    this.snapshot();
    if (!compactAfter) {
      for (const i of s) this.chans[i] = null;
    } else {
      const [a, b] = this.range();
      const set = new Set(s);
      const first = s[0];
      const rest = [];
      for (let i = first; i < b; i++) if (!set.has(i)) rest.push(this.chans[i]);
      for (let i = first; i < b; i++) this.chans[i] = i - first < rest.length ? rest[i - first] : null;
    }
    this.setSel([s[0]], s[0]);
    this.changed();
  }

  move(dir) {
    const s = this.selected();
    if (!s.length) return;
    const [a, b] = this.range();
    if (dir < 0 && s[0] - 1 < a) return;
    if (dir > 0 && s[s.length - 1] + 1 >= b) return;
    this.snapshot();
    const order = dir < 0 ? s : s.slice().reverse();
    for (const i of order) {
      const j = i + dir;
      const t = this.chans[j]; this.chans[j] = this.chans[i]; this.chans[i] = t;
    }
    const ns = s.map(i => i + dir);
    this.setSel(ns, this.cursorSlot() + dir);
    this.changed();
    this.grid.ensureVisible();
  }

  sortKey(key) { return chanSortFn(key); }

  sort(key) {
    if (!this.loaded) return;
    const s = this.selected().filter(i => this.chans[i]);
    this.snapshot();
    if (s.length >= 2) {
      const items = s.map(i => this.chans[i]).sort(this.sortKey(key));
      s.forEach((pos, k) => this.chans[pos] = items[k]);
      toast(`Ordinati ${s.length} canali selezionati (le posizioni occupate restano le stesse).`);
    } else {
      const [a, b] = this.range();
      const items = this.chans.slice(a, b).filter(Boolean).sort(this.sortKey(key));
      for (let i = a; i < b; i++) this.chans[i] = items[i - a] || null;
      toast(this.def.zones && this.zone >= 0 ? `Zona ${this.zone + 1} ordinata e compattata.` : 'Canali ordinati e compattati.');
    }
    this.changed();
  }

  compact() {
    const [a, b] = this.range();
    const items = this.chans.slice(a, b).filter(Boolean);
    this.snapshot();
    for (let i = a; i < b; i++) this.chans[i] = items[i - a] || null;
    this.changed();
  }

  copy() {
    const s = this.selected().filter(i => this.chans[i]);
    if (!s.length) { toast('Seleziona prima i canali da copiare.'); return false; }
    Clipboard.kind = this.kind;
    Clipboard.items = s.map(i => clone(this.chans[i]));
    const tsv = ['Nome\tRX (MHz)\tTX (MHz)\tTono TX\tTono RX\tPotenza\tBanda']
      .concat(Clipboard.items.map(c => [c.name, fmtMHz(c.rx), fmtMHz(c.tx), c.txTone, c.rxTone, POWERS[c.power], c.narrow ? 'Stretta' : 'Larga'].join('\t'))).join('\r\n');
    try { navigator.clipboard && navigator.clipboard.writeText(tsv).catch(() => {}); } catch (e) { /* facoltativo */ }
    toast(`Copiati ${s.length} canali. Seleziona la posizione di destinazione e premi Incolla (Ctrl+V).`);
    return true;
  }

  cut() {
    if (!this.copy()) return;
    this.deleteSel(false);
  }

  // prepara canali provenienti da altra radio o archivio
  async adaptFrom(kind, items, positions) {
    if (kind === this.kind) return { channels: items.map(clone), warnings: [] };
    return api('adapt', { to: this.kind, channels: items, pos: positions || [] });
  }

  // posiziona items a partire dalla cella attiva, chiedendo cosa fare se occupato
  async placeItems(items, srcKind, startSlot) {
    // 4.71: la posizione del ponte resta solo nelle radio che la tengono
    if (!this.def.chanLoc) items = items.map(c => { if (!c || !c.loc) return c; const n = Object.assign({}, c); delete n.loc; return n; });
    // 4.72: i banchi restano solo fra schede dello stesso tipo
    if (!this.def.chanBanks || srcKind !== this.kind) items = items.map(c => { if (!c || !c.banks) return c; const n = Object.assign({}, c); delete n.banks; return n; });
    const [a, b] = this.range();
    const start = startSlot != null ? startSlot : this.cursorSlot();
    const n = items.length;
    const targets = [];
    for (let i = start; i < start + n; i++) targets.push(i);
    const fits = start + n <= b;
    const occupied = fits ? targets.filter(i => this.chans[i]).length : 0;
    let mode = 'over';
    if (!fits || occupied) {
      const where = this.def.zones && this.zone >= 0 ? 'in questa zona' : '';
      const choices = [{ id: 'cancel', label: 'Annulla' }, { id: 'free', label: 'Usa solo le posizioni libere', primary: true }, { id: 'insert', label: 'Inserisci spostando in basso' }];
      if (fits) choices.push({ id: 'over', label: `Sovrascrivi ${occupied} canali` });
      const msg = fits ? `${occupied} delle ${n} posizioni a partire dalla ${this.posText(start)} sono già occupate.`
        : `Dalla posizione ${this.posText(start)} non ci sono ${n} posizioni ${where} fino alla fine.`;
      mode = await chooseDlg('Posizioni occupate', msg + '\nCome vuoi procedere?', choices);
      if (!mode || mode === 'cancel') return null;
    }
    let pos;
    if (mode === 'over') pos = targets;
    else if (mode === 'free') {
      pos = this.freeSlots(start, n);
      if (pos.length < n) {
        const tot = this.freeSlots(a, n * 2).length;
        throw new Error(`Posizioni libere insufficienti ${this.def.zones && this.zone >= 0 ? 'in questa zona' : ''} dalla posizione ${this.posText(start)}: ne servono ${n}, ne restano ${pos.length}` + (tot > pos.length ? ' (altre sono libere più in alto)' : '') + '.');
      }
    } else {
      // inserimento: gli esistenti scorrono in basso occupando i vuoti
      const seq = this.chans.slice(start, b);
      const merged = new Array(n).fill(null).concat(seq);
      // come «Inserisci riga»: i canali scendono fino alle prime posizioni vuote
      let excess = merged.length - (b - start);
      for (let k = n; k < merged.length && excess > 0;) {
        if (!merged[k]) { merged.splice(k, 1); excess--; } else k++;
      }
      if (excess > 0) throw new Error('Spazio insufficiente per inserire spostando in basso: libera qualche posizione.');
      pos = targets;
      const res = await this.adaptFrom(srcKind, items, pos);
      this.snapshot();
      for (let k = 0; k < merged.length; k++) this.chans[start + k] = merged[k];
      pos.forEach((p, k) => this.chans[p] = res.channels[k] || null);
      return { pos, warnings: res.warnings };
    }
    const res = await this.adaptFrom(srcKind, items, pos);
    this.snapshot();
    pos.forEach((p, k) => this.chans[p] = res.channels[k] || this.chans[p]);
    return { pos, warnings: res.warnings };
  }

  async paste() {
    if (!this.loaded) return;
    if (!Clipboard.items.length) { toast('Niente da incollare: prima copia dei canali o dei ponti.'); return; }
    const r = await this.placeItems(Clipboard.items, Clipboard.kind);
    if (!r) return;
    this.setSel(r.pos, r.pos[0]);
    this.changed();
    this.grid.ensureVisible();
    if (r.warnings && r.warnings.length) await alertDlg('Canali incollati con alcune modifiche', `Incollati ${r.pos.length} canali nel ${this.def.name}.`, r.warnings);
    else toast(`Incollati ${r.pos.length} canali.`);
  }

  moveToZone(z) {
    const s = this.selected().filter(i => this.chans[i]);
    if (!s.length) { toast('Seleziona prima i canali da spostare.'); return; }
    const d = this.def;
    const free = [];
    for (let i = z * d.perZone; i < (z + 1) * d.perZone && free.length < s.length; i++) if (!this.chans[i] || s.includes(i)) free.push(i);
    if (free.length < s.length) { toast(`Nella zona ${z + 1} ci sono solo ${free.length} posizioni libere.`, true); return; }
    this.snapshot();
    const items = s.map(i => this.chans[i]);
    s.forEach(i => this.chans[i] = null);
    free.forEach((p, k) => this.chans[p] = items[k]);
    this.zone = z;
    this.setSel(free, free[0]);
    this.changed();
    toast(`Spostati ${s.length} canali nella zona ${z + 1}.`);
  }

  // «Inoltra ad altra radio» (3.9.3, prima «Copia in…»): i canali spuntati (o
  // selezionati) vengono scritti via cavo nella radio scelta per marca e modello
  async forward() {
    if (!this.loaded) return;
    if (this.grid.editing) await this.grid.commitEdit();
    const { slots, how } = this.chosenSlots();
    if (!slots.length) { toast('Spunta prima i canali da inoltrare (oppure selezionali con clic, Maiusc+clic, Ctrl+clic).'); return; }
    await Dialogs.forward(this, slots.map(i => clone(this.chans[i])), how);
  }

  async toArchive() {
    const s = this.chosenSlots().slots;
    if (!s.length) { toast('Spunta (o seleziona) prima i canali da aggiungere all\'archivio.'); return; }
    Archive.addFromChannels(s.map(i => this.chans[i]), this.def.name);
  }

  // ------------------------------------------------------------ modifica celle
  async edit(row, col, val) {
    const d = this.def;
    const i = row.id;
    const old = this.chans[i];
    let ch = old ? clone(old) : null;
    val = String(val);
    switch (col.key) {
      case 'rx': {
        if (val.trim() === '' && !old) return null;
        const hz = parseFreq(val);
        if (hz == null) return 'Frequenza non valida (es. 145.6000 oppure 430.0250)';
        if (hz >= 1e9 && !d.generic) return 'Frequenza troppo alta per i file della radio';
        if (!ch) ch = { rx: hz, tx: hz, txTone: '', rxTone: '', power: d.powers[0] || 0, narrow: false, scan: true, name: '' };
        else if (ch.txOff) { ch.rx = hz; ch.tx = hz; }
        else { const off = ch.tx - ch.rx; ch.rx = hz; ch.tx = Math.abs(off) > 50e6 ? ch.tx : hz + off; }
        break;
      }
      case 'shift': {
        if (!ch) return null;
        if (val.trim().toLowerCase() === 'split') return 'Per un TX in un\'altra banda scrivi la frequenza nella colonna TX';
        const off = parseShift(val);
        if (off == null) return 'Shift non valido (es. -0.6, +1.6, +5, 0)';
        ch.tx = ch.rx + off;
        if (ch.tx <= 0 || ch.tx >= 1e9) return 'Shift non valido per questa frequenza';
        break;
      }
      case 'tx': {
        if (!ch) return null;
        if (/^\s*(off|no|-|—)\s*$/i.test(val)) {
          if (!d.generic || d.noTxOff) return 'Questa radio non permette canali di sola ricezione';
          ch.txOff = true; ch.tx = ch.rx;
          break;
        }
        delete ch.txOff;
        const hz = val.trim() === '' ? ch.rx : parseFreq(val);
        if (hz == null) return 'Frequenza non valida';
        if (hz >= 1e9) return 'Frequenza troppo alta per i file della radio';
        ch.tx = hz;
        break;
      }
      case 'txTone': case 'rxTone': {
        if (!ch) return null;
        if (ch.dig) return 'Canale digitale: i subtoni si usano solo sui canali analogici (cambia prima il modo)';
        if (val === fmtTone(ch[col.key])) return null;
        const t = normTone(val);
        if (t == null) return 'Tono non valido: scrivi un subtono CTCSS standard (es. 67.0, 88.5), un codice DCS (es. D023N, D023I invertito) oppure lascia vuoto per OFF';
        if (t.startsWith('D') && this.kind === 'baj' && !(App.init.dcsBaj || []).includes(t)) return 'Codice DCS non disponibile sulla Bajeton 8300 (sono ammessi i 104 codici standard, es. D023N, D754I)';
        if (t.startsWith('D') && d.generic && !d.dcs.has(t)) return `Codice DCS non disponibile sulla ${d.name}`;
        ch[col.key] = t;
        break;
      }
      case 'name': {
        if (!ch) return null;
        if (d.generic && !d.nameMax) return 'Questa radio non memorizza i nomi dei canali';
        let n = d.generic ? cleanNameFor(d, val) : asciiName(val);
        if (d.generic && n !== asciiName(val).trimEnd()) toast(`Nome adattato alla radio: «${n}» (max ${d.nameMax} caratteri ammessi)`);
        if (n.length > d.nameMax) { n = n.slice(0, d.nameMax); toast(`Nome accorciato a ${d.nameMax} caratteri.`); }
        ch.name = n;
        break;
      }
      case 'power': if (!ch) return null; ch.power = +val; break;
      case 'mode':
        if (!ch) return null;
        if (val === '1') { ch.dig = true; ch.txTone = ''; ch.rxTone = ''; } else delete ch.dig;
        break;
      case 'narrow': if (!ch) return null; ch.narrow = val === '1'; break;
      case 'scan': if (!ch) return null; ch.scan = val === '1'; break;
      case 'czone': if (!ch) return null; if (+val) ch.zone = +val; else delete ch.zone; break;
      case 'loc': { // 4.71
        if (!ch) return null;
        const l = locNorm(val);
        if (l == null) return 'Posizione non valida: scrivi un locatore (es. JN61FV) oppure latitudine e longitudine in gradi (es. 41.9028, 12.4964)';
        if (l) ch.loc = l; else delete ch.loc;
        break;
      }
      case 'cc': case 'slot': case 'contact': { // 4.103
        if (!ch) return null;
        const v = String(val == null ? '' : val).trim().toUpperCase();
        if (!ch.dig) return v ? 'Questo dato vale solo sui canali digitali (cambia prima il modo)' : null;
        if (col.key === 'cc') {
          if (v && !(/^\d{1,2}$/.test(v) && +v <= 15)) return 'Codice colore non valido: scrivi un numero da 0 a 15';
          if (v) ch.cc = String(+v); else delete ch.cc;
        } else if (col.key === 'slot') {
          if (v && v !== '1' && v !== '2') return 'Slot non valido: 1 oppure 2';
          if (v) ch.slot = +v; else delete ch.slot;
        } else {
          if (v && !(v === '*' || (/^P?\d{1,8}$/.test(v) && +v.replace('P', '') >= 1 && +v.replace('P', '') <= 16777215))) return 'Contatto non valido: scrivi il numero del gruppo (es. 222), «P» e il numero per una chiamata privata (es. P2221234) oppure «*» per la chiamata a tutti';
          if (v) ch.contact = v; else delete ch.contact;
        }
        break;
      }
      case 'rxGroups': { // 4.104
        if (!ch) return null;
        const v = String(val == null ? '' : val).trim();
        if (!ch.dig) return v ? 'Questo dato vale solo sui canali digitali (cambia prima il modo)' : null;
        const g = rxGroupsNorm(v, this.def.dmrRx);
        if (g == null) return `Gruppi di ricezione non validi: scrivi i numeri dei gruppi separati da virgole (es. 222, 2221), al massimo ${this.def.dmrRx}`;
        if (g) ch.rxGroups = g; else delete ch.rxGroups;
        break;
      }
      case 'banks': { // 4.72
        if (!ch) return null;
        const b = banksNorm(val, this.def.chanBanks);
        if (b == null) return this.def.banksZones ? 'Zone non valide: scrivi i numeri delle zone separati da una virgola (es. 1,3)' : 'Banchi non validi: scrivi i numeri dei banchi separati da una virgola (es. 1,3)';
        if (b) ch.banks = b; else delete ch.banks;
        break;
      }
      default: return null;
    }
    if (JSON.stringify(ch) === JSON.stringify(old)) return null;
    this.snapshot();
    if (old && ch && this.chk.has(old)) this.chk.add(ch);
    this.chans[i] = ch;
    this.dirty = true;
    App.onDirty();
    this.render();
    App.saveSession();
    return null;
  }

  onKey(e) {
    const k = e.key, ctrl = e.ctrlKey || e.metaKey;
    if (!this.loaded) return false;
    if (k === 'Delete') { this.deleteSel(e.shiftKey); return true; }
    if (k === 'Insert') { this.insertRow(); return true; }
    if (ctrl && k.toLowerCase() === 'c') { this.copy(); return true; }
    if (ctrl && k.toLowerCase() === 'x') { this.cut(); return true; }
    if (ctrl && k.toLowerCase() === 'v') { this.paste().catch(reportError); return true; }
    if (ctrl && k.toLowerCase() === 'z' && !e.shiftKey) { this.undo(); return true; }
    if (ctrl && (k.toLowerCase() === 'y' || (k.toLowerCase() === 'z' && e.shiftKey))) { this.redo(); return true; }
    if (e.altKey && k === 'ArrowUp') { this.move(-1); return true; }
    if (e.altKey && k === 'ArrowDown') { this.move(1); return true; }
    return false;
  }

  contextMenu(e) {
    if (!this.loaded) return;
    e.preventDefault();
    $$('.ctxmenu').forEach(m => m.remove());
    const items = [
      ['Copia', () => this.copy()], ['Taglia', () => this.cut()], ['Incolla', () => this.paste()],
      ['Cancella', () => this.deleteSel(false)], ['Elimina e compatta', () => this.deleteSel(true)], ['Inserisci riga', () => this.insertRow()],
      ['Sposta su', () => this.move(-1)], ['Sposta giù', () => this.move(1)],
      ['Modifica in blocco…', () => this.bulkEdit()], ['Inoltra ad altra radio…', () => this.forward()], ['Aggiungi all\'archivio', () => this.toArchive()],
    ];
    const m = h('<div class="menu open ctxmenu" style="position:fixed"></div>');
    for (const [label, fn] of items) {
      const b = h(`<button>${esc(label)}</button>`);
      b.onclick = () => { m.remove(); Promise.resolve().then(fn).catch(reportError); };
      m.appendChild(b);
    }
    document.body.appendChild(m);
    const x = Math.min(e.clientX, innerWidth - 240), y = Math.min(e.clientY, innerHeight - m.offsetHeight - 8);
    m.style.left = x + 'px'; m.style.top = y + 'px';
    setTimeout(() => document.addEventListener('mousedown', function f(ev) { if (!m.contains(ev.target)) { m.remove(); document.removeEventListener('mousedown', f); } }), 0);
  }

  sessionData() {
    return { loaded: this.loaded, path: this.path, chans: this.chans, bands: this.bands, dirty: this.dirty, zone: this.zone, fromRadio: !!this.fromRadio, single: !!this.single, datVer: this.datVer || '', card: this.card || '' };
  }
  restore(s) {
    if (!s || !s.loaded) return;
    this.datVer = s.datVer || '';
    this.setLayout(!!s.single);
    this.chk = new WeakSet();
    this.loaded = true; this.path = s.path; this.fromRadio = !!s.fromRadio; this.chans = s.chans; this.bands = s.bands || []; this.dirty = s.dirty; this.zone = s.zone || 0;
    this.syncDivide();
    this.render();
    this.refreshZoneNames();
  }
}
