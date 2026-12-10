package main

// Print on Linux: the page's PDF is written to a folder of the user's own and opened in the PDF viewer; anything that is
// not a PDF is refused, and the name cannot lead the file anywhere else.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPrintPDF(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(bin, "opened")
	/* a stand-in for xdg-open that notes what it was given */
	if err := os.WriteFile(filepath.Join(bin, "xdg-open"), []byte("#!/bin/sh\nprintf '%s' \"$1\" > '"+log+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if printPDF("x", []byte("<html>not a pdf")) {
		t.Fatal("a file that is not a PDF was opened")
	}
	pdf := []byte("%PDF-1.4\n%%EOF\n")
	if !printPDF("../../etc/My drawing; rm -rf ~", pdf) {
		t.Fatal("the PDF was not opened")
	}
	var p string
	for i := 0; i < 100 && p == ""; i++ {
		b, _ := os.ReadFile(log)
		p = string(b)
		time.Sleep(20 * time.Millisecond)
	}
	if p == "" {
		t.Fatal("the viewer was not started")
	}
	base := filepath.Base(p)
	if base != "etcMy drawing rm -rf.pdf" || strings.Contains(filepath.Dir(p), "etc") {
		t.Fatalf("the file went to %q", p)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != string(pdf) {
		t.Fatalf("the PDF written is not the page's: %v", err)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("the PDF can be read by others: %v", st.Mode())
	}
	dst, _ := os.Stat(filepath.Dir(p))
	if dst.Mode().Perm() != 0o700 {
		t.Fatalf("its folder can be read by others: %v", dst.Mode())
	}
	os.RemoveAll(filepath.Dir(p))
}
