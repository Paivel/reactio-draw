package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The watched Excel file: its time, the same time again, the file again once it changed, gone, and nothing for a file not
// chosen in the Open panel or not an .xlsx.
func TestFileIf(t *testing.T) {
	d := t.TempDir()
	app.base = filepath.Join(d, "base")
	os.MkdirAll(app.base, 0755)
	t.Setenv("HOME", d)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(d, "cfg"))
	allowMu.Lock()
	allowList = nil
	allowMu.Unlock()
	p := filepath.Join(d, "inventory.xlsx")
	os.WriteFile(p, []byte("one"), 0644)
	if r := fileIf(p, 0, true); r["ok"] != false {
		t.Fatalf("a file not chosen was answered: %v", r)
	}
	allowPath(p)
	r := fileIf(p, 0, true)
	if r["ok"] != true || r["b64"] != nil {
		t.Fatalf("stat: %v", r)
	}
	mt := r["mtime"].(float64)
	if r := fileIf(p, mt, false); r["same"] != true || r["b64"] != nil {
		t.Fatalf("same time: %v", r)
	}
	later := time.Now().Add(5 * time.Second)
	os.WriteFile(p, []byte("two"), 0644)
	os.Chtimes(p, later, later)
	r = fileIf(p, mt, false)
	if b, _ := base64.StdEncoding.DecodeString(r["b64"].(string)); string(b) != "two" || r["mtime"].(float64) == mt || r["name"] != "inventory.xlsx" {
		t.Fatalf("changed: %v", r)
	}
	os.Remove(p)
	if r := fileIf(p, mt, false); r["gone"] != true {
		t.Fatalf("gone: %v", r)
	}
	q := filepath.Join(d, "notes.txt")
	os.WriteFile(q, []byte("x"), 0644)
	allowPath(q)
	if r := fileIf(q, 0, true); r["ok"] != false {
		t.Fatalf("not an .xlsx: %v", r)
	}
}
