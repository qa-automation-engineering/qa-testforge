package webui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/qa-automation-engineering/qa-testforge/internal/forge"
)

//go:embed static/*
var assets embed.FS

type session struct {
	mu       sync.Mutex
	token    string
	document forge.Document
	plan     forge.Plan
	loaded   bool
}

func (s *session) set(d forge.Document, opt forge.PlanOptions) forge.Plan {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.document = d
	s.plan = forge.CreatePlan(d, opt)
	s.loaded = true
	return s.plan
}
func (s *session) snapshot() (forge.Plan, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.plan, s.loaded
}
func jsonReply(w http.ResponseWriter, code int, x any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(x)
}
func apiError(w http.ResponseWriter, status int, msg string) {
	jsonReply(w, status, map[string]any{"error": msg})
}

const sample = `{
 "openapi":"3.1.0","info":{"title":"QA TestForge sample","version":"1.0"},
 "paths":{
   "/health":{"get":{"operationId":"getHealth","responses":{"200":{"description":"OK","content":{"application/json":{"schema":{"type":"object","required":["status"],"properties":{"status":{"type":"string"}}}}}}}}},
   "/accounts/{accountId}":{"get":{"operationId":"getAccount","parameters":[{"in":"path","name":"accountId","required":true,"schema":{"type":"string"},"example":"test-001"}],"responses":{"200":{"description":"Account","content":{"application/json":{"schema":{"type":"object","required":["accountId","balance"],"properties":{"accountId":{"type":"string"},"balance":{"type":"number"}}}}}}}}},
   "/transfers":{"post":{"operationId":"createTransfer","requestBody":{"required":true,"content":{"application/json":{"example":{"amount":125,"currency":"RUB"}}}},"responses":{"201":{"description":"Created"}}}}
 }
}`

func Serve(addr string) error {
	host, port, e := net.SplitHostPort(addr)
	if e != nil {
		return e
	}
	if host != "127.0.0.1" && host != "::1" {
		return fmt.Errorf("UI binds loopback only; got %q", host)
	}
	if port == "" {
		return fmt.Errorf("missing local TCP port")
	}
	listener, e := net.Listen("tcp", addr)
	if e != nil {
		return e
	}
	defer listener.Close()
	random := make([]byte, 24)
	if _, e = rand.Read(random); e != nil {
		return e
	}
	sess := &session{token: base64.RawURLEncoding.EncodeToString(random)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		b, err := assets.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "UI unavailable", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(strings.ReplaceAll(string(b), "__SESSION_TOKEN__", sess.token)))
	})
	mux.HandleFunc("POST /api/demo", func(w http.ResponseWriter, r *http.Request) {
		d, e := forge.ParseDocument([]byte(sample), "built-in-synthetic-demo.json")
		if e != nil {
			apiError(w, 500, e.Error())
			return
		}
		jsonReply(w, 200, sess.set(d, forge.PlanOptions{Values: map[string]string{"path.accountId": "test-001"}}))
	})
	mux.HandleFunc("POST /api/import", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
		if e := r.ParseMultipartForm(5 << 20); e != nil {
			apiError(w, 400, "file too large or invalid multipart: "+e.Error())
			return
		}
		f, h, e := r.FormFile("file")
		if e != nil {
			apiError(w, 400, "select an OpenAPI or Postman file")
			return
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, (4<<20)+1))
		if e != nil || len(b) > 4<<20 {
			apiError(w, 413, "input exceeds 4 MiB limit")
			return
		}
		d, e := forge.ParseDocument(b, filepath.Base(h.Filename))
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		jsonReply(w, 200, sess.set(d, forge.PlanOptions{}))
	})
	mux.HandleFunc("POST /api/options", func(w http.ResponseWriter, r *http.Request) {
		var opt forge.PlanOptions
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&opt); e != nil {
			apiError(w, 400, "invalid JSON plan options")
			return
		}
		sess.mu.Lock()
		if !sess.loaded {
			sess.mu.Unlock()
			apiError(w, 409, "import a document first")
			return
		}
		p := forge.CreatePlan(sess.document, opt)
		sess.plan = p
		sess.mu.Unlock()
		jsonReply(w, 200, p)
	})
	mux.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		var opt forge.GenerationOptions
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&opt); e != nil {
			apiError(w, 400, e.Error())
			return
		}
		p, loaded := sess.snapshot()
		if !loaded {
			apiError(w, 409, "import a document first")
			return
		}
		files, man, e := forge.GenerateArtifacts(p, opt)
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		for path, b := range files {
			if strings.HasSuffix(path, ".java") {
				jsonReply(w, 200, map[string]any{"source": string(b), "path": path, "manifest": man})
				return
			}
		}
		apiError(w, 500, "Java source missing")
	})
	mux.HandleFunc("POST /api/export", func(w http.ResponseWriter, r *http.Request) {
		var opt forge.GenerationOptions
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&opt); e != nil {
			apiError(w, 400, e.Error())
			return
		}
		p, loaded := sess.snapshot()
		if !loaded {
			apiError(w, 409, "import a document first")
			return
		}
		files, _, e := forge.GenerateArtifacts(p, opt)
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		z, e := forge.ZipFiles(files)
		if e != nil {
			apiError(w, 500, e.Error())
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="qa-testforge-generated.zip"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(z)
	})
	// Business journeys are manually approved recipes. Preview/export do not execute
	// network, SQL or scripts. Running mutating journeys is CLI-only with opt-in flags.
	type journeyWebRequest struct {
		Content   string `json:"content"`
		Framework string `json:"framework"`
		Package   string `json:"package"`
	}
	journeyRequest := func(w http.ResponseWriter, r *http.Request) (forge.Journey, forge.GenerationOptions, bool) {
		var req journeyWebRequest
		raw, e := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1024))
		if e != nil || len(raw) > 1<<20 {
			apiError(w, 413, "journey JSON payload exceeds 1 MiB")
			return forge.Journey{}, forge.GenerationOptions{}, false
		}
		if e := json.Unmarshal(raw, &req); e != nil {
			apiError(w, 400, "invalid journey payload")
			return forge.Journey{}, forge.GenerationOptions{}, false
		}
		j, e := forge.ParseJourneyBytes([]byte(req.Content))
		if e != nil {
			apiError(w, 422, e.Error())
			return forge.Journey{}, forge.GenerationOptions{}, false
		}
		return j, forge.GenerationOptions{Framework: req.Framework, Package: req.Package}, true
	}
	mux.HandleFunc("POST /api/journey/validate", func(w http.ResponseWriter, r *http.Request) {
		j, _, ok := journeyRequest(w, r)
		if !ok {
			return
		}
		jsonReply(w, 200, map[string]any{"name": j.Name, "approved_by": j.ApprovedBy, "steps": len(j.Steps), "cleanup": len(j.Cleanup), "mutations": j.HasMutations(), "db_writes": j.HasDBWrites(), "sql": j.HasSQL(), "source_sha256": j.SourceSHA256, "phase": "PLANNED"})
	})
	mux.HandleFunc("POST /api/journey/preview", func(w http.ResponseWriter, r *http.Request) {
		j, opt, ok := journeyRequest(w, r)
		if !ok {
			return
		}
		files, man, e := forge.GenerateJourneyArtifacts(j, opt)
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		for path, body := range files {
			if strings.HasSuffix(path, ".java") {
				jsonReply(w, 200, map[string]any{"source": string(body), "path": path, "manifest": man})
				return
			}
		}
		apiError(w, 500, "generated Java missing")
	})
	mux.HandleFunc("POST /api/journey/export", func(w http.ResponseWriter, r *http.Request) {
		j, opt, ok := journeyRequest(w, r)
		if !ok {
			return
		}
		files, _, e := forge.GenerateJourneyArtifacts(j, opt)
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		blob, e := forge.ZipFiles(files)
		if e != nil {
			apiError(w, 500, e.Error())
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="qa-testforge-business-journey.zip"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(blob)
	})
	mux.HandleFunc("GET /demo-journey.json", func(w http.ResponseWriter, r *http.Request) {
		b, e := assets.ReadFile("static/demo-journey.json")
		if e != nil {
			apiError(w, 500, "local demo unavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("POST /api/build", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Framework string `json:"framework"`
			Maven     string `json:"maven"`
		}
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); e != nil {
			apiError(w, 400, e.Error())
			return
		}
		p, loaded := sess.snapshot()
		if !loaded {
			apiError(w, 409, "import a document first")
			return
		}
		files, _, e := forge.GenerateArtifacts(p, forge.GenerationOptions{Framework: req.Framework})
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		dir, e := os.MkdirTemp("", "qa-testforge-build-")
		if e != nil {
			apiError(w, 500, e.Error())
			return
		}
		defer os.RemoveAll(dir)
		stage := filepath.Join(dir, "generated")
		if e = forge.StageFiles(stage, files); e != nil {
			apiError(w, 500, e.Error())
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		result, e := forge.Maven(ctx, stage, req.Maven, "build", "")
		if e != nil {
			jsonReply(w, 422, map[string]any{"error": e.Error(), "result": result})
			return
		}
		jsonReply(w, 200, map[string]any{"result": result})
	})
	mux.HandleFunc("POST /api/run", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Framework string `json:"framework"`
			Maven     string `json:"maven"`
			Target    string `json:"target"`
			Confirm   bool   `json:"confirm"`
		}
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); e != nil {
			apiError(w, 400, e.Error())
			return
		}
		if !req.Confirm {
			apiError(w, 403, "explicit target confirmation required")
			return
		}
		if e := forge.ApproveTarget(req.Target, nil); e != nil {
			apiError(w, 403, e.Error())
			return
		}
		p, loaded := sess.snapshot()
		if !loaded {
			apiError(w, 409, "import a document first")
			return
		}
		files, _, e := forge.GenerateArtifacts(p, forge.GenerationOptions{Framework: req.Framework})
		if e != nil {
			apiError(w, 422, e.Error())
			return
		}
		dir, e := os.MkdirTemp("", "qa-testforge-run-")
		if e != nil {
			apiError(w, 500, e.Error())
			return
		}
		defer os.RemoveAll(dir)
		stage := filepath.Join(dir, "generated")
		if e = forge.StageFiles(stage, files); e != nil {
			apiError(w, 500, e.Error())
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		result, e := forge.Maven(ctx, stage, req.Maven, "run", req.Target)
		if e != nil {
			jsonReply(w, 422, map[string]any{"error": e.Error(), "result": result})
			return
		}
		jsonReply(w, 200, map[string]any{"result": result})
	})

	// Localhost is not an authentication boundary: same-origin CSRF token plus
	// Origin and Fetch Metadata checks guard state-mutating API endpoints.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Reject DNS rebinding: a hostile hostname resolving to loopback must never expose the session token.
		if r.Host != listener.Addr().String() {
			apiError(w, http.StatusForbidden, "Host does not match local listener")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
		if r.Method == "POST" {
			if r.Header.Get("X-TestForge-Token") != sess.token {
				apiError(w, 403, "invalid local session token")
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
				apiError(w, 403, "cross-origin request blocked")
				return
			}
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				apiError(w, 403, "cross-site request blocked")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 5 * time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 1 << 16}
	fmt.Printf("QA TestForge UI: http://%s/\n", listener.Addr().String())
	return server.Serve(listener)
}
