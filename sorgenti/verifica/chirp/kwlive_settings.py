#!/usr/bin/env python3
# IU0VYT Flash — canali, ponti e firmware delle radio ricetrasmittenti
# Copyright (C) 2026 Daniele "IU0VYT" Bonifazi
# SPDX-License-Identifier: GPL-3.0-or-later
# Software libero: GNU General Public License versione 3 o successiva, SENZA
# ALCUNA GARANZIA. Testo della licenza in LICENSE.txt; autori e licenze di terzi
# in AUTORI_E_LICENZE.txt.

# 4.102: impostazioni delle Kenwood che si programmano con i comandi del PC
# (TH-F6A, TH-F7E, TH-G71, TH-D7, TH-D7G, TM-D700). In CHIRP (https://chirpmyradio.com,
# GNU GPL; kenwood_live.py e kenwood_d7.py) queste voci non stanno in una
# memoria: ogni voce è un comando. Qui si ricava, dal codice di CHIRP, l'elenco
# delle voci con il loro comando e la forma del valore (settings_kwlive.json), e
# si fa da riferimento per le prove: una radio finta risponde ai comandi con i
# valori di un file, e si guarda che cosa legge e che cosa invia CHIRP.
#
#   kwlive_settings.py extract                       tabella di tutte le classi (JSON)
#   kwlive_settings.py values <classe> <stato.json>  valori letti da CHIRP
#   kwlive_settings.py apply  <classe> <stato.json> <mod.json>
#                                                    comandi inviati da CHIRP
#   (stato.json: {"comando": "valore"}; mod.json: {"nome della voce": valore})
import json
import logging
import os
import sys

sys.path.insert(0, os.environ.get("CHIRP_DIR", "."))
import builtins  # noqa: E402
if not hasattr(builtins, "_"):
    builtins._ = lambda s: s
logging.disable(logging.CRITICAL)

from chirp import chirp_common, settings as cs  # noqa: E402
from chirp.drivers import kenwood_d7 as kd7  # noqa: E402
from chirp.drivers import kenwood_live as kl  # noqa: E402

CLASSES = {
    "TH-F6": kl.THF6ARadio, "TH-F7": kl.THF7ERadio, "TH-G71": kl.THG71Radio,
    "TH-D7": kd7.THD7Radio, "TH-D7G": kd7.THD7GRadio, "TM-D700": kd7.TMD700Radio,
}


class Fake:
    """Radio finta: stato = {"comando": "valore"}; registra le scritture."""

    def __init__(self, state):
        self.state = dict(state)
        self.sent = []

    def line(self, text):
        text = text.strip()
        if text in self.state:  # richiesta
            v = self.state[text]
            if v is None:
                return "N"
            if " " in text:
                return text + "," + v
            return text + " " + v if v != "" else text
        # scrittura: «CMD valore» oppure «CMD n,valore»
        for cmd in sorted(self.state, key=len, reverse=True):
            if " " in cmd and text.startswith(cmd + ","):
                self.state[cmd] = text[len(cmd) + 1:]
                self.sent.append(text)
                return text
            if " " not in cmd and text.startswith(cmd + " "):
                self.state[cmd] = text[len(cmd) + 1:]
                self.sent.append(text)
                return text
        return "?"


def make(cls, fake):
    r = cls.__new__(cls)
    r.pipe = None
    r._memcache = {}
    r._setcache = {}
    r._cur_setting = 0
    r._setting_count = 0
    r._vfo = 0
    r.status_fn = lambda s: None
    if issubclass(cls, kd7.KenwoodD7Family):
        r._command = lambda cmd, *a: fake.line(" ".join((cmd,) + a))
    else:
        r.command = lambda pipe, cmd, *a: fake.line(" ".join((cmd,) + a))
        # difetto di CHIRP 89f2e95d: set_settings chiama _get_setting_options, che
        # non esiste (la scrittura di una voce a elenco della TH-F6A / TH-F7E si
        # ferma con un errore). Qui si dà la funzione che il codice si aspetta
        if hasattr(cls, "_SETTINGS_OPTIONS") and not hasattr(cls, "_get_setting_options"):
            r._get_setting_options = lambda name: cls._SETTINGS_OPTIONS[name]
    return r


def walk(group, path=()):
    for el in group:
        if isinstance(el, cs.RadioSetting):
            yield path, el
        else:
            sub = path
            if not isinstance(el, cs.RadioSettings):
                sub = path + (el.get_shortname(),)
            if isinstance(el, kd7.D7Group):
                yield path, el
            else:
                yield from walk(el, sub)


def val_spec(el):
    v = el.value
    out = {"key": el.get_name(), "label": el.get_shortname()}
    if isinstance(v, cs.RadioSettingValueBoolean):
        out["type"] = "bool"
    elif isinstance(v, cs.RadioSettingValueMap):
        out["type"] = "list"
        out["options"] = list(v.get_options())
    elif isinstance(v, cs.RadioSettingValueList):
        out["type"] = "list"
        out["options"] = list(v.get_options())
    elif isinstance(v, cs.RadioSettingValueInteger):
        out["type"] = "int"
        out["min"], out["max"] = v.get_min(), v.get_max()
    elif isinstance(v, cs.RadioSettingValueFloat):
        out["type"] = "float"
        out["min"], out["max"] = v.get_min(), v.get_max()
    elif isinstance(v, cs.RadioSettingValueString):
        out["type"] = "str"
        out["maxlen"] = v._maxlength
        out["charset"] = "".join(v._charset)
    else:
        raise TypeError(type(v))
    return out


def f6_table(cls):
    """TH-F6A / TH-F7E: le voci sono scritte dentro get_settings."""
    state = {}

    class Any(dict):
        def __contains__(self, k):
            return True

        def __getitem__(self, k):
            return "1"
    fake = Fake({})
    fake.state = Any()
    r = make(cls, fake)
    r.command = lambda pipe, cmd, *a: cmd + " 1"
    out = []
    for path, el in walk(r.get_settings()):
        s = val_spec(el)
        s["cmd"] = s.pop("key")
        s["group"] = " / ".join(path)
        if s["type"] == "list":
            s["digits"] = 2 if len(s["options"]) > 9 else 1
        if s["type"] == "int":
            s["digits"] = 2 if s["max"] > 9 else 1
        out.append(s)
    del state
    return out


def g71_table():
    lv = kl.THG71_POWER_LEVELS
    wire = [str(kl.THG71_POWER_MAP_REV[x]) for x in lv]
    out = [
        {"cmd": "PC 0", "group": "Basic Settings", "label": "VHF Transmit Power", "type": "map",
         "options": lv, "wire": wire, "key": "pc_vhf"},
        {"cmd": "PC 1", "group": "Basic Settings", "label": "UHF Transmit Power", "type": "map",
         "options": lv, "wire": wire, "key": "pc_uhf"},
        {"cmd": "SQ 0", "group": "Basic Settings", "label": "Squelch Level", "type": "int",
         "min": 0, "max": 5, "digits": 2, "key": "squelch"},
    ]
    for i in range(10):
        out.append({"cmd": "DM %02i" % i, "group": "DTMF Memories", "label": "DTMF Memory %i" % i,
                    "type": "dtmf", "maxlen": 16, "charset": "0123456789ABCD*#", "key": "dm_%02i" % i})
    return out


def d7_table(cls):
    r = make(cls, Fake({}))
    out = []

    def menu(entries, path):
        for name, what in entries:
            if isinstance(what, tuple):
                menu(what, path + (name,))
                continue
            sd = r._get_setting_data(name)
            t = sd["type"]
            if t == "undefined":
                continue
            s = {"cmd": name, "group": " / ".join(path), "label": what}
            for arg in ("get_requires", "set_requires"):
                if arg in sd:
                    s[arg] = [[p, "1" if v is True else "0" if v is False else str(v)] for p, v in sd[arg]]
            if t == "bool":
                s["type"] = "bool"
            elif t == "list":
                s["type"] = "list"
                s["options"] = list(sd["values"])
                s["digits"] = r._get_setting_digits(sd)
            elif t == "integer":
                s["type"] = "int"
                s["min"], s["max"] = sd["min"], sd["max"]
                s["digits"] = r._get_setting_digits(sd)
            elif t == "string":
                s["type"] = "str"
                s["maxlen"] = sd["max_len"]
                s["charset"] = sd.get("charset", chirp_common.CHARSET_ASCII)
            elif t == "map":
                s["type"] = "map"
                s["options"] = [a for a, _ in sd["map"]]
                s["wire"] = [b for _, b in sd["map"]]
            elif t is kd7.KenwoodD7Position:
                s["type"] = "pos"
            elif t is kd7.KenwoodD7DTMFMemory:
                # due comandi: il nome («DMN nn») e le cifre («DM nn»)
                idx = "%02d" % int(name.split(" ", 1)[1])
                grp = " / ".join(path + (what,))
                out.append({"cmd": "DMN " + idx, "group": grp, "label": "Memory Name", "type": "str",
                            "maxlen": 8, "charset": chirp_common.CHARSET_ASCII})
                out.append({"cmd": "DM " + idx, "group": grp, "label": "Memory Value", "type": "dtmf",
                            "maxlen": 16, "charset": kd7.KenwoodD7DTMFMemory.DTMF_CHARSET})
                continue
            elif t is kd7.KenwoodD7ProgrammableVFOs:
                # un comando per banda («PV n»), con i due limiti in MHz
                for band, index, lo, hi in r._PROGRAMMABLE_VFOS:
                    out.append({"cmd": "PV %d" % index, "group": " / ".join(path + (what,)), "label": band,
                                "type": "pv", "min": lo, "max": hi})
                continue
            else:
                raise TypeError("%s: %r" % (name, t))
            out.append(s)
    menu(cls._SETTINGS_MENUS, ())
    return out


def extract():
    out = {}
    for name, cls in CLASSES.items():
        if issubclass(cls, kd7.KenwoodD7Family):
            out[name] = d7_table(cls)
        elif cls is kl.THG71Radio:
            out[name] = g71_table()
        else:
            out[name] = f6_table(cls)
    return out


def values(cls, fake):
    r = make(cls, fake)
    out = {}
    for _path, el in walk(r.get_settings()):
        if isinstance(el, kd7.D7Group):
            for sub in walk(el):
                out[sub[1].get_name()] = sub[1].value.get_value()
            continue
        out[el.get_name()] = el.value.get_value()
    return r, out


def apply(cls, fake, mods):
    r = make(cls, fake)
    top = r.get_settings()
    flat = {}
    for _path, el in walk(top):
        if isinstance(el, kd7.D7Group):
            for sub in walk(el):
                flat[sub[1].get_name()] = sub[1]
            continue
        flat[el.get_name()] = el
    fake.sent = []
    for k, v in mods.items():
        flat[k].value.set_value(v)
    r.set_settings(top)
    return fake.sent


def main():
    mode = sys.argv[1]
    if mode == "extract":
        json.dump(extract(), sys.stdout, ensure_ascii=False, indent=1, sort_keys=True)
        return
    cls = CLASSES[sys.argv[2]]
    fake = Fake(json.load(open(sys.argv[3], encoding="utf-8")))
    if mode == "values":
        _r, v = values(cls, fake)
        json.dump(v, sys.stdout, ensure_ascii=False, sort_keys=True)
    elif mode == "apply":
        sent = apply(cls, fake, json.load(open(sys.argv[4], encoding="utf-8")))
        json.dump({"sent": sent, "state": fake.state}, sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
