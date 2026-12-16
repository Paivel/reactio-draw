package main

import (
	"os"
	"path/filepath"
	"testing"
)

// a log past 1 MB becomes ReactioDraw.old.log (replacing the one before) and a new log begins; a smaller one is kept
func TestOpenLogMovesALargeLogAside(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "ReactioDraw.log")
	old := filepath.Join(d, "ReactioDraw.old.log")
	os.WriteFile(old, []byte("older"), 0644)
	os.WriteFile(p, make([]byte, 1<<20+1), 0644)
	f := openLog(p)
	if f == nil {
		t.Fatal("no log opened")
	}
	f.WriteString("new\n")
	f.Close()
	if st, err := os.Stat(old); err != nil || st.Size() != 1<<20+1 {
		t.Fatalf("the large log was not moved aside: %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != "new\n" {
		t.Fatalf("a new log did not begin: %q", b)
	}
	f = openLog(p)
	f.WriteString("more\n")
	f.Close()
	if b, _ := os.ReadFile(p); string(b) != "new\nmore\n" {
		t.Fatalf("a small log was not kept: %q", b)
	}
}
