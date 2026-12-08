package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"path"

	"shamsainkreader/dict"
)

// The Dictionaries screen on the device (e2e/scenarios/dictionaries.txt): devtest serves a release of SoheilDict's
// from this computer, as GitHub would, so getting and removing a dictionary is tried with no site in the way.
//
//	dictionaries-serve  dictionaries.json (version "e2e") offering two dictionaries of our own: e2e-de-de, German
//	                    explained in German (a same-language one, so the screen lists it: its first row), its zip an
//	                    .ifo alone (a word is never looked up in it: no German book is opened); and e2e-de-en, across
//	                    languages, which the screen leaves out. The device reads it through dev/dictionaries-url (dev
//	                    mode: env SHAMSAINK_DEV=1). When the scenario ends: dev/dictionaries-url and
//	                    dictionaries/e2e-* removed, the reader's own dictionaries/.soheildict.json (SoheilDict's list
//	                    last read) put back; on the simulated device its Wi-Fi on, as a device's is while devtest
//	                    reaches it (sim/wifi).
func (p *player) dictionariesServe() (string, error) {
	d := p.d
	const name = "e2e-de-de"
	var zb bytes.Buffer
	z := zip.NewWriter(&zb)
	w, _ := z.Create(name + "/" + name + ".ifo")
	w.Write([]byte("StarDict's dict ifo file\nversion=3.0.0\nbookname=E2E German\nwordcount=0\nidxfilesize=0\nlang=de-de\n"))
	if err := z.Close(); err != nil {
		return "", err
	}
	sum := sha256.Sum256(zb.Bytes())
	rel := dict.Release{Version: "e2e", Dictionaries: []dict.Offer{
		{Name: name, Title: "E2E German (our own test)", Lang: "de-de", License: "Apache-2.0", Version: "e2e",
			File: name + ".zip", Size: int64(zb.Len()), SHA256: hex.EncodeToString(sum[:])},
		{Name: "e2e-de-en", Title: "E2E German–English (across languages: not listed)", Lang: "de-en", License: "Apache-2.0",
			Version: "e2e", File: "e2e-de-en.zip", Size: 1, SHA256: "00"},
	}}
	js, err := json.Marshal(rel)
	if err != nil {
		return "", err
	}
	files := map[string][]byte{"dictionaries.json": js, name + ".zip": zb.Bytes()}
	l, err := d.listenHere()
	if err != nil {
		return "", fmt.Errorf("serving the dictionaries: %v", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := files[path.Base(r.URL.Path)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	})}
	go srv.Serve(l)
	base := "http://" + l.Addr().String() + "/"
	dir, dicts := d.a.Dir+"/dev", d.a.Dir+"/dictionaries"
	if _, err := d.sh(fmt.Sprintf("mkdir -p %s %s && echo %s > %s/dictionaries-url && "+
		"{ [ ! -f %s/.soheildict.json ] || cp -p %s/.soheildict.json %s/.soheildict.json.e2e; }", dir, dicts, base, dir, dicts, dicts, dicts), nil); err != nil {
		srv.Close()
		return "", fmt.Errorf("dev/dictionaries-url on the device: %v", err)
	}
	if d.a.Local != "" { // the simulated device's Wi-Fi on (device/wifi.go, simWiFi)
		d.sh("mkdir -p "+d.a.Local+"/sim && echo on > "+d.a.Local+"/sim/wifi", nil)
	}
	p.cleanups = append(p.cleanups, func() {
		srv.Close()
		d.sh(fmt.Sprintf("rm -f %s/dictionaries-url; rmdir %s 2>/dev/null; rm -rf %s/e2e-* %s/.e2e-*.part; "+
			"if [ -f %s/.soheildict.json.e2e ]; then mv %s/.soheildict.json.e2e %s/.soheildict.json; else rm -f %s/.soheildict.json; fi; true",
			dir, dir, dicts, dicts, dicts, dicts, dicts, dicts), nil)
	})
	return fmt.Sprintf("2 dictionaries (1 listed) at %s", base), nil
}
