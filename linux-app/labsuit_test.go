package main

// LabSuit: requests go to LabSuit only; the sign-in listens on 127.0.0.1 and answers with what comes to /callback.

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLabsuitPostOnlyLabsuit(t *testing.T) {
	for _, u := range []string{"https://example.com/mcp", "http://www.app.labsuit.com/mcp", "https://www.app.labsuit.com.evil.org/mcp",
		"https://user@www.app.labsuit.com/mcp", "https://www.app.labsuit.com@evil.org/mcp", "file:///etc/passwd", ""} {
		if _, err := labsuitPost(u, "", "", "", "{}"); err == nil {
			t.Errorf("%q was asked", u)
		}
	}
}

/* only what Reactio Draw sends: registration, the token, and of the tools those that read */
func TestLabsuitAllowed(t *testing.T) {
	ok := [][2]string{
		{"oauth/register", `{"client_name":"Reactio Draw"}`},
		{"oauth/token", "grant_type=refresh_token"},
		{"mcp", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`},
		{"mcp", `{"jsonrpc":"2.0","method":"notifications/initialized"}`},
		{"mcp", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_inventory","arguments":{"lab_id":"1"}}}`},
		{"mcp", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_commercial_products","arguments":{}}}`},
		{"mcp", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_my_labs","arguments":{}}}`},
	}
	for _, c := range ok {
		if err := labsuitAllowed(c[0], c[1]); err != nil {
			t.Errorf("%s %s refused: %v", c[0], c[1], err)
		}
	}
	bad := [][2]string{
		{"mcp", `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"complete_checkout","arguments":{}}}`},
		{"mcp", `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"update_inventory_item","arguments":{}}}`},
		{"mcp", `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"archive_inventory_item"}}`},
		{"mcp", `[{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"search_inventory"}},{"method":"tools/call","params":{"name":"add_to_cart"}}]`},
		{"mcp", `{"jsonrpc":"2.0","id":9,"method":"resources/read"}`},
		{"mcp", "not json"},
		{"mcp?x=1", `{"method":"initialize"}`},
		{"api/v1/orders", "{}"},
		{"oauth/authorize", ""},
	}
	for _, c := range bad {
		if err := labsuitAllowed(c[0], c[1]); err == nil {
			t.Errorf("%s %s let through", c[0], c[1])
		}
	}
	if _, err := labsuitPost(labsuitBase+"mcp", "", "", "", `{"method":"tools/call","params":{"name":"create_checkout"}}`); err == nil {
		t.Error("a tool that buys was sent")
	}
}

/* a redirect is not followed: the answer is that of LabSuit's address itself */
func TestLabsuitNoRedirect(t *testing.T) {
	away := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("elsewhere")) }))
	defer away.Close()
	here := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, away.URL, http.StatusTemporaryRedirect) }))
	defer here.Close()
	res, err := labsuitClient.Post(here.URL, "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("followed: %d", res.StatusCode)
	}
}

func TestLabsuitAuth(t *testing.T) {
	bin := t.TempDir()
	/* a stand-in for xdg-open: opens nothing */
	os.WriteFile(filepath.Join(bin, "xdg-open"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := labsuitAuth("https://evil.org/oauth/authorize?x=1", 51987); err == nil {
		t.Fatal("another site's page was opened")
	}
	if _, err := labsuitAuth("https://www.app.labsuit.com/oauth/authorize?x=1", 80); err == nil {
		t.Fatal("a system port was taken")
	}
	go func() {
		for i := 0; i < 100; i++ {
			time.Sleep(30 * time.Millisecond)
			/* a request that is not LabSuit's answer (no state, or not GET) does not end the wait */
			r, err := http.Get("http://127.0.0.1:51987/callback")
			if err != nil {
				continue
			}
			r.Body.Close()
			if r.StatusCode != http.StatusNotFound {
				t.Errorf("an empty callback was taken: %d", r.StatusCode)
			}
			if r, err := http.Post("http://127.0.0.1:51987/callback?code=X&state=X", "text/plain", nil); err == nil {
				r.Body.Close()
			}
			if r, err := http.Get("http://127.0.0.1:51987/callback?code=C1&state=S1"); err == nil {
				r.Body.Close()
				return
			}
		}
	}()
	ans, err := labsuitAuth("https://www.app.labsuit.com/oauth/authorize?client_id=x", 51987)
	if err != nil || ans["code"] != "C1" || ans["state"] != "S1" {
		t.Fatalf("sign-in: %v %v", ans, err)
	}
	/* the port is free again */
	if _, err := http.Get("http://127.0.0.1:51987/callback"); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("still listening: %v", err)
	}
	/* cancel ends the wait */
	done := make(chan error, 1)
	go func() { _, err := labsuitAuth("https://www.app.labsuit.com/oauth/authorize?client_id=x", 51987); done <- err }()
	time.Sleep(200 * time.Millisecond)
	labsuitAuthCancel()
	select {
	case err := <-done:
		if err == nil || err.Error() != "cancelled" {
			t.Fatalf("cancel: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel did not end the wait")
	}
}
