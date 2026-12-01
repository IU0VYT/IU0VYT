'use strict';
// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Scheda «Identifica» (3.8): cerca la radio collegata provando i protocolli di
// lettura di tutte le radio conosciute, la legge e mostra marca, modello, tipo,
// firmware e le altre informazioni che la radio comunica. Nessuna scrittura.

const Identify = {
  built: false,
  running: false,
  result: null,
  timer: null,

  async render(page) {
    page = page || $('#page-ident');
    if (this.built) { if (!this.running) this.loadPorts(page).catch(() => {}); return; }
    this.built = true;
    page.innerHTML = `<div class="infopage"><div class="infocard convcard">
      <div class="infohead"><div style="font-size:44px">🔎</div><div><h1>Identifica la radio</h1>
        <div class="note">Riconosce la radio collegata e ne mostra marca, modello, tipo e firmware. Usa solo comandi di lettura:
        <b>nella radio non viene scritto nulla.</b></div></div></div>
      <h3>1. Collegamento</h3>
      <div class="convrow"><label class="l">Porta</label><select data-port style="min-width:330px"></select>
        <button class="btn" data-refresh title="Cerca di nuovo le porte (dopo aver collegato il cavo)">🔄 Aggiorna</button></div>
      <div class="note" data-portnote></div>
      <div class="convrow"><label class="l">Cerca tra</label>
        <select data-brand><option value="">tutte le marche</option>${catalogBrands().filter(b => App.catalog.some(c => c.brand === b && (c.drivers || []).length)).map(b => `<option>${esc(b)}</option>`).join('')}</select>
        <select data-family><option value="">radio analogiche e DMR</option><option value="analog">solo radio analogiche</option><option value="dmr">solo radio DMR</option></select>
        <span class="note">meno radio = ricerca più veloce</span></div>
      <h3>Identificazione automatica</h3>
      <div class="convrow"><button class="btn primary" data-auto>🔄 Abilita identificazione automatica</button>
        <span class="note" data-autost></span></div>
      <ul class="note idlist">
        <li>Collega il cavo: la radio viene riconosciuta da sola, anche se la accendi dopo, e si apre la sua scheda con i canali letti.</li>
        <li>Più cavi: ogni radio viene cercata sul suo cavo, tutte insieme.</li>
        <li>Le radio già identificate in passato vengono riconosciute più velocemente: il programma ricorda su quale cavo le ha trovate e comincia da quelle.</li>
        <li>Mentre legge una radio che ha risposto compare in basso «Identificazione Radio In Corso», con il modello e l'avanzamento della lettura.</li>
        <li>Una radio spenta non si può identificare: se il programma avvisa che un dispositivo risponde ma non si lascia leggere, accendila.</li>
        <li>Per un'altra radio sullo stesso cavo premi <b>«🔎 Identifica Radio»</b> in alto a destra.</li>
        <li>La scelta resta memorizzata.</li>
      </ul>
      <h3>2. Ricerca</h3>
      <div class="convrow"><button class="btn primary" data-go>🔎 Identifica la radio</button><button class="btn" data-stop style="display:none">Interrompi</button></div>
      <div data-run style="display:none">
        <div style="font-weight:600;margin:6px 0" data-phase></div>
        <div class="pbar"><div data-bar></div></div>
        <div class="note" data-msg style="margin-top:6px"></div>
      </div>
      <div data-res></div>
      <p class="note" style="margin-top:14px"><b>Radio non trovata?</b> Accendila con il volume a metà, inserisci lo spinotto fino in fondo e
      controlla la porta. UV-17, UV-13Pro e GM-15 Pro vanno accese <b>dopo</b> aver collegato il cavo. Radio DMR con cavo USB diretto
      (RD-5R, DM-1801, DM-1701): porta «USB».</p>
      <div class="convrow"><button class="btn" data-diag title="Salva in un file di testo i tempi e i primi byte scambiati con la radio nelle ultime ricerche: serve a chi sviluppa il programma per capire un'identificazione lenta o sbagliata. Non contiene i canali della radio né dati personali.">🩺 Salva la diagnosi dell'identificazione</button>
        <span class="note">se l'identificazione è lenta o sbaglia: ripeti la prova, poi salva la diagnosi e inviala all'autore</span></div>
      <div class="convrow"><button class="btn" data-forget title="Il programma prova per prime le radio che ha già riconosciuto su questo cavo. Se usi lo stesso cavo con radio diverse e una viene riconosciuta a fatica, falle dimenticare: la ricerca riparte nell'ordine solito.">Dimentica le radio già riconosciute</button>
        <span class="note">se usi lo stesso cavo con radio diverse e una viene riconosciuta a fatica</span></div>
    </div></div>`;
    $('[data-refresh]', page).onclick = () => this.loadPorts(page).catch(reportError);
    $('[data-go]', page).onclick = () => this.start(page).catch(reportError);
    $('[data-stop]', page).onclick = () => api('cable/cancel', {}, { quiet: true }).catch(reportError);
    $('[data-auto]', page).onclick = () => AutoIdent.toggle().catch(reportError);
    $('[data-diag]', page).onclick = () => this.saveDiag().catch(reportError);
    $('[data-forget]', page).onclick = () => api('identify/forget', {}).then(r => toast(r.forgotten ? 'Fatto: alla prossima ricerca le radio si provano nell’ordine solito.' : 'Non c’era nessuna radio ricordata.')).catch(reportError);
    AutoIdent.paint();
    await this.loadPorts(page);
  },

  async loadPorts(page) {
    const r = await api('cable/ports', {}, { quiet: true });
    const sel = $('[data-port]', page);
    const cur = sel.value || (r.settings || {}).genPort || '';
    sel.innerHTML = r.ports.map(p => `<option value="${esc(p.name)}">${esc(portLabel(p))}</option>`).join('') +
      '<option value="USB">USB — radio DMR collegate direttamente (RD-5R, DM-1801, DM-1701)</option>';
    if ([...sel.options].some(o => o.value === cur)) sel.value = cur;
    $('[data-portnote]', page).textContent = r.ports.length ? `Le letture vengono salvate anche in: ${r.backupDir}`
      : 'Nessuna porta seriale trovata: collega il cavo e verifica che il driver (es. CH340 o Prolific) sia installato, poi premi Aggiorna.';
  },

  // 4.36: diagnosi dell'identificazione (tempi e primi byte delle ultime ricerche)
  async saveDiag() {
    const r = await api('identify/diag', {}, { quiet: true });
    toast(`Diagnosi salvata in ${r.path}`);
  },

  async start(page) {
    if (this.running) return;
    const port = $('[data-port]', page).value;
    if (!port) { toast('Scegli la porta del cavo di programmazione.', true); return; }
    this.running = true;
    this.result = null;
    $('[data-res]', page).innerHTML = '';
    $('[data-run]', page).style.display = '';
    $('[data-bar]', page).classList.remove('err');
    $('[data-bar]', page).style.width = '0%';
    $('[data-go]', page).disabled = true;
    $('[data-stop]', page).style.display = '';
    try {
      // 4.49: schede aperte con dei dati: se la radio è una di quelle non si rilegge
      await api('identify/start', { port, brand: $('[data-brand]', page).value, family: $('[data-family]', page).value, open: AutoIdent.openKinds() }, { quiet: true });
    } catch (e) {
      this.finish(page);
      throw e;
    }
    this.poll(page);
  },

  finish(page) {
    this.running = false;
    clearTimeout(this.timer);
    $('[data-go]', page).disabled = false;
    $('[data-stop]', page).style.display = 'none';
  },

  async poll(page) {
    let st;
    try { st = await api('cable/status', {}, { quiet: true }); } catch (e) { this.timer = setTimeout(() => this.poll(page), 500); return; }
    if (st.op !== 'identify' || st.auto) { this.finish(page); return; }
    $('[data-phase]', page).textContent = st.phase || '';
    const pct = st.total ? Math.round(st.done * 100 / st.total) : 0;
    $('[data-bar]', page).style.width = pct + '%';
    $('[data-msg]', page).textContent = st.msg || '';
    if (st.state === 'running') { this.timer = setTimeout(() => this.poll(page), 250); return; }
    this.finish(page);
    $('[data-run]', page).style.display = 'none';
    if (st.state !== 'done') {
      $('[data-res]', page).innerHTML = `<div class="infores bad">${st.state === 'cancelled' ? '⏹ ' : '❌ '}${esc(st.error || 'Ricerca non riuscita')}</div>`;
      return;
    }
    this.result = st.result;
    this.show(page, st.result);
  },

  show(page, r) {
    const box = $('[data-res]', page);
    const answers = (r.answers || []).length ? `<details style="margin-top:8px"><summary>La radio ha risposto a ${r.answers.length} ${r.answers.length === 1 ? 'protocollo' : 'protocolli'} senza completare la lettura</summary>
      <ul class="warnlist">${r.answers.map(a => '<li>' + esc(a) + '</li>').join('')}</ul></details>` : '';
    if (!r.found) {
      box.innerHTML = `<div class="infores bad">Nessuna radio riconosciuta dopo ${r.tried} tentativi (${r.seconds} s).
        ${(r.answers || []).length ? 'La radio ha risposto, ma con nessuno dei protocolli la lettura è andata a buon fine: vedi i dettagli. Se è spenta, accendila e ripeti la ricerca; se è accesa, spegnila e riaccendila.' : 'La radio non ha risposto a nessun protocollo.'}
        ${r.spont ? '<br><b>La radio trasmette dati da sola, senza che il programma le chieda nulla:</b> di solito vuol dire che è in modalità aggiornamento firmware (accesa tenendo premuti dei tasti). Spegnila e riaccendila normalmente per leggere i canali, oppure usa la scheda «Firmware» se vuoi aggiornarla.' : ''}</div>${answers}`;
      return;
    }
    // 4.49: la radio è quella di una scheda già aperta (controllo breve: la
    // memoria non è stata riletta, quindi non c'è niente da aprire)
    if (r.already) {
      box.innerHTML = `<div class="infores ok"><span style="font-size:18px">✔ <b>${esc(r.name)}</b></span><br>Radio già identificata: la sua scheda è già aperta. La memoria non è stata riletta (${r.seconds} s).</div>
        <div class="convrow" style="margin-top:10px"><button class="btn primary" data-goto>Vai alla scheda della radio</button>
          <span class="note">per rileggere i canali usa «Leggi dalla radio» nella scheda</span></div>`;
      $('[data-goto]', box).onclick = () => App.showTab(r.kind);
      return;
    }
    const others = r.others || [];
    const choose = others.length ? `<div class="convbase"><p>${r.ambiguous
      ? '<b>Scegli la tua radio:</b> queste radio hanno lo stesso collegamento e la stessa memoria e via cavo non si distinguono. Il programma ricorderà la scelta per le prossime volte:'
      : 'Altri modelli compatibili con la memoria letta (stesso collegamento):'}</p>
      ${candidatesHtml(r)}
      <select data-kind><option value="${esc(r.kind + (r.card ? '#' + r.card : ''))}">${esc(r.name)}</option>${others.map(o => `<option value="${esc(o.kind)}">${esc(o.name)}</option>`).join('')}</select>
      ${r.fwHint ? `<p class="note" style="margin-top:6px">ℹ ${esc(r.fwHint)}</p>` : ''}</div>` : '';
    box.innerHTML = `<div class="infores ok"><span style="font-size:18px">✔ <b>${esc(r.name)}</b></span><br>${esc(r.type)} — trovata in ${r.seconds} s dopo ${r.tried} ${r.tried === 1 ? 'tentativo' : 'tentativi'}.</div>
      <table class="infotab" style="margin-top:10px">${(r.fields || []).map(f => `<tr><th>${esc(f.l)}</th><td>${esc(f.v)}</td></tr>`).join('')}
        <tr><th>Canali presenti</th><td>${r.count}</td></tr>
        ${r.backup ? `<tr><th>Copia della lettura</th><td>${esc(r.backup)}</td></tr>` : ''}</table>
      ${choose}
      <div class="convrow" style="margin-top:10px"><button class="btn primary" data-open>Apri i canali nella scheda della radio</button>
        <span class="note">come «Leggi dalla radio»: poi puoi modificarli e salvarli</span></div>${answers}`;
    $('[data-open]', box).onclick = () => this.open(page).catch(reportError);
  },

  async open(page) {
    const r = this.result;
    if (!r || !r.found) return;
    const ks = $('[data-kind]', page);
    // 4.6: «gestione#radio» (radio con la stessa gestione e un altro nome)
    const choice = ks ? ks.value : (r.kind + (r.card ? '#' + r.card : ''));
    const kind = choice.split('#')[0];
    const old = Views[kind];
    if (old && old.loaded && !(await old.confirmDiscard())) return;
    const res = await api('identify/open', { kind: choice }, { busyText: 'Apertura…' });
    const v = App.openRadio(kind, false, res.card || choice.split('#')[1] || '');
    v.load(res.radio);
    v.path = '';
    v.fromRadio = true;
    v.dirty = false; // 4.6: i canali sono nella radio
    App.onDirty();
    App.showTab(kind);
    App.saveSession();
    toast('Canali letti dalla radio: se vuoi conservarne una copia salvali in un file.');
  },
};

// ------------------------------------------------------------ identificazione automatica (4.0-4.2)
// Controllo in sottofondo (ogni secondo e mezzo), in qualsiasi scheda: stato nella
// scheda «Identifica»; il riquadro «Identificazione Radio In Corso» compare solo
// mentre una radio che ha risposto si fa leggere (4.36: con il modello e
// l'avanzamento) e sparisce quando è riconosciuta o la lettura cade. Se un
// dispositivo risponde ma non si lascia leggere (radio spenta) compare una
// volta un avviso in alto. Quando il programma riconosce una radio ne mostra i dati e apre
// la sua scheda, poi la ricerca su quel cavo si ferma: il pulsante «Identifica
// Radio» della barra in alto (attivo solo con l'opzione attiva) la fa ripartire.
const AutoIdent = {
  st: null,
  seq: null, // ultimo esito già mostrato
  noticeSeq: null, // ultimo avviso «risponde ma non si lascia leggere» già mostrato
  busy: false,

  start() {
    const stop = $('#autobanner-stop');
    if (stop) stop.onclick = () => this.tick({ stop: true }).then(() => toast('Ricerca interrotta. Per riprenderla premi «Identifica Radio».')).catch(reportError);
    const nb = $('#btn-autonew');
    if (nb) nb.onclick = () => this.rescan().catch(reportError);
    const tick = () => this.tick().catch(() => {}).finally(() => setTimeout(tick, 1500));
    tick();
  },

  // schede delle radio aperte con dei dati (4.36): se la radio collegata è una di
  // queste il programma non ne rilegge la memoria (vedi found, «già aperta»)
  openKinds() {
    return [...document.querySelectorAll('.tab[data-tab]')].map(t => t.dataset.tab).filter(k => Views[k] && Views[k].loaded);
  },

  async tick(body) {
    const r = await api('identify/auto', Object.assign({ open: this.openKinds() }, body || {}), { quiet: true });
    this.st = r;
    if (this.seq === null) this.seq = r.seq; // esiti precedenti all'apertura della pagina: non si ripetono
    if (this.noticeSeq === null) this.noticeSeq = r.noticeSeq || 0;
    this.paint();
    // 4.36: un dispositivo risponde ma non si lascia leggere (di solito la radio è spenta)
    if (r.notice && r.notice.seq > this.noticeSeq) {
      this.noticeSeq = r.notice.seq;
      idBanner(`Su ${r.notice.port} un dispositivo risponde ma non si lascia leggere`,
        'Se la radio è spenta, accendila: viene riconosciuta da sola. Se è accesa, spegnila e riaccendila.', 15000);
    }
    // 4.3: più radio (una per cavo) possono essere riconosciute insieme
    const evs = (r.events || []).filter(e => e.seq > this.seq);
    if (evs.length && !this.busy) {
      this.seq = Math.max(...evs.map(e => e.seq));
      this.busy = true;
      // 4.7: senza attendere: mentre le finestre aspettano una risposta lo stato
      // della ricerca continua ad aggiornarsi (prima restava fermo)
      this.found(evs).catch(reportError).finally(() => { this.busy = false; });
    }
  },

  // «Identifica Radio»: nuova ricerca su tutti i cavi
  async rescan() {
    if (!(this.st && this.st.enabled)) return;
    await this.tick({ rescan: true });
    const n = this.st.rescanned || 0;
    toast(n ? 'Ricerca di una nuova radio sul cavo di programmazione: collega la radio e accendila.'
      : 'Nessun cavo di programmazione collegato: collegalo al PC e alla radio.', !n);
  },

  async toggle() {
    const on = !(this.st && this.st.enabled);
    await this.tick({ enabled: on });
    toast(on ? 'Identificazione automatica attiva: collega la radio con il cavo di programmazione.' : 'Identificazione automatica disattivata.');
  },

  paint() {
    const st = this.st;
    const nb = $('#btn-autonew');
    if (nb && st) {
      nb.disabled = !st.enabled;
      nb.title = st.enabled ? 'Cerca una nuova radio collegata al cavo di programmazione (identificazione automatica)'
        : 'Attiva prima l\'identificazione automatica nella scheda «Identifica»';
    }
    const ban = $('#autobanner');
    if (ban) {
      // 4.49: la striscia compare anche mentre il programma cerca quale modello
      // è la radio che ha risposto (barra che va e viene); poi, come prima,
      // mentre la legge (barra con la percentuale)
      const det = (st && st.enabled && st.detecting) || [];
      const reading = !!(st && st.enabled && st.searching);
      const show = reading || det.length > 0;
      ban.hidden = !show;
      // 4.36: porta, modello in lettura e avanzamento (i nomi delle radio non si traducono)
      if (show) {
        const rd = (st.reading || []).map(x => x.port + (x.name ? ' — ' + x.name : '') + (x.pct ? ': ' + x.pct + ' %' : ''));
        const el = $('.ab-port', ban), bar = $('.ab-bar', ban), title = $('.ab-title', ban);
        const t = reading ? 'Identificazione Radio In Corso. Attendere prego.' : 'Radio rilevata: ricerca del modello in corso. Attendere prego.';
        if (title && title.dataset.t !== t) { title.dataset.t = t; title.textContent = t; }
        if (reading) el.textContent = rd.length ? `(${rd.join(' · ')})` : ((st.answering || []).length ? `(${st.answering.join(', ')})` : '');
        else el.textContent = det[0].of ? `(${det[0].port}: tentativo ${det[0].at} di ${det[0].of})` : `(${det[0].port})`;
        if (bar) {
          bar.classList.toggle('search', !reading);
          const pct = reading ? Math.max(0, ...(st.reading || []).map(x => x.pct || 0)) : 0;
          $('i', bar).style.width = reading ? pct + '%' : '';
        }
      }
    }
    const page = $('#page-ident');
    const btn = page && $('[data-auto]', page);
    if (!btn || !st) return;
    const on = st.enabled;
    btn.textContent = on ? '⏹ Disattiva identificazione automatica' : '🔄 Abilita identificazione automatica';
    $('[data-autost]', page).textContent = on ? ('Attiva. ' + (st.status || 'In attesa del collegamento di una radio')) : 'Non attiva.';
  },

  // found: radio riconosciute (una o più insieme). Le schede già aperte non si
  // toccano: compare l'avviso «Radio già identificata!! Scheda Radio già aperta»
  // (al plurale con due o più radio); le altre si aprono con i canali letti.
  async found(evs) {
    const page = $('#page-ident');
    if (Identify.built && !Identify.running) {
      Identify.result = evs[evs.length - 1].result;
      Identify.show(page, Identify.result);
    }
    const already = [], opened = [], kept = [];
    let again = false;
    for (const ev of evs) {
      const r = ev.result;
      // 4.36: scheda già aperta, memoria non riletta. Se nel frattempo la
      // scheda è stata chiusa non c'è niente da aprire: si ripete la ricerca
      if (r.already) {
        if (Views[r.kind] && Views[r.kind].loaded && $(`.tab[data-tab="${r.kind}"]`)) already.push(ev); else again = true;
        continue;
      }
      // 4.6: radio che via cavo non si distinguono (stessa gestione, nomi diversi):
      // si chiede quale sia, la prima volta; poi il programma la ricorda
      let choice = r.kind + (r.card ? '#' + r.card : '');
      if (r.ambiguous && (r.others || []).length) {
        const c = await pickModelDlg(r, ev.port);
        if (!c) continue;
        choice = c;
      }
      const kind = choice.split('#')[0];
      const old = Views[kind];
      // 4.7: «già aperta» solo se la sua linguetta c'è davvero: le schede K67 Pro e
      // Bajeton 8300 chiuse restano in memoria (prima risultavano ancora aperte)
      const tabOpen = !!$(`.tab[data-tab="${kind}"]`);
      if (old && old.loaded && tabOpen) { already.push(ev); continue; }
      if (old && old.loaded && old.dirty && !(await old.confirmDiscard())) continue;
      const res = await api('identify/open', { kind: choice, seq: ev.seq }, { busyText: 'Apertura…' });
      const v = App.openRadio(kind, false, res.card || choice.split('#')[1] || '');
      r.kind = kind;
      r.name = v.def.name;
      for (const f of (r.fields || [])) if (f.l === 'Marca e modello') f.v = r.name;
      v.load(res.radio);
      v.path = '';
      v.fromRadio = true;
      v.dirty = false; // 4.6: i canali sono nella radio
      opened.push(ev);
    }
    if (opened.length) {
      App.onDirty();
      App.showTab(opened[0].result.kind);
      App.saveSession();
    } else if (already.length) {
      App.showTab(already[0].result.kind);
    }
    if (already.length) {
      idBanner(already.length > 1 ? 'Radio già identificate!! Schede radio già aperte' : 'Radio già identificata!! Scheda Radio già aperta',
        already.map(ev => ev.result.name + ' (' + ev.port + ')').join(' · '));
    }
    if (again) this.tick({ rescan: true }).catch(() => {});
    if (!opened.length) return;
    const list = [];
    for (const ev of opened) {
      const r = ev.result;
      if (opened.length > 1) list.push('— ' + r.name + ' (' + r.type + ', porta ' + ev.port + ')');
      for (const f of (r.fields || [])) list.push(f.l + ': ' + f.v);
      list.push('Canali presenti: ' + r.count);
      if (r.backup) list.push('Copia della lettura: ' + r.backup);
      if ((r.others || []).length) {
        const ns = r.others.map(o => o.name).filter(n => n !== r.name);
        if (ns.length) list.push('Altre radio con la stessa gestione: ' + (ns.length > 10 ? ns.slice(0, 10).join(', ') + ` e altre ${ns.length - 10}` : ns.join(', ')) +
          ' — puoi sceglierle nella scheda «Identifica» o dalla galleria.');
        if (r.fwHint) list.push(r.fwHint);
      }
    }
    list.push('La ricerca automatica su questi cavi ora è ferma: per un\'altra radio premi «Identifica Radio» in alto a destra.');
    if (opened.length === 1) {
      const ev = opened[0];
      await alertDlg('Radio collegata riconosciuta: ' + ev.result.name,
        `${ev.result.type} — porta ${ev.port}. Ho aperto la sua scheda con i canali letti dalla radio: se vuoi conservarne una copia salvali in un file.`, list);
    } else {
      await alertDlg(opened.length + ' radio collegate riconosciute: ' + opened.map(ev => ev.result.name).join(', '),
        'Ho aperto le loro schede con i canali letti dalle radio: se vuoi conservarne una copia salvali in un file.', list);
    }
  },
};

// candidatesHtml (4.7): elenco di tutte le radio che possono essere quella collegata
function candidatesHtml(r) {
  const names = [r.name].concat((r.others || []).map(o => o.name)).filter((n, i, a) => n && a.indexOf(n) === i);
  if (names.length < 2) return '';
  return `<p style="margin:4px 0"><b>Radio possibili (${names.length}):</b> ${names.map(esc).join(' · ')}</p>`;
}

// pickModelDlg (4.6): scelta della radio collegata tra quelle che via cavo non si
// distinguono; restituisce «gestione#radio» (o null se si annulla)
function pickModelDlg(r, port) {
  return new Promise(resolve => {
    const first = r.kind + (r.card ? '#' + r.card : '');
    const opts = [{ kind: first, name: r.name }].concat(r.others || []);
    const m = openModal(`<div class="dialog mid"><header>📻 Quale radio hai collegato${port ? ' alla porta ' + esc(port) : ''}?</header><div class="body">
      <p>La radio collegata ha risposto come <b>${esc(r.name)}</b>, ma queste radio hanno lo stesso collegamento e la stessa memoria e via cavo
      non si distinguono. Scegli la tua: il programma la ricorderà per le prossime volte (puoi cambiarla dalla scheda «Identifica» o dalla galleria).</p>
      ${candidatesHtml(r)}
      <div class="row"><label class="l">Radio</label><select data-pick style="min-width:320px">${opts.map(o => `<option value="${esc(o.kind)}">${esc(o.name)}</option>`).join('')}</select></div>
      ${r.fwHint ? `<p class="note">ℹ ${esc(r.fwHint)}</p>` : ''}
      </div><footer><button class="btn" data-no>Annulla</button><button class="btn primary" data-ok>Apri i canali</button></footer></div>`);
    $('[data-no]', m.el).onclick = () => { m.close(); resolve(null); };
    $('[data-ok]', m.el).onclick = () => { const v = $('[data-pick]', m.el).value; m.close(); resolve(v); };
  });
}

// idBanner (4.3): avviso ben visibile in alto, si chiude da solo dopo alcuni secondi
function idBanner(title, detail, ms) {
  let b = $('#idbanner');
  if (!b) {
    b = document.createElement('div');
    b.id = 'idbanner';
    b.setAttribute('role', 'alert');
    document.body.appendChild(b);
  }
  b.innerHTML = `<b>${esc(title)}</b>${detail ? `<span>${esc(detail)}</span>` : ''}`;
  b.hidden = false;
  clearTimeout(idBanner.t);
  idBanner.t = setTimeout(() => { b.hidden = true; }, ms || 7000);
  b.onclick = () => { b.hidden = true; };
}
