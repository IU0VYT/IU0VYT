package main

import (
	"encoding/hex"
	"os/exec"
	"strings"
	"testing"
)

// vettori della RFC 7693 (appendice A) e del progetto BLAKE2; poi il confronto
// con Python (hashlib) su lunghezze attorno al confine del blocco
func TestBlake2b451(t *testing.T) {
	want := map[string]string{
		"abc": "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923",
		"":    "786a02f742015903c6c6fd852552d272912f4740e15847618a86e217f71f5419d25e1031afee585313896444934eb04b903a685b1448b755d56f701afe9be2ce",
	}
	for in, w := range want {
		got := blake2b512([]byte(in))
		if hex.EncodeToString(got[:]) != w {
			t.Errorf("%q: %x", in, got)
		}
	}
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 non disponibile")
	}
	// 4.53: su Windows «python3» può essere il collegamento finto del Microsoft
	// Store, che si trova ma non parte (esce con 9009): la prova si salta invece
	// di fallire (trovato da Claude Code il 07/12/2026 unendo la 4.52.0)
	if out, err := exec.Command(py, "-I", "-c", "import hashlib;print(hashlib.blake2b(b'abc').hexdigest())").Output(); err != nil || strings.TrimSpace(string(out)) != want["abc"] {
		t.Skipf("python3 c'è ma non parte davvero (%v): confronto con Python saltato", err)
	}
	for _, n := range []int{1, 127, 128, 129, 255, 256, 257, 1000, 4096} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(i*7 + n)
		}
		out, err := exec.Command(py, "-I", "-c", "import hashlib,sys;print(hashlib.blake2b(bytes.fromhex(sys.argv[1])).hexdigest())", hex.EncodeToString(data)).Output()
		if err != nil {
			t.Fatal(err)
		}
		got := blake2b512(data)
		if hex.EncodeToString(got[:]) != strings.TrimSpace(string(out)) {
			t.Errorf("lunghezza %d diversa da Python", n)
		}
	}
}
