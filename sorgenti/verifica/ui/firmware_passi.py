#!/usr/bin/env python3
# IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
# Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Verifica dell'interfaccia (4.102): la finestra del firmware resta aperta dopo ogni passo riuscito
# (aggiornamento, copia intera, modulo SSB) e offre «Torna alla gestione del firmware»; «Chiudi» ed Esc
# la chiudono solo su richiesta. Le risposte del server sono simulate nella pagina: non serve nessuna radio.
# Serve Python con «playwright» e un Chrome installato (percorso in CHROME, altrimenti
# /usr/bin/google-chrome). Si avvia il programma (su Linux stampa l'indirizzo) e poi:
#   firmware_passi.py <indirizzo stampato dal programma>
# L'ultima riga deve essere «NON A POSTO: 0».
import os, sys, json
from playwright.sync_api import sync_playwright
url = sys.argv[1]
STUB = """() => {
  window.__calls = []; window.__st = {state:'done', result:{}, log:['riga 1'], phase:'x', done:1, total:1};
  const real = window.api;
  window.api = async (name, body, opts) => {
    window.__calls.push(name);
    if (name === 'fw/load') return {state:'ready', firmware: window.__fw, skipped: []};
    if (name === 'fw/start' || name === 'fw/fullcopy' || name === 'fw/ssb' || name === 'fw/ferrite/parts' || name === 'fw/fullrestore') return {};
    if (name === 'cable/status') return window.__st;
    if (name === 'fw/info') return {rt950exp: true, rt950copy: {ok:true, path:'C:/x/copia.bin', from:'orig', restored:false}};
    if (name === 'fw/ssb/pick') return {path:'C:/x/orig.btf'};
    return real(name, body, opts);
  };
}"""
STATE = """() => { const d = document.querySelector('.fwdlg'); if (!d) return {open:false};
  const vis = s => { const e = d.querySelector(s); return !!e && getComputedStyle(e).display !== 'none'; };
  const ok = d.querySelector('[data-ok]'), no = d.querySelector('[data-no]');
  return {open:true, setup:vis('[data-setup]'), run:vis('[data-run]'), okVis:vis('[data-ok]'), okText:ok.textContent, okDis:ok.disabled, okPrimary:ok.classList.contains('primary'),
    noText:no.textContent, noPrimary:no.classList.contains('primary'), fin:d.querySelector('[data-final]').textContent,
    confirm:d.querySelector('[data-confirm]').checked, typed:d.querySelector('[data-typed]').value, ssb:vis('[data-ssbox]'), focus: document.activeElement === ok}; }"""
bad = 0
def check(what, cond, st):
    global bad
    bad += 0 if cond else 1
    print('OK ' if cond else 'NO ', what, '' if cond else json.dumps(st, ensure_ascii=False))
with sync_playwright() as pw:
    b = pw.chromium.launch(executable_path=os.environ.get('CHROME', '/usr/bin/google-chrome'), args=['--no-sandbox'])
    for lang in ['it', 'en']:
        ctx = b.new_context(viewport={'width': 1366, 'height': 800})
        pg = ctx.new_page()
        errs = []
        pg.on('pageerror', lambda e: errs.append(str(e)))
        pg.goto(url); pg.wait_for_timeout(1500)
        pg.evaluate("l => I18N.use(l)", lang); pg.wait_for_timeout(800)
        pg.evaluate(STUB)
        # --- BJ-8300 (.anc): due passi di fila
        pg.evaluate("""() => { window.__fw = {kind:'anc', name:'BJ8300_V0.12.anc', version:'V0.12', target:'Bajeton BJ-8300', confirm:'BJ8300', valid:true, size:677306, origin:'file', sha256:'ab', checks:[], models:[]};
          Firmware.open('anc', 'bj-8300', 'bj-8300'); }""")
        pg.wait_for_timeout(800)
        pg.click('.fwdlg [data-file]'); pg.wait_for_timeout(300)
        for giro in (1, 2):
            pg.check('.fwdlg [data-confirm]')
            pg.fill('.fwdlg [data-typed]', 'BJ8300'); pg.wait_for_timeout(200)
            st = pg.evaluate(STATE)
            check(f'[{lang}] giro {giro}: pronto a partire', st['setup'] and not st['okDis'], st)
            pg.click('.fwdlg [data-ok]'); pg.wait_for_timeout(300)
            pg.click('#modal-root .overlay:last-child footer button[data-id=ok]'); pg.wait_for_timeout(900)
            st = pg.evaluate(STATE)
            check(f'[{lang}] giro {giro}: finito, finestra aperta, pulsante per restare visibile e principale', st['open'] and st['run'] and st['okVis'] and not st['okDis'] and st['okPrimary'] and not st['noPrimary'] and st['focus'], st)
            if lang == 'it':
                check(f'[{lang}] giro {giro}: testi', st['okText'] == '↩ Torna alla gestione del firmware' and 'resta aperta' in st['fin'] and st['noText'] == 'Chiudi', st)
            pg.click('.fwdlg [data-ok]'); pg.wait_for_timeout(400)
            st = pg.evaluate(STATE)
            check(f'[{lang}] giro {giro}: tornato alla gestione, conferme azzerate', st['open'] and st['setup'] and not st['run'] and not st['confirm'] and st['typed'] == '' and st['okDis'], st)
        # errore: il pulsante c'è come prima, le conferme restano
        pg.check('.fwdlg [data-confirm]'); pg.fill('.fwdlg [data-typed]', 'BJ8300')
        pg.evaluate("() => { window.__st = {state:'error', error:'la radio non risponde', log:[], done:0, total:1}; }")
        pg.click('.fwdlg [data-ok]'); pg.wait_for_timeout(300)
        pg.click('#modal-root .overlay:last-child footer button[data-id=ok]'); pg.wait_for_timeout(900)
        st = pg.evaluate(STATE)
        check(f'[{lang}] errore: finestra aperta con il pulsante', st['open'] and st['okVis'] and st['fin'].startswith('❌') and 'resta aperta' not in st['fin'], st)
        pg.click('.fwdlg [data-ok]'); pg.wait_for_timeout(300)
        st = pg.evaluate(STATE)
        check(f'[{lang}] errore: tornato, conferme conservate', st['setup'] and st['confirm'] and st['typed'] == 'BJ8300', st)
        pg.click('.fwdlg [data-no]'); pg.wait_for_timeout(300)
        check(f'[{lang}] «Chiudi» chiude', not pg.evaluate(STATE)['open'], {})
        # --- RT-950 Pro, scheda originale: copia intera, poi modulo SSB visibile scegliendo Ferrite
        pg.evaluate("() => { window.__st = {state:'done', result:{fullCopy:'C:/x/copia.bin'}, log:[], done:1, total:1}; Firmware.open('bj9000', 'bj-9000', 'rtl-rt-950-pro'); }")
        pg.wait_for_timeout(900)
        st = pg.evaluate(STATE)
        check(f'[{lang}] RT-950 Pro originale: modulo SSB nascosto in «Aggiorna»', st['open'] and not st['ssb'], st)
        pg.evaluate("""() => { window.__fw = {kind:'bj9000', flavor:'service', name:'rt950pro_flash_backup_restore.btf', target:'Radtel RT-950 Pro', confirm:'BJ9000', valid:true, size:1000, origin:'file', sha256:'cd', checks:[], models:[]}; }""")
        pg.click('.fwdlg [data-file]'); pg.wait_for_timeout(300)
        pg.click('.fwdlg [data-fcbtn]'); pg.wait_for_timeout(300)
        pg.click('#modal-root .overlay:last-child footer button[data-id=ok]'); pg.wait_for_timeout(900)
        st = pg.evaluate(STATE)
        check(f'[{lang}] copia intera finita: finestra aperta, pulsante per restare', st['open'] and st['okVis'] and not st['okDis'], st)
        pg.click('.fwdlg [data-ok]', timeout=3000); pg.wait_for_timeout(400)
        pg.check('.fwdlg input[name=flmode][value=replace]'); pg.wait_for_timeout(200)
        pg.select_option('.fwdlg [data-fltarget]', 'ferrite'); pg.wait_for_timeout(300)
        st = pg.evaluate(STATE)
        check(f'[{lang}] passaggio a Ferrite: modulo SSB visibile da questa finestra', st['setup'] and st['ssb'], st)
        pg.select_option('.fwdlg [data-fltarget]', 'nicfw'); pg.wait_for_timeout(300)
        check(f'[{lang}] passaggio a nicFW950: modulo SSB nascosto', not pg.evaluate(STATE)['ssb'], {})
        pg.select_option('.fwdlg [data-fltarget]', 'hiram'); pg.wait_for_timeout(300)
        pg.evaluate("() => { window.__st = {state:'done', result:{ssb:true}, log:[], done:1, total:1}; }")
        pg.click('.fwdlg [data-ssbtn]'); pg.wait_for_timeout(300)
        pg.click('#modal-root .overlay:last-child footer button[data-id=ok]'); pg.wait_for_timeout(1000)
        st = pg.evaluate(STATE)
        check(f'[{lang}] modulo SSB finito: finestra aperta', st['open'] and st['okVis'] and st['run'], st)
        pg.click('.fwdlg [data-ok]'); pg.wait_for_timeout(300)
        check(f'[{lang}] dopo il modulo SSB si torna alla gestione', pg.evaluate(STATE)['setup'], {})
        pg.keyboard.press('Escape'); pg.wait_for_timeout(300)
        check(f'[{lang}] Esc chiude', not pg.evaluate(STATE)['open'], {})
        check(f'[{lang}] nessun errore di pagina', not errs, errs)
        ctx.close()
print('NON A POSTO:', bad)
