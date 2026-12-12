// Package splunktest provides a fake Splunk instance for tests: enough of the
// management REST API and of Splunk Web for the splunk client to talk to.
package splunktest

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunk"
)

const (
	// Username and Password are the only account the fake accepts.
	Username = "admin"
	Password = "s3cret"

	cval    = "4242"
	formKey = "1234567890"
	state   = "c3RhdGU="
	session = "splunkd_session"
)

// Server is a fake Splunk instance serving the REST API and Splunk Web from
// one HTTPS port.
type Server struct {
	*httptest.Server

	mu          sync.Mutex
	apps        map[string]bool
	bumpVersion int
	requests    []string
}

// NewServer starts a fake Splunk with the given apps installed. It is shut
// down when the test ends.
func NewServer(t testing.TB, apps ...string) *Server {
	t.Helper()
	s := &Server{apps: map[string]bool{}, bumpVersion: 1}
	for _, app := range apps {
		s.apps[app] = true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /services/server/info", s.rest(s.serverInfo))
	mux.HandleFunc("POST /services/server/control/{action}", s.rest(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"entry": []any{}})
	}))
	mux.HandleFunc("GET /services/apps/local", s.rest(s.listApps))
	mux.HandleFunc("POST /services/apps/local", s.rest(s.createApp))
	mux.HandleFunc("GET /services/apps/local/{name}", s.rest(s.getApp))
	mux.HandleFunc("DELETE /services/apps/local/{name}", s.rest(s.deleteApp))

	mux.HandleFunc("GET /en-GB/account/login", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<script>window.$C = {"cval":%s,"locale":"en-GB"}</script>`, cval)
	})
	mux.HandleFunc("POST /en-GB/account/login", s.login)
	mux.HandleFunc("GET /en-GB/splunkd/__raw/services/messages", s.web(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"entry": []any{
			map[string]any{"name": "restart_required", "content": map[string]any{"severity": "warn", "message": "Splunk must be restarted"}},
		}})
	}))
	mux.HandleFunc("GET /en-GB/_bump", s.web(formPage))
	mux.HandleFunc("POST /en-GB/_bump", s.web(s.bump))
	mux.HandleFunc("GET /en-GB/debug/refresh", s.web(formPage))
	mux.HandleFunc("POST /en-GB/debug/refresh", s.web(s.refresh))
	mux.HandleFunc("GET /en-GB/manager/appinstall/_upload", s.web(formPage))
	mux.HandleFunc("POST /en-GB/manager/appinstall/_upload", s.web(s.upload))

	s.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.Method+" "+r.URL.Path)
		s.mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

// Options returns client options for this server and its account.
func (s *Server) Options() splunk.Options {
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(s.URL, "https://"))
	return splunk.Options{
		Host: host, AdminPort: port, WebPort: port, WebProtocol: "https",
		Username: Username, Password: Password,
	}
}

// Apps returns the names of the installed apps, sorted.
func (s *Server) Apps() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.apps))
}

// Requests returns every request received, as "METHOD /path".
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// rest guards a management API handler with basic authentication.
func (s *Server) rest(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		if user != Username || pass != Password {
			restError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		if r.URL.Query().Get("output_mode") != "json" {
			restError(w, http.StatusBadRequest, "the fake only speaks output_mode=json")
			return
		}
		next(w, r)
	}
}

// web guards a Splunk Web handler with the session cookie set by login.
func (s *Server) web(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie(session); err != nil || cookie.Value != "open" {
			http.Error(w, "not logged in", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost && r.FormValue("splunk_form_key") != formKey {
			http.Error(w, "Splunk cannot authenticate the request. CSRF validation failed.", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("username") != Username || r.FormValue("password") != Password || r.FormValue("cval") != cval {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"message": "Login failed", "status": 1})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: session, Value: "open", Path: "/"})
	writeJSON(w, http.StatusOK, map[string]any{"status": 0})
}

func (s *Server) serverInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"entry": []any{map[string]any{
		"name":    "server-info",
		"content": map[string]any{"version": "9.3.0", "server_roles": []string{"indexer", "kv_store"}},
	}}})
}

// listApps pages like Splunk: 30 entries unless count says otherwise, and
// all of them for a count of 0.
func (s *Server) listApps(w http.ResponseWriter, r *http.Request) {
	count := 30
	if n, err := strconv.Atoi(r.URL.Query().Get("count")); err == nil {
		count = n
	}
	entries := []any{}
	for _, name := range s.Apps() {
		if count > 0 && len(entries) == count {
			break
		}
		entries = append(entries, appEntry(name))
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry": entries})
}

func (s *Server) createApp(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	s.mu.Lock()
	exists := s.apps[name]
	s.apps[name] = true
	s.mu.Unlock()
	if exists {
		restError(w, http.StatusConflict, "An object with name="+name+" already exists")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"entry": []any{appEntry(name)}})
}

func (s *Server) getApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !slices.Contains(s.Apps(), name) {
		restError(w, http.StatusNotFound, "Could not find object id="+name)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry": []any{appEntry(name)}})
}

func (s *Server) deleteApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	s.mu.Lock()
	exists := s.apps[name]
	delete(s.apps, name)
	s.mu.Unlock()
	if !exists {
		restError(w, http.StatusNotFound, "Application does not exist: "+name)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry": []any{}})
}

func (s *Server) bump(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	s.bumpVersion++
	version := s.bumpVersion
	s.mu.Unlock()
	fmt.Fprintf(w, "<html><body>Current version: %d</body></html>", version)
}

func (s *Server) refresh(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, "Entity refresh control page\n===========================\nRefreshing admin/conf-times OK\n")
}

// upload installs the app named after the uploaded file, refusing packages
// whose content is "corrupt" and duplicates sent without force=1.
func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("appfile")
	if err != nil || r.FormValue("state") != state {
		http.Error(w, "malformed upload", http.StatusBadRequest)
		return
	}
	content, _ := io.ReadAll(file)
	name, _, _ := strings.Cut(header.Filename, ".")

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case string(content) == "corrupt":
		uploadPage(w, "There was an error processing the upload.Error during app install: failed to extract app")
	case s.apps[name] && r.FormValue("force") != "1":
		uploadPage(w, "App with this name already exists. Select upgrade app to overwrite the existing app.")
	default:
		s.apps[name] = true
		uploadPage(w, "")
	}
}

func formPage(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintf(w, `<form method="post"><input type="hidden" name="splunk_form_key" value="%s" />`+
		`<input type="hidden" name="state" value="%s" /></form>`, formKey, state)
}

func uploadPage(w http.ResponseWriter, problem string) {
	if problem != "" {
		fmt.Fprintf(w, `<div class="Message"><ul><li class="error">%s</li></ul></div>`, problem)
	}
	formPage(w, nil)
}

func appEntry(name string) map[string]any {
	return map[string]any{"name": name, "content": map[string]any{"label": name, "version": "1.0.0"}}
}

func restError(w http.ResponseWriter, status int, text string) {
	writeJSON(w, status, map[string]any{"messages": []any{map[string]any{"type": "ERROR", "text": text}}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
