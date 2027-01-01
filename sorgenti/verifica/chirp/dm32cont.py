# dm32cont.py <cartella di CHIRP> <immagine> <uscita> <voce> <nome> <numero> <tipo: 0 privata, 1 gruppo, 2 a tutti>
# 4.104: aggiunge un contatto con il driver di CHIRP (_set_contacts) e salva l'immagine;
# serve a TestDm32ChirpContatto4104 per confrontare l'indice rifatto da noi con quello di CHIRP
import sys
sys.path.insert(0, sys.argv[1])
from chirp import directory, chirp_common
from chirp.drivers import baofeng_dm32uv as d
cls = [c for c in vars(d).values() if isinstance(c, type) and hasattr(c, '_set_contacts') and getattr(c, 'MODEL', '') == 'DM-32UV'][0]
r = cls(sys.argv[2])
cs = dict(r._contacts())
k = int(sys.argv[4])
assert k not in cs, sorted(cs)

cs[k] = (sys.argv[5], int(sys.argv[6]), int(sys.argv[7]))
r._set_contacts(cs)
r.save_mmap(sys.argv[3])
