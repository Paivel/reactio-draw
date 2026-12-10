package main

// A link on the page (Credits, what is new, the project page) opens in the default browser. Only web addresses.
// Print: the drawing's PDF opens in the system's PDF viewer.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func openLink(u string) bool {
	l := strings.ToLower(u)
	if !strings.HasPrefix(l, "https://") && !strings.HasPrefix(l, "http://") {
		return false
	}
	return exec.Command("xdg-open", u).Start() == nil
}

/* printPDF: the PDF written to a folder of the user's own (made for it, readable by no one else) and opened in the
   system's PDF viewer; false when it could not be written or no viewer opens it */
func printPDF(name string, pdf []byte) bool {
	if len(pdf) < 5 || string(pdf[:5]) != "%PDF-" {
		return false
	}
	safe := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, name)
	safe = strings.TrimSpace(safe)
	if safe == "" {
		safe = "Reactio Draw"
	}
	dir, err := os.MkdirTemp("", "reactio-print-")
	if err != nil {
		return false
	}
	p := filepath.Join(dir, safe+".pdf")
	if err := os.WriteFile(p, pdf, 0o600); err != nil {
		return false
	}
	return exec.Command("xdg-open", p).Start() == nil
}
