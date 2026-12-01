// IU0VYT Flash — banco di prova di ui/i18n.js fuori dal browser (prova TestI18nRuntime448)
// uso: node verifica/i18n/tr.js <cartella ui> <lingua> < testi italiani, uno per riga
// stampa una riga per testo: la traduzione, o il testo stesso se non c'è
'use strict';
const fs = require('fs'), path = require('path');
const ui = process.argv[2], lang = process.argv[3];
global.document = { documentElement: {}, addEventListener() {}, querySelectorAll() { return []; } };
global.window = global;
global.localStorage = { getItem() { return null; }, setItem() {} };
global.fetch = async u => ({ ok: true, text: async () => fs.readFileSync(path.join(ui, u), 'utf8') });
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
