'use strict';
// IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
// Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
// SPDX-License-Identifier: GPL-3.0-or-later
// Software libero: GNU General Public License versione 3 o successiva, SENZA
// ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
// in AUTORI_E_LICENZE.txt.
// Utilità comuni: chiamate al programma, formati, finestre di dialogo.

const TOKEN = new URLSearchParams(location.search).get('t') || '';
const App = { init: null, nativeDlg: false };

function esc(s) {
  return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}
function $(sel, root) { return (root || document).querySelector(sel); }
function $$(sel, root) { return Array.from((root || document).querySelectorAll(sel)); }
function h(html) { const t = document.createElement('template'); t.innerHTML = html.trim(); return t.content.firstElementChild; }
function clone(o) { return o == null ? o : JSON.parse(JSON.stringify(o)); }

// ------------------------------------------------------------ messaggi
let toastTimer = null;
function toast(msg, isErr) {
  const t = $('#toast');
  t.textContent = msg;
  t.className = 'show' + (isErr ? ' err' : '');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.className = ''; }, isErr ? 6000 : 3200);
}
let busyCount = 0, busyTimer = null;
function busy(on, text) {
  busyCount += on ? 1 : -1;
  if (busyCount < 0) busyCount = 0;
  $('#busy-text').textContent = text || 'Attendere…';
  clearTimeout(busyTimer);
  if (busyCount > 0) busyTimer = setTimeout(() => $('#busy').classList.add('show'), 250);
  else $('#busy').classList.remove('show');
}

// ------------------------------------------------------------ chiamate al programma
class Cancelled extends Error { constructor() { super('annullato'); this.cancel = true; } }

async function api(name, body, opts) {
  opts = opts || {};
  if (!opts.quiet) busy(true, opts.busyText);
  try {
    for (let attempt = 0; attempt < 2; attempt++) {
      const r = await fetch('/api/' + name, {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Token': TOKEN },
        body: JSON.stringify(body || {})
      });
      let data = null;
      try { data = await r.json(); } catch (e) { data = null; }
      if (r.ok) return data;
      if (data && data.cancel) throw new Cancelled();
      if (data && data.needPath && attempt === 0) {
        // senza finestre native (solo in prova su Linux): percorso digitato a mano
        const save = !!opts.save;
        if (!opts.quiet) busy(false);
        const p = await promptDlg(save ? 'Salva come (percorso completo)' : 'Apri file (percorso completo)', 'Percorso del file:', opts.suggest || '');
        if (!opts.quiet) busy(true, opts.busyText);
        if (!p) throw new Cancelled();
        body = Object.assign({}, body, { path: p });
        continue;
      }
      if (r.status === 403) throw new Error('Sessione non valida: riavvia il programma.');
      throw new Error((data && data.error) || ('Errore ' + r.status));
    }
    throw new Cancelled();
  } finally {
    if (!opts.quiet) busy(false);
  }
}

function reportError(e) {
  if (e && e.cancel) return;
  console.error(e);
  toast(e && e.message ? e.message : String(e), true);
}

// ------------------------------------------------------------ frequenze e toni
function fmtMHz(hz) {
  if (hz == null || hz === 0) return '';
  const neg = hz < 0; hz = Math.abs(hz);
  let s = Math.floor(hz / 1e6) + '.' + String(hz % 1e6).padStart(6, '0');
  while (s.endsWith('0') && s.length - s.indexOf('.') > 4) s = s.slice(0, -1);
  return (neg ? '-' : '') + s;
}
function fmtShift(rx, tx) {
  if (!rx) return '';
  const d = tx - rx;
  if (d === 0) return '';
  if (Math.abs(d) > 50e6) return 'split';
  return (d > 0 ? '+' : '-') + fmtMHz(Math.abs(d));
}
function parseNum(s) {
  s = String(s).trim().replace(/\s+/g, '').replace('−', '-');
  if (s === '') return NaN;
  const hasDot = s.includes('.'), hasComma = s.includes(',');
  if (hasDot && hasComma) {
    if (s.lastIndexOf(',') > s.lastIndexOf('.')) s = s.replace(/\./g, '').replace(',', '.');
    else s = s.replace(/,/g, '');
  } else if (hasComma) s = s.replace(',', '.');
  if (!/^[+-]?\d*\.?\d+$|^[+-]?\d+\.$/.test(s)) return NaN;
  return parseFloat(s);
}
// "145.6", "145,6", "145600" (kHz), "MHz" facoltativo -> Hz
function parseFreq(s) {
  s = String(s).toLowerCase().replace('mhz', '').trim();
  let v = parseNum(s);
  if (!isFinite(v) || v <= 0) return null;
  if (v < 3000) v *= 1e6; else if (v < 1e7) v *= 1e3;
  const hz = Math.round(v / 10) * 10;
  if (hz < 1e6 || hz > 3e9) return null;
  return hz;
}
// shift in MHz: "+0.6", "-1.6", "0" -> Hz con segno
function parseShift(s) {
  s = String(s).toLowerCase().replace('mhz', '').trim();
  if (s === '' || s === '0' || s === 'simplex' || s === 'iso') return 0;
  let v = parseNum(s);
  if (!isFinite(v)) return null;
  if (Math.abs(v) >= 100) v = v / 1000; // scritto in kHz
  return Math.round(v * 1e5) * 10;
}
let CTCSS = [];
function normTone(s) {
  s = String(s == null ? '' : s).trim().toUpperCase();
  if (s === '' || s === 'OFF' || s === '-' || s === 'NO') return '';
  // DCS: D023N (normale) o D023I (invertito); «D023» = normale
  const m = /^D([0-7]{3})([NI])?$/.exec(s.replace(/\s+/g, ''));
  if (m) return 'D' + m[1] + (m[2] || 'N');
  if (/^D/.test(s)) return null;
  const v = parseNum(s);
  if (!isFinite(v)) return null;
  const t = (Math.round(v * 10) / 10).toFixed(1);
  return CTCSS.includes(t) ? t : null;
}
// solo CTCSS (archivio ponti)
function normCTCSS(s) { const t = normTone(s); return t && t.startsWith('D') ? null : t; }
function fmtTone(t) {
  if (!t) return '';
  if (t.startsWith('K67:')) return 'DCS? (' + t.slice(4) + ')';
  return t;
}
const POWERS = ['Alta', 'Media', 'Bassa'];
const ACC = { 'à': 'a', 'è': 'e', 'é': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u', 'À': 'A', 'È': 'E', 'É': 'E', 'Ì': 'I', 'Ò': 'O', 'Ù': 'U', '’': "'", '‘': "'" };
function asciiName(s) {
  return String(s || '').replace(/[àèéìòùÀÈÉÌÒÙ’‘]/g, c => ACC[c]).replace(/[^\x20-\x7e]/g, '?').replace(/\s+$/, '');
}
function bandOf(hz) {
  if (hz >= 136e6 && hz <= 174e6) return 'VHF';
  if (hz >= 400e6 && hz <= 480e6) return 'UHF';
  return 'Altre';
}

// ------------------------------------------------------------ finestre di dialogo
function openModal(html, opts) {
  opts = opts || {};
  const ov = h('<div class="overlay"></div>');
  const dlg = h(html);
  ov.appendChild(dlg);
  $('#modal-root').appendChild(ov);
  const close = () => { ov.remove(); document.removeEventListener('keydown', onKey, true); };
  const onKey = (e) => {
    if ($('#modal-root').lastElementChild !== ov) return;
    if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); if (opts.onEsc) opts.onEsc(); else close(); }
    e.stopPropagation();
  };
  document.addEventListener('keydown', onKey, true);
  setTimeout(() => { const f = dlg.querySelector('[autofocus]') || dlg.querySelector('input,select,button.primary'); if (f) f.focus(); }, 30);
  return { el: dlg, close };
}
function modalOpen() { return $('#modal-root').children.length > 0; }

function alertDlg(title, text, list) {
  return new Promise(res => {
    const m = openModal(`<div class="dialog mid"><header>${esc(title)}</header><div class="body"><p>${esc(text).replace(/\n/g, '<br>')}</p>
      ${list && list.length ? '<ul class="warnlist">' + list.map(x => '<li>' + esc(x) + '</li>').join('') + '</ul>' : ''}</div>
      <footer><button class="btn primary" data-ok>OK</button></footer></div>`, { onEsc: () => { m.close(); res(); } });
    m.el.querySelector('[data-ok]').onclick = () => { m.close(); res(); };
  });
}
// choices: [{id, label, primary}]
function chooseDlg(title, text, choices, list) {
  return new Promise(res => {
    const m = openModal(`<div class="dialog mid"><header>${esc(title)}</header><div class="body"><p>${esc(text).replace(/\n/g, '<br>')}</p>
      ${list && list.length ? '<ul class="warnlist">' + list.map(x => '<li>' + esc(x) + '</li>').join('') + '</ul>' : ''}</div>
      <footer>${choices.map(c => `<button class="btn ${c.primary ? 'primary' : ''}" data-id="${esc(c.id)}">${esc(c.label)}</button>`).join('')}</footer></div>`,
      { onEsc: () => { m.close(); res(null); } });
    $$('footer button', m.el).forEach(b => b.onclick = () => { m.close(); res(b.dataset.id); });
  });
}
async function confirmDlg(title, text, okLabel) {
  return (await chooseDlg(title, text, [{ id: 'no', label: 'Annulla' }, { id: 'ok', label: okLabel || 'OK', primary: true }])) === 'ok';
}
function promptDlg(title, label, value) {
  return new Promise(res => {
    const m = openModal(`<div class="dialog mid"><header>${esc(title)}</header><div class="body">
      <div class="row"><label class="l">${esc(label)}</label><input type="text" style="flex:1" autofocus value="${esc(value || '')}"></div></div>
      <footer><button class="btn" data-no>Annulla</button><button class="btn primary" data-ok>OK</button></footer></div>`,
      { onEsc: () => { m.close(); res(null); } });
    const inp = m.el.querySelector('input');
    const ok = () => { m.close(); res(inp.value); };
    m.el.querySelector('[data-ok]').onclick = ok;
    m.el.querySelector('[data-no]').onclick = () => { m.close(); res(null); };
    inp.addEventListener('keydown', e => { if (e.key === 'Enter') ok(); });
  });
}

// ------------------------------------------------------------ menu a tendina
function attachMenu(btn, items) {
  const wrap = h('<span class="menu-wrap"></span>');
  btn.replaceWith(wrap);
  wrap.appendChild(btn);
  const menu = h('<div class="menu"></div>');
  for (const it of items) {
    const b = h(`<button>${esc(it.label)}</button>`);
    b.onclick = (e) => { e.stopPropagation(); menu.classList.remove('open'); it.run(); };
    menu.appendChild(b);
  }
  wrap.appendChild(menu);
  btn.addEventListener('click', (e) => {
    e.stopPropagation();
    const was = menu.classList.contains('open');
    $$('.menu.open').forEach(m => m.classList.remove('open'));
    if (!was) menu.classList.add('open');
  });
  return wrap;
}
document.addEventListener('click', () => $$('.menu.open').forEach(m => m.classList.remove('open')));

// menu a comparsa sotto un elemento (voci create al momento)
function showMenuAt(anchor, items) {
  $$('.ctxmenu').forEach(m => m.remove());
  const m = h('<div class="menu open ctxmenu" style="position:fixed"></div>');
  for (const it of items) {
    const b = h(`<button>${esc(it.label)}</button>`);
    b.onclick = (e) => { e.stopPropagation(); m.remove(); Promise.resolve().then(it.run).catch(reportError); };
    m.appendChild(b);
  }
  document.body.appendChild(m);
  const r = anchor.getBoundingClientRect();
  m.style.left = Math.min(r.left, innerWidth - m.offsetWidth - 8) + 'px';
  m.style.top = Math.min(r.bottom + 2, innerHeight - m.offsetHeight - 8) + 'px';
  setTimeout(() => document.addEventListener('mousedown', function f(ev) { if (!m.contains(ev.target)) { m.remove(); document.removeEventListener('mousedown', f); } }), 0);
}

function debounce(fn, ms) {
  let t = null;
  return function () { const a = arguments; clearTimeout(t); t = setTimeout(() => fn.apply(this, a), ms); };
}

function plural(n, one, many) { return n + ' ' + (n === 1 ? one : many); }

// portLabel (4.3): «COM6 — USB-SERIAL CH340» (numero della porta in evidenza,
// senza ripeterlo nella descrizione di Windows)
function portLabel(p) {
  const d = String(p.desc || '').replace(new RegExp('\\s*\\(' + String(p.name).replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\)\\s*$', 'i'), '').trim();
  return d && d.toUpperCase() !== String(p.name).toUpperCase() ? `${p.name} — ${d}` : p.name;
}

// 4.71: posizione del ponte di un canale (colonna «Locatore»).
// isLocator: il testo è un locatore di 4, 6 o 8 caratteri (es. JN61, JN61FV, JN61FV37)
function isLocator(s) {
  return typeof s === 'string' && /^[A-R]{2}[0-9]{2}([A-X]{2}([0-9]{2})?)?$/i.test(s.trim());
}
// banksNorm (4.72): elenco dei banchi in ordine («3, 1» → «1,3»), '' se vuoto, null se non valido (numeri da 1 a max)
function banksNorm(s, max) {
  const f = String(s == null ? '' : s).split(/[,;\s]+/).filter(Boolean);
  if (!f.every(x => /^\d{1,3}$/.test(x) && +x >= 1 && +x <= max)) return null;
  return [...new Set(f.map(Number))].sort((a, b) => a - b).join(',');
}
// rxGroupsNorm (4.104): gruppi di ricezione di un canale DMR in ordine e senza doppioni («2221, 222» → «222,2221»),
// '' se vuoto, null se non valido (numeri da 1 a 16777215, al massimo max)
function rxGroupsNorm(s, max) {
  const f = String(s == null ? '' : s).split(/[,;\s]+/).filter(Boolean);
  if (!f.every(x => /^\d{1,8}$/.test(x) && +x >= 1 && +x <= 16777215)) return null;
  const u = [...new Set(f.map(Number))].sort((a, b) => a - b);
  return u.length > max ? null : u.join(',');
}
// locNorm: '' se vuoto, il locatore in maiuscolo, le coordinate «lat, lon» ripulite, null se il testo non è una posizione
function locNorm(s) {
  const t = String(s == null ? '' : s).trim();
  if (!t) return '';
  if (isLocator(t)) return t.toUpperCase();
  const f = t.split(/[,;\s]+/).filter(Boolean);
  if (f.length !== 2 || !f.every(x => /^[+-]?(\d+\.?\d*|\.\d+)$/.test(x))) return null;
  const la = +f[0], lo = +f[1];
  if (!(la >= -90 && la <= 90 && lo >= -180 && lo <= 180)) return null;
  return f[0] + ', ' + f[1];
}

// ------------------------------------------------------------ ordinamento dei canali
// chanSortKinds (4.84): le voci del menu «Ordina» di una scheda. Ogni radio ha solo
// quelle dei dati che tiene davvero per canale (zona, locatore, banchi, modo…)
function chanSortKinds(d) {
  const k = [
    { key: 'rx', label: 'Per frequenza' },
    { key: 'tx', label: 'Per frequenza di trasmissione' },
    { key: 'name', label: 'Per nome' },
    { key: 'tone', label: 'Per tono' },
    { key: 'rxTone', label: 'Per tono in ricezione' },
  ];
  if (d.powers && d.powers.length > 1) k.push({ key: 'power', label: 'Per potenza' });
  if (d.digital) k.push({ key: 'mode', label: 'Per modo' });
  if (d.narrow !== false) k.push({ key: 'narrow', label: 'Per larghezza di banda' });
  if (d.hasScan) k.push({ key: 'scan', label: 'Per scansione' });
  if (d.chanZones) k.push({ key: 'czone', label: 'Per zona' });
  if (d.chanLoc) k.push({ key: 'loc', label: 'Per locatore' });
  if (d.chanBanks) k.push({ key: 'banks', label: d.banksZones ? 'Per zona' : 'Per banco' });
  // 4.103: dati dei canali DMR
  if (d.dmrCols) {
    k.push({ key: 'cc', label: 'Per codice colore' }, { key: 'slot', label: 'Per slot' });
    if (d.dmrCont !== 'none') k.push({ key: 'contact', label: 'Per contatto' }); // 4.104
    if (d.dmrRx) k.push({ key: 'rxGroups', label: 'Per gruppi RX' }); // 4.104
  }
  return k;
}
// valore di un subtono per l'ordinamento: prima i CTCSS per frequenza, poi i DCS
// per codice (normale prima di invertito), in fondo i canali senza subtono
function toneRank(t, dig) {
  t = dig ? '' : String(t || '');
  let m = /^(\d+(\.\d+)?)$/.exec(t);
  if (m) return [0, +m[1], ''];
  m = /^D(\d+)([NI]?)$/i.exec(t);
  if (m) return [1, +m[1], m[2].toUpperCase() === 'I' ? 'b' : 'a'];
  return t ? [2, 0, t] : [3, 0, ''];
}
function cmpRank(a, b) {
  for (let i = 0; i < a.length; i++) {
    if (a[i] === b[i]) continue;
    return typeof a[i] === 'number' ? a[i] - b[i] : (a[i] < b[i] ? -1 : 1);
  }
  return 0;
}
// chanSortFn (4.84): confronto fra due canali per la chiave scelta. I canali senza
// il dato (senza zona, senza locatore, senza subtono, sola ricezione…) vanno in
// fondo; a parità di valore i canali restano nell'ordine in cui erano (frequenza e
// nome, come prima, hanno il secondo criterio fisso)
function chanSortFn(key) {
  const str = (x, y) => String(x || '').localeCompare(String(y || ''), 'it');
  const last = (x, y) => (x ? 0 : 1) - (y ? 0 : 1); // chi non ha il dato va in fondo
  switch (key) {
    case 'name': return (x, y) => str(x.name, y.name) || x.rx - y.rx;
    case 'tone': return (x, y) => cmpRank(toneRank(x.txTone, x.dig), toneRank(y.txTone, y.dig)) || x.rx - y.rx;
    case 'rxTone': return (x, y) => cmpRank(toneRank(x.rxTone, x.dig), toneRank(y.rxTone, y.dig)) || x.rx - y.rx;
    case 'tx': return (x, y) => last(!x.txOff, !y.txOff) || (x.txOff ? 0 : x.tx - y.tx);
    case 'power': return (x, y) => (x.power || 0) - (y.power || 0);
    case 'mode': return (x, y) => (x.dig ? 1 : 0) - (y.dig ? 1 : 0);
    case 'narrow': return (x, y) => (x.narrow ? 1 : 0) - (y.narrow ? 1 : 0);
    case 'scan': return (x, y) => (x.scan ? 0 : 1) - (y.scan ? 0 : 1);
    case 'czone': return (x, y) => last(x.zone, y.zone) || (x.zone || 0) - (y.zone || 0);
    case 'loc': return (x, y) => last(x.loc, y.loc) || str(String(x.loc || '').toUpperCase(), String(y.loc || '').toUpperCase());
    // 4.103: dati DMR; i canali analogici e quelli senza il dato vanno in fondo
    case 'cc': {
      const v = c => c.dig && c.cc !== '' && c.cc != null && !isNaN(+c.cc) ? +c.cc : null;
      return (x, y) => last(v(x) !== null, v(y) !== null) || (v(x) === null ? 0 : v(x) - v(y));
    }
    case 'slot': {
      const v = c => c.dig && c.slot ? +c.slot : 0;
      return (x, y) => last(v(x), v(y)) || v(x) - v(y);
    }
    case 'contact': {
      // prima i gruppi per numero, poi le chiamate private per numero, poi «a tutti»
      const v = c => {
        const t = c.dig ? String(c.contact || '').toUpperCase() : '';
        if (!t) return null;
        if (t === '*') return [2, 0];
        return t[0] === 'P' ? [1, +t.slice(1) || 0] : [0, +t || 0];
      };
      return (x, y) => {
        const a = v(x), b = v(y);
        if (!a || !b) return last(a, b);
        return cmpRank(a, b);
      };
    }
    case 'rxGroups': { // 4.104: per i numeri dei gruppi, uno dopo l'altro; in fondo i canali senza gruppi
      const nums = c => c.dig ? String(c.rxGroups || '').split(',').filter(Boolean).map(Number) : [];
      return (x, y) => {
        const a = nums(x), b = nums(y);
        if (!a.length || !b.length) return last(a.length, b.length);
        for (let k = 0; k < a.length && k < b.length; k++) if (a[k] !== b[k]) return a[k] - b[k];
        return a.length - b.length;
      };
    }
    case 'banks': {
      const nums = c => String(c.banks || '').split(',').filter(Boolean).map(Number);
      return (x, y) => {
        const a = nums(x), b = nums(y);
        if (!a.length || !b.length) return last(a.length, b.length);
        for (let i = 0; i < Math.min(a.length, b.length); i++) if (a[i] !== b[i]) return a[i] - b[i];
        return a.length - b.length;
      };
    }
  }
  return (x, y) => x.rx - y.rx || str(x.name, y.name);
}
// per le prove con Node (verifica/ordina/ordina.js): nel browser non fa niente
if (typeof module === 'object' && module && module.exports) module.exports = { chanSortKinds, chanSortFn, rxGroupsNorm };
