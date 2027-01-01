// IU0VYT Flash — prova dell'ordinamento dei canali (ui/util.js, chanSortKinds e
// chanSortFn). Uso: node verifica/ordina/ordina.js — stampa una riga per prova,
// «OK» in fondo se sono tutte giuste. La lancia TestOrdinaCanali484.
'use strict';
const path = require('path');
global.location = { search: '' };
global.document = { addEventListener() {} };
const U = require(path.join(__dirname, '..', '..', 'ui', 'util.js'));

let bad = 0;
function check(nome, got, want) {
  const g = JSON.stringify(got), w = JSON.stringify(want);
  if (g !== w) { bad++; console.log('ERRORE ' + nome + ': ' + g + ' invece di ' + w); } else console.log('ok ' + nome);
}
const ch = (name, rx, o) => Object.assign({ name, rx, tx: rx, txTone: '', rxTone: '', power: 0, narrow: false, scan: true }, o || {});
const names = (list, key) => list.slice().sort(U.chanSortFn(key)).map(c => c.name);

// voci del menu: solo i dati che la radio tiene
const keys = d => U.chanSortKinds(d).map(k => k.key);
check('menu radio semplice', keys({ powers: [0], narrow: false }), ['rx', 'tx', 'name', 'tone', 'rxTone']);
check('menu radio comune', keys({ powers: [0, 2], hasScan: true }), ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'narrow', 'scan']);
check('menu Ferrite', keys({ powers: [0, 1, 2], hasScan: true, chanZones: 512, chanLoc: true }),
  ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'narrow', 'scan', 'czone', 'loc']);
check('menu TEMPRA', keys({ powers: [0, 2], hasScan: true, chanBanks: 16 }), ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'narrow', 'scan', 'banks']);
check('menu DMR', keys({ powers: [0, 2], digital: 'DMR' }), ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'mode', 'narrow']);
check('menu DMR con codice colore, slot e contatto', keys({ powers: [0, 2], digital: 'DMR', dmrCols: true, chanBanks: 250, banksZones: true }),
  ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'mode', 'narrow', 'banks', 'cc', 'slot', 'contact']);
// 4.104: radio senza la colonna «Contatto» (solo codice colore e slot); 'pick' non cambia il menu
check('menu DMR senza contatto', keys({ powers: [0, 2], digital: 'DMR', dmrCols: true, dmrCont: 'none' }),
  ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'mode', 'narrow', 'cc', 'slot']);
check('menu DMR con contatto a scelta', keys({ powers: [0, 2], digital: 'DMR', dmrCols: true, dmrCont: 'pick' }),
  ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'mode', 'narrow', 'cc', 'slot', 'contact']);
// 4.104: radio con la colonna «Gruppi RX»
check('menu DMR con i gruppi di ricezione', keys({ powers: [0, 2], digital: 'DMR', dmrCols: true, dmrRx: 32 }),
  ['rx', 'tx', 'name', 'tone', 'rxTone', 'power', 'mode', 'narrow', 'cc', 'slot', 'contact', 'rxGroups']);
check('gruppi RX in forma normale', ['2221, 222', '91;91 5', '', ' ', '16777215', '0222'].map(x => U.rxGroupsNorm(x, 32)),
  ['222,2221', '5,91', '', '', '16777215', '222']);
check('gruppi RX non validi', ['0', '16777216', 'P222', '*', '1.5', '-3', '1,2,3'].map(x => U.rxGroupsNorm(x, 2)),
  [null, null, null, null, null, null, null]);
check('gruppi RX: i doppioni non contano nel massimo', U.rxGroupsNorm('1,2,2,1', 2), '1,2');
const R = [
  ch('A', 430100000, { dig: true, rxGroups: '222,2221' }),
  ch('B', 430200000, { dig: true }),
  ch('C', 430300000, { dig: true, rxGroups: '91' }),
  ch('D', 145500000, { rxGroups: '1' }),
  ch('E', 430400000, { dig: true, rxGroups: '222' }),
  ch('F', 430500000, { dig: true, rxGroups: '91,222' }),
];
check('gruppi RX (per numeri, la lista più corta prima; senza gruppi e analogici in fondo)', names(R, 'rxGroups'), ['C', 'F', 'E', 'A', 'B', 'D']);
const labDmr = U.chanSortKinds({ powers: [0, 2], hasScan: true, digital: 'DMR', dmrCols: true, chanBanks: 250, banksZones: true }).map(k => k.label);
check('etichette DMR tutte diverse', new Set(labDmr).size, labDmr.length);
const lab = U.chanSortKinds({ powers: [0, 2], hasScan: true, digital: 'DMR', chanZones: 1, chanLoc: true, chanBanks: 2 }).map(k => k.label);
check('etichette tutte diverse', new Set(lab).size, lab.length);

const L = [
  ch('C', 145500000, { zone: 2, loc: 'JN61FV', txTone: '88.5', rxTone: 'D023N', power: 2, banks: '2,3' }),
  ch('A', 433000000, { zone: 0, loc: '', txTone: '', power: 0, narrow: true, banks: '' }),
  ch('B', 145500000, { zone: 1, loc: 'jn45aa', txTone: 'D023I', rxTone: '71.9', power: 1, scan: false, banks: '1,3' }),
  ch('D', 430000000, { zone: 2, loc: '41.9028, 12.4964', txTone: '71.9', tx: 431600000, dig: true, banks: '1' }),
  ch('E', 446006250, { zone: 1, loc: 'JN61', txTone: 'D023N', txOff: true, banks: '10' }),
];
check('frequenza (poi nome)', names(L, 'rx'), ['B', 'C', 'D', 'A', 'E']);
check('nome', names(L, 'name'), ['A', 'B', 'C', 'D', 'E']);
check('trasmissione (sola ricezione in fondo)', names(L, 'tx'), ['C', 'B', 'D', 'A', 'E']);
// D è digitale: il suo subtono non conta; CTCSS, poi DCS (N prima di I), poi senza
check('tono', names(L, 'tone'), ['C', 'E', 'B', 'D', 'A']);
check('tono in ricezione', names(L, 'rxTone'), ['B', 'C', 'D', 'A', 'E']);
check('potenza (a parità resta l\'ordine)', names(L, 'power'), ['A', 'D', 'E', 'B', 'C']);
check('modo', names(L, 'mode'), ['C', 'A', 'B', 'E', 'D']);
check('larghezza di banda', names(L, 'narrow'), ['C', 'B', 'D', 'E', 'A']);
check('scansione', names(L, 'scan'), ['C', 'A', 'D', 'E', 'B']);
check('zona (senza zona in fondo, ordine conservato)', names(L, 'czone'), ['B', 'E', 'C', 'D', 'A']);
check('locatore (vuoto in fondo, maiuscole e minuscole uguali)', names(L, 'loc'), ['D', 'B', 'E', 'C', 'A']);
check('banco (senza banchi in fondo; 10 dopo 2)', names(L, 'banks'), ['D', 'B', 'C', 'E', 'A']);
check('chiave sconosciuta = frequenza', names(L, 'boh'), names(L, 'rx'));
// due passate: prima per frequenza, poi per zona = zone in ordine, frequenze in ordine dentro la zona
const due = L.slice().sort(U.chanSortFn('rx')).sort(U.chanSortFn('czone')).map(c => c.name);
check('frequenza e poi zona', due, ['B', 'E', 'C', 'D', 'A']);
// 4.103: dati DMR. I canali analogici (anche con un dato rimasto) e quelli senza il dato vanno in fondo, nell'ordine in cui erano
const M = [
  ch('F', 430100000, { dig: true, cc: '12', slot: 2, contact: 'P2221234' }),
  ch('G', 145500000, { cc: '0', slot: 1, contact: '1' }),
  ch('H', 430200000, { dig: true, cc: '2', slot: 1, contact: '222' }),
  ch('I', 430300000, { dig: true, cc: '0', slot: 2, contact: '*' }),
  ch('J', 430400000, { dig: true, cc: '', slot: 0, contact: '' }),
  ch('K', 430500000, { dig: true, cc: '2', slot: 1, contact: '91' }),
  ch('L', 430600000, { dig: true, cc: '1', slot: 2, contact: 'p5' }),
];
check('codice colore (0 conta; 12 dopo 2)', names(M, 'cc'), ['I', 'L', 'H', 'K', 'F', 'G', 'J']);
check('slot', names(M, 'slot'), ['H', 'K', 'F', 'I', 'L', 'G', 'J']);
check('contatto (gruppi, private, a tutti)', names(M, 'contact'), ['K', 'H', 'L', 'F', 'I', 'G', 'J']);
// l'ordinamento non tocca i canali
const prima = JSON.stringify(L);
for (const k of U.chanSortKinds({ powers: [0, 2], hasScan: true, digital: 'DMR', chanZones: 1, chanLoc: true, chanBanks: 2 })) L.slice().sort(U.chanSortFn(k.key));
check('canali non modificati', JSON.stringify(L), prima);
console.log(bad ? 'FALLITE ' + bad : 'OK');
process.exit(bad ? 1 : 0);
