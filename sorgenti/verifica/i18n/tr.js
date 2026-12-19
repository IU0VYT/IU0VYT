// IU0VYT Flash — banco di prova di ui/i18n.js fuori dal browser (prova TestI18nRuntime448)
// uso: node verifica/i18n/tr.js <lingua> < testi italiani, uno per riga
// stampa una riga per testo: la traduzione, o il testo stesso se non c'è
// 4.69: la cartella dell'interfaccia è sempre ../../ui accanto a questo file
// (non si prende più dalla riga di comando) e la lingua è un codice di due lettere
'use strict';
const fs = require('fs'), path = require('path');
const ui = path.join(__dirname, '..', '..', 'ui');
// la lingua scelta deve essere una di quelle in ui/lang (codice di due lettere)
const langs = fs.readdirSync(path.join(ui, 'lang'))
  .filter(f => /^[a-z]{2}\.tsv$/.test(f)).map(f => f.slice(0, 2));
const lang = langs.find(l => l === process.argv[2]);
if (!lang) {
  console.error('lingua non valida: ' + process.argv[2] + ' (possibili: ' + langs.join(' ') + ')');
  process.exit(2);
}
global.document = { documentElement: {}, addEventListener() {}, querySelectorAll() { return []; } };
global.window = global;
global.localStorage = { getItem() { return null; }, setItem() {} };
global.fetch = async u => {
  const code = langs.find(l => 'lang/' + l + '.tsv' === u);
  if (!code) return { ok: false, status: 404, text: async () => '' };
  return { ok: true, text: async () => fs.readFileSync(path.join(ui, 'lang', code + '.tsv'), 'utf8') };
};
global.MutationObserver = class { observe() {} };
const src = fs.readFileSync(path.join(ui, 'i18n.js'), 'utf8').replace(/^const I18N/m, 'global.I18N');
try { (0, eval)(src); } catch (e) { /* il resto del file cerca la pagina: qui serve solo I18N */ }
(async () => {
  await I18N.loadPatterns();
  I18N.dict = await I18N.fetchTSV(lang);
  I18N.lang = lang;
  for (const l of fs.readFileSync(0, 'utf8').split('\n')) {
    if (l) console.log(I18N.tr(l) ?? l);
  }
})();
