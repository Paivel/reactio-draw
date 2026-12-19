package main

// The Excel file of the lab's inventory, watched: the page asks whether the file it was taken from changed (its time) and
// gets it again when it did. Only a file the user chose in the app's Open panel (allowPath), and only an .xlsx.

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
)

func fileIf(path string, mtime float64, stat bool) map[string]interface{} {
	if path == "" || strings.ToLower(filepath.Ext(path)) != ".xlsx" || !pathAllowed(path) {
		return map[string]interface{}{"ok": false, "err": "not a file chosen here"}
	}
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return map[string]interface{}{"ok": false, "gone": true}
	}
	mt := float64(fi.ModTime().UnixMilli())
	if stat || mt == mtime {
		return map[string]interface{}{"ok": true, "same": mt == mtime, "mtime": mt}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		// being written (OneDrive, Excel saving it): asked again at the next search
		return map[string]interface{}{"ok": false, "busy": true}
	}
	return map[string]interface{}{"ok": true, "mtime": mt, "name": filepath.Base(path), "b64": base64.StdEncoding.EncodeToString(b)}
}
