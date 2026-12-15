package main

// LabSuit (the lab's inventory, www.app.labsuit.com): the page signs in and asks for the inventory through these two
// calls; everything else (registering the app, the token, the MCP messages, the copy of the inventory) is on the page.
//
//   lsPost: one HTTPS POST to LabSuit and its answer. Only to https://www.app.labsuit.com/, never elsewhere, and only
//           what Reactio Draw asks there: registering the app, the token, and of LabSuit's tools only those that read
//           (the labs, the inventory, the shop), so that nothing on the page can buy, order or change the inventory with
//           the sign-in. A redirect is not followed.
//   lsAuth: sign-in. The app listens on 127.0.0.1:<port> (this computer only), opens LabSuit's sign-in page in the
//           computer's browser and answers with what LabSuit sends back to http://127.0.0.1:<port>/callback (the code
//           and the state the page checks). Waits up to 5 minutes; a new sign-in ends the one before.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const labsuitBase = "https://www.app.labsuit.com/"

var labsuitClient = &http.Client{
	Timeout: 90 * time.Second,
	/* the answer of the address asked, never one it sends on to */
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

/* the tools of LabSuit's MCP the page may call: they only read */
var labsuitTools = map[string]bool{"list_my_labs": true, "search_inventory": true, "search_commercial_products": true}

/* labsuitAllowed: what the page may send where (the path after the base) */
func labsuitAllowed(path, body string) error {
	switch path {
	case "oauth/register", "oauth/token":
		return nil
	case "mcp":
		var m struct {
			Method string `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		if json.Unmarshal([]byte(body), &m) != nil {
			return errors.New("not a message Reactio Draw sends to LabSuit")
		}
		switch m.Method {
		case "initialize", "notifications/initialized":
			return nil
		case "tools/call":
			if labsuitTools[m.Params.Name] {
				return nil
			}
			return errors.New("Reactio Draw does not use LabSuit's " + m.Params.Name)
		}
		return errors.New("not a message Reactio Draw sends to LabSuit")
	}
	return errors.New("not an address Reactio Draw asks at LabSuit")
}

/* lsPost: the status, the MCP session id LabSuit gives and the body (up to 32 MB) */
func labsuitPost(u, ctype, auth, session, body string) (map[string]interface{}, error) {
	pu, err := url.Parse(u)
	if err != nil || !strings.HasPrefix(u, labsuitBase) || pu.Scheme != "https" || pu.Host != "www.app.labsuit.com" || pu.User != nil {
		return nil, errors.New("only LabSuit (" + labsuitBase + ") can be asked")
	}
	if err := labsuitAllowed(strings.TrimPrefix(u, labsuitBase), body); err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", u, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if ctype == "" {
		ctype = "application/json"
	}
	req.Header.Set("Content-Type", ctype)
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "ReactioDraw")
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	res, err := labsuitClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"ok": true, "status": res.StatusCode, "session": res.Header.Get("Mcp-Session-Id"), "body": string(b)}, nil
}

var labsuitAuthNow struct {
	sync.Mutex
	stop context.CancelFunc
}

/* lsAuth: the query LabSuit sent back to the callback (code, state, or error) */
func labsuitAuth(authURL string, port int) (map[string]interface{}, error) {
	pu, err := url.Parse(authURL)
	if err != nil || !strings.HasPrefix(authURL, labsuitBase+"oauth/authorize?") || pu.Host != "www.app.labsuit.com" {
		return nil, errors.New("not LabSuit's sign-in page")
	}
	if port < 1024 || port > 65535 {
		return nil, errors.New("bad port")
	}
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Minute)
	labsuitAuthNow.Lock()
	if labsuitAuthNow.stop != nil {
		labsuitAuthNow.stop()
	}
	labsuitAuthNow.stop = stop
	labsuitAuthNow.Unlock()
	defer stop()

	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		// the one before may still be closing
		time.Sleep(300 * time.Millisecond)
		if ln, err = net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port)); err != nil {
			return nil, errors.New("port " + strconv.Itoa(port) + " on this computer is taken by another program")
		}
	}
	got := make(chan url.Values, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		/* only LabSuit's answer ends the wait: one with the state, or an error */
		if r.Method != http.MethodGet || (q.Get("state") == "" && q.Get("error") == "") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		msg := "Signed in to LabSuit. You can close this tab and go back to Reactio Draw."
		if q.Get("error") != "" {
			msg = "LabSuit did not sign you in. Go back to Reactio Draw and try again."
		}
		io.WriteString(w, "<!doctype html><meta charset=utf-8><title>Reactio Draw</title><body style=\"font:16px system-ui,sans-serif;margin:40px\"><h2>Reactio Draw</h2><p>"+msg+"</p>")
		select {
		case got <- q:
		default:
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		srv.Shutdown(c)
		cancel()
	}()
	if !openLink(authURL) {
		return nil, errors.New("the browser could not be opened")
	}
	select {
	case q := <-got:
		out := map[string]interface{}{"ok": true}
		for _, k := range []string{"code", "state", "error", "error_description"} {
			out[k] = q.Get(k)
		}
		return out, nil
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, errors.New("no sign-in within 5 minutes")
		}
		return nil, errors.New("cancelled")
	}
}

/* lsAuthCancel: the page gave up waiting (Cancel) */
func labsuitAuthCancel() {
	labsuitAuthNow.Lock()
	if labsuitAuthNow.stop != nil {
		labsuitAuthNow.stop()
	}
	labsuitAuthNow.Unlock()
}
