package main

// Copy for LaTeX on Linux: the HTML and the text the app puts on the clipboard reach another program. Needs a display
// (run under Xvfb: RD_CLIPTEST=1 xvfb-run go test -run TestClipboard); skipped otherwise.

import (
	"os"
	"os/exec"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	t_gtk_init         func(argc, argv uintptr)
	t_gtk_main_iter_do func(blocking bool) bool
)

func clipGTK(t *testing.T) {
	gtk, err := open("libgtk-3.so.0")
	if err != nil {
		t.Skip("no GTK 3")
	}
	purego.RegisterLibFunc(&t_gtk_init, gtk, "gtk_init")
	purego.RegisterLibFunc(&t_gtk_main_iter_do, gtk, "gtk_main_iteration_do")
	if glib, err := open("libglib-2.0.so.0"); err == nil {
		purego.RegisterLibFunc(&g_free, glib, "g_free")
	}
	t_gtk_init(0, 0)
	loadClip(gtk)
	if !clipOK {
		t.Fatal("the GTK clipboard functions did not load")
	}
}

const (
	testHTML = `<meta charset="utf-8"><div data-reactio-latex="{&quot;name&quot;:&quot;fig1&quot;}">\includegraphics{fig1.pdf} — η²</div>`
	testText = `\input{figures/fig1.tex} % η² ✓`
)

func TestClipboard(t *testing.T) {
	if os.Getenv("RD_CLIPTEST") == "" || os.Getenv("DISPLAY") == "" {
		t.Skip("set RD_CLIPTEST=1 and run under a display")
	}
	if os.Getenv("RD_CLIPREAD") != "" {
		return
	}
	clipGTK(t)
	if !clipSet(testHTML, testText) {
		t.Fatal("GTK did not take the clipboard")
	}
	/* another program reads it while this one serves it */
	c := exec.Command(os.Args[0], "-test.run", "TestClipboardRead", "-test.v")
	c.Env = append(os.Environ(), "RD_CLIPREAD=1")
	out := make(chan []byte, 1)
	go func() { b, _ := c.CombinedOutput(); out <- b }()
	deadline := time.After(20 * time.Second)
	for {
		select {
		case b := <-out:
			s := string(b)
			t.Log(s)
			if !contains(s, "HTML OK") || !contains(s, "TEXT OK") {
				t.Fatal("the other program did not get both")
			}
			return
		case <-deadline:
			t.Fatal("the reader did not finish")
		default:
			t_gtk_main_iter_do(false)
			time.Sleep(2 * time.Millisecond)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestClipboardRead(t *testing.T) {
	if os.Getenv("RD_CLIPREAD") == "" {
		t.Skip("run by TestClipboard")
	}
	clipGTK(t)
	cb := gtk_clipboard_get(gdk_atom_intern("CLIPBOARD", false))
	txt := goString(gtk_clipboard_wait_for_text(cb), true)
	if txt == testText {
		t.Log("TEXT OK")
	} else {
		t.Errorf("text: %q", txt)
	}
	sd := gtk_clipboard_wait_for_conts(cb, gdk_atom_intern("text/html", false))
	if sd == 0 {
		t.Fatal("no text/html on the clipboard")
	}
	n := gtk_selection_data_get_length(sd)
	p := gtk_selection_data_get_data(sd)
	b := make([]byte, n)
	for i := range b {
		b[i] = *(*byte)(unsafe.Pointer(p + uintptr(i)))
	}
	gtk_selection_data_free(sd)
	if string(b) == testHTML {
		t.Log("HTML OK")
	} else {
		t.Errorf("html: %q", string(b))
	}
}
