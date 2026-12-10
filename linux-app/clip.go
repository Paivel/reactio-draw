package main

// Copy for LaTeX: the page hands the app its HTML (the editable-figure manifest) and the plain-text line, and the app puts
// both on the clipboard through GTK, as the Mac app does through its pasteboard. The page cannot write them itself here:
// WebKitGTK lets a page write the clipboard only in some setups (not at all under Wayland in many of them).

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	gdk_atom_intern               func(name string, onlyIfExists bool) uintptr
	gtk_clipboard_get             func(sel uintptr) uintptr
	gtk_clipboard_set_with_data   func(cb, targets uintptr, n uint32, get, clear, data uintptr) bool
	gtk_clipboard_store           func(cb uintptr)
	gtk_clipboard_set_can_store   func(cb, targets uintptr, n int32)
	gtk_selection_data_set        func(sd, typ uintptr, format int32, data uintptr, length int32)
	gtk_selection_data_set_text   func(sd, str uintptr, length int32) bool
	gtk_clipboard_wait_for_text   func(cb uintptr) uintptr
	gtk_clipboard_wait_for_conts  func(cb, target uintptr) uintptr
	gtk_selection_data_get_data   func(sd uintptr) uintptr
	gtk_selection_data_get_length func(sd uintptr) int32
	gtk_selection_data_free       func(sd uintptr)
	clipOK                        bool
)

/* GtkTargetEntry: the name of a type, its flags, and the number the get callback is told */
type targetEntry struct {
	target uintptr
	flags  uint32
	info   uint32
}

const (
	clipHTMLInfo = 1
	clipTextInfo = 2
)

/* what is on the clipboard, kept here while the app owns it (GTK asks for it when another program pastes) */
var (
	clipHTML, clipText     []byte
	clipTargets            []targetEntry
	clipNames              [][]byte
	clipGetCB, clipClearCB uintptr
	clipHTMLAtom           uintptr
)

func cstr(s string) []byte { return append([]byte(s), 0) }

/* loadClip: the GTK clipboard functions (in GTK 3 and its GDK); without them Copy for LaTeX answers that it could not */
func loadClip(gtk uintptr) {
	gdk, err := open("libgdk-3.so.0")
	if err != nil {
		gdk = gtk
	}
	for _, s := range []struct {
		lib  uintptr
		name string
	}{{gdk, "gdk_atom_intern"}, {gtk, "gtk_clipboard_get"}, {gtk, "gtk_clipboard_set_with_data"}, {gtk, "gtk_clipboard_store"},
		{gtk, "gtk_clipboard_set_can_store"}, {gtk, "gtk_selection_data_set"}, {gtk, "gtk_selection_data_set_text"}} {
		if !sym(s.lib, s.name) {
			logf("clipboard: %s is missing", s.name)
			return
		}
	}
	r := purego.RegisterLibFunc
	r(&gdk_atom_intern, gdk, "gdk_atom_intern")
	r(&gtk_clipboard_get, gtk, "gtk_clipboard_get")
	r(&gtk_clipboard_set_with_data, gtk, "gtk_clipboard_set_with_data")
	r(&gtk_clipboard_store, gtk, "gtk_clipboard_store")
	r(&gtk_clipboard_set_can_store, gtk, "gtk_clipboard_set_can_store")
	r(&gtk_selection_data_set, gtk, "gtk_selection_data_set")
	r(&gtk_selection_data_set_text, gtk, "gtk_selection_data_set_text")
	/* for reading it back (the test) */
	if sym(gtk, "gtk_clipboard_wait_for_contents") {
		r(&gtk_clipboard_wait_for_text, gtk, "gtk_clipboard_wait_for_text")
		r(&gtk_clipboard_wait_for_conts, gtk, "gtk_clipboard_wait_for_contents")
		r(&gtk_selection_data_get_data, gtk, "gtk_selection_data_get_data")
		r(&gtk_selection_data_get_length, gtk, "gtk_selection_data_get_length")
		r(&gtk_selection_data_free, gtk, "gtk_selection_data_free")
	}
	clipGetCB = purego.NewCallback(func(cb, sd, info, data uintptr) uintptr {
		/* a guint: only its low 32 bits are set */
		switch info & 0xffffffff {
		case clipHTMLInfo:
			if len(clipHTML) > 0 {
				gtk_selection_data_set(sd, clipHTMLAtom, 8, uintptr(unsafe.Pointer(&clipHTML[0])), int32(len(clipHTML)))
			}
		case clipTextInfo:
			if len(clipText) > 0 {
				gtk_selection_data_set_text(sd, uintptr(unsafe.Pointer(&clipText[0])), int32(len(clipText)))
			}
		}
		return 0
	})
	clipClearCB = purego.NewCallback(func(cb, data uintptr) uintptr { return 0 })
	clipOK = true
}

/* clipSet (on the GTK thread): the HTML and the plain text on the clipboard, true when GTK took them */
func clipSet(html, text string) bool {
	if !clipOK || html == "" {
		return false
	}
	clipHTML = []byte(html)
	clipText = []byte(text)
	clipHTMLAtom = gdk_atom_intern("text/html", false)
	clipNames = nil
	clipTargets = nil
	add := func(name string, info uint32) {
		b := cstr(name)
		clipNames = append(clipNames, b)
		clipTargets = append(clipTargets, targetEntry{uintptr(unsafe.Pointer(&b[0])), 0, info})
	}
	add("text/html", clipHTMLInfo)
	if text != "" {
		for _, t := range []string{"UTF8_STRING", "text/plain;charset=utf-8", "text/plain", "STRING", "TEXT", "COMPOUND_TEXT"} {
			add(t, clipTextInfo)
		}
	}
	cb := gtk_clipboard_get(gdk_atom_intern("CLIPBOARD", false))
	if cb == 0 {
		return false
	}
	ok := gtk_clipboard_set_with_data(cb, uintptr(unsafe.Pointer(&clipTargets[0])), uint32(len(clipTargets)), clipGetCB, clipClearCB, 0)
	if ok {
		/* a clipboard manager may keep it after the app is closed */
		gtk_clipboard_set_can_store(cb, 0, 0)
	}
	return ok
}
