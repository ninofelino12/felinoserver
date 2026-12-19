package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
)

var sessionNameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

// allowedRunCmds are the only commands that may be launched via the ?run= param.
var allowedRunCmds = map[string]bool{"freebuff": true, "gemini": true}

func terminalHandler(cfg Config) http.HandlerFunc {
	target, _ := url.Parse("http://127.0.0.1:" + cfg.TTYDPort)
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = "http"
		req.URL.Host = target.Host
		req.Host = target.Host
		if !strings.HasPrefix(req.URL.Path, "/terminal") {
			req.URL.Path = "/terminal" + req.URL.Path
		}
	}

	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		isWS := strings.HasPrefix(path, "/terminal/ws")

		session := r.URL.Query().Get("session")
		if session == "" {
			session = r.URL.Query().Get("arg")
		}
		if session == "" {
			session = "main"
		}
		if !sessionNameRe.MatchString(session) {
			http.Error(w, "invalid session name", http.StatusBadRequest)
			return
		}

		// Optional run command (allowlist only).
		runCmd := r.URL.Query().Get("run")
		if runCmd != "" && !allowedRunCmds[runCmd] {
			http.Error(w, "invalid run command", http.StatusBadRequest)
			return
		}

		// Build the arg list ttyd will append to `tmux new-session -A -s`.
		args := []string{session}
		if runCmd != "" {
			args = append(args, runCmd)
		}

		// Redirect browser page requests so the address bar carries the args,
		// which ttyd's client appends to the websocket URL.
		if !isWS && (path == "/terminal" || path == "/terminal/") {
			q := r.URL.Query()
			if q.Get("arg") != session || (runCmd != "" && q.Get("arg") != runCmd) {
				// check properly: need both args present
				needRedirect := false
				existing := q["arg"]
				if len(existing) != len(args) {
					needRedirect = true
				} else {
					for i, a := range args {
						if existing[i] != a {
							needRedirect = true
							break
						}
					}
				}
				if needRedirect {
					qq := url.Values{}
					for _, a := range args {
						qq.Add("arg", a)
					}
					http.Redirect(w, r, "/terminal/?"+qq.Encode(), http.StatusFound)
					return
				}
			}
		}

		// Ensure proxied request carries args for ttyd url-arg (ws + page).
		if isWS || path == "/terminal/" || path == "/terminal" {
			q := url.Values{}
			for _, a := range args {
				q.Add("arg", a)
			}
			r.URL.RawQuery = q.Encode()
		}

		if path == "/terminal" {
			r.URL.Path = "/terminal/"
		}

		log.Printf("terminal proxy session=%s path=%s ws=%v", session, r.URL.Path, isWS)
		proxy.ServeHTTP(w, r)
	}
}
