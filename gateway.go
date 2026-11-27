package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

const upstream = "https://levacloud.cc/sub2api"
const address = "127.0.0.1:3426"
const baseURL = "http://" + address

//go:embed web design/prototype.css design/settings.css design/preferences.js design/settings.js design/icons/*.svg
var assets embed.FS

type service struct {
	importPath  string
	store       *store
	admin       string
	target      *url.URL
	client      *http.Client
	host        string
	openDesktop func() error
}

func fixedClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func jsonOut(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
func problem(w http.ResponseWriter, status int, kind, message string) {
	jsonOut(w, status, map[string]any{"type": "error", "error": map[string]string{"type": kind, "message": message}})
}
func matches(a, b string) bool {
	return b != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
func (s *service) handler() http.Handler {
	m := http.NewServeMux()
	web, _ := fs.Sub(assets, "web")
	files := http.FileServer(http.FS(web))
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		files.ServeHTTP(w, r)
	})
	shared, _ := fs.Sub(assets, "design")
	m.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServer(http.FS(shared))))
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, map[string]string{"name": "Pigeon", "status": "ok", "version": version})
	})
	for _, pattern := range []string{"GET /v1/models", "POST /v1/messages", "POST /v1/messages/count_tokens", "GET /v1/usage"} {
		m.HandleFunc(pattern, s.relay)
	}
	m.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		problem(w, 404, "not_found_error", "不支持的网关接口")
	})
	m.HandleFunc("/console/", s.console)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		if r.Host != s.host {
			problem(w, 403, "permission_error", "仅支持本机访问")
			return
		}
		m.ServeHTTP(w, r)
	})
}
func (s *service) relay(w http.ResponseWriter, r *http.Request) {
	s.store.mu.RLock()
	c, generation := s.store.value, s.store.generation
	s.store.mu.RUnlock()
	id, ok := identify(r, c.Token)
	if !ok {
		problem(w, 401, "authentication_error", "需要本机客户端凭据")
		return
	}
	if c.Key == "" {
		problem(w, 503, "api_error", "请先在 Pigeon 中绑定 Key")
		return
	}
	start := time.Now()
	model := ""
	if r.Method == "POST" && id != "" {
		model = s.store.effectiveModel(id)
		if err := applyModel(r, model); err != nil {
			problem(w, 400, "invalid_request_error", err.Error())
			return
		}
	}
	proxy := httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(s.target)
			p.Out.Host = s.target.Host
			p.Out.Header = make(http.Header)
			for _, name := range []string{"Content-Type", "Content-Encoding", "Accept", "User-Agent", "Anthropic-Version", "Anthropic-Beta", "X-App", "X-Stainless-Lang", "X-Stainless-Package-Version", "X-Stainless-OS", "X-Stainless-Arch", "X-Stainless-Runtime", "X-Stainless-Runtime-Version", "X-Claude-Code-Session-Id"} {
				for _, v := range p.In.Header.Values(name) {
					p.Out.Header.Add(name, v)
				}
			}
			if p.Out.Header.Get("Anthropic-Version") == "" {
				p.Out.Header.Set("Anthropic-Version", "2023-06-01")
			}
			p.Out.Header.Set("X-Api-Key", c.Key)
		},
		FlushInterval: -1,
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del("Set-Cookie")
			if resp.StatusCode >= 300 && resp.StatusCode < 400 {
				resp.Body.Close()
				resp.Header = make(http.Header)
				resp.Header.Set("Content-Type", "application/json")
				resp.StatusCode = 502
				resp.Body = io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"api_error","message":"Unexpected provider redirect"}}`))
				resp.ContentLength = -1
			}
			if id != "" && r.URL.Path == "/v1/messages" {
				s.store.observe(resp, id, model, generation, start)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if id != "" && r.URL.Path == "/v1/messages" {
				s.store.remember(id, generation, requestRecord{Started: start, Status: 502, Requested: model, Duration: time.Since(start).Milliseconds()})
			}
			problem(w, 502, "api_error", "无法连接 Levacloud")
		},
		Transport: s.client.Transport,
	}
	proxy.ServeHTTP(w, r)
}

func (s *service) console(w http.ResponseWriter, r *http.Request) {
	if !matches(r.Header.Get("Authorization"), "Bearer "+s.admin) || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+s.host) {
		problem(w, 403, "permission_error", "请从 Pigeon 应用打开面板")
		return
	}
	c := s.store.snapshot()
	switch r.Method + " " + r.URL.Path {
	case "GET /console/state":
		_, err := os.Stat(s.importPath)
		s.store.mu.RLock()
		c = s.store.value
		suffix := ""
		if len(c.Key) > 4 {
			suffix = c.Key[len(c.Key)-4:]
		}
		prefs, records, generation := maps.Clone(s.store.prefs), maps.Clone(s.store.records), s.store.generation
		s.store.mu.RUnlock()
		jsonOut(w, 200, map[string]any{"bound": c.Key != "", "suffix": suffix, "base": "http://" + s.host, "canImport": err == nil, "version": version, "preferences": prefs, "records": records, "generation": generation})
	case "POST /console/preferences":
		var prefs map[string]string
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&prefs) != nil || prefs == nil || !validPreferences(prefs) {
			problem(w, 400, "invalid_request_error", "偏好设置无效")
			return
		}
		if err := s.store.savePreferences(prefs); err != nil {
			problem(w, 500, "api_error", "偏好保存失败")
			return
		}
		w.WriteHeader(204)
	case "GET /console/update":
		tag, err := latestRelease(r.Context())
		if err != nil {
			problem(w, 503, "api_error", err.Error())
			return
		}
		jsonOut(w, 200, map[string]any{"tag": tag, "newer": newer(tag)})
	case "POST /console/key":
		var in struct {
			Key string `json:"key"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in) != nil {
			problem(w, 400, "invalid_request_error", "密钥格式无效")
			return
		}
		s.bind(w, r, in.Key)
	case "POST /console/import":
		key, err := importMagpie(s.importPath)
		if err != nil {
			problem(w, 422, "invalid_request_error", err.Error())
			return
		}
		s.bind(w, r, key)
	case "DELETE /console/key":
		if err := s.store.setKey(""); err != nil {
			problem(w, 500, "api_error", "无法移除密钥")
			return
		}
		w.WriteHeader(204)
	case "GET /console/plan":
		if c.Key == "" {
			problem(w, 409, "invalid_request_error", "等待绑定 Key")
			return
		}
		name, err := billingTier(r.Context(), s.client, s.target.String(), c.Key)
		if err != nil {
			problem(w, 502, "api_error", "套餐名称暂不可用")
			return
		}
		jsonOut(w, 200, map[string]string{"name": name})
	case "GET /console/quota":
		if c.Key == "" {
			problem(w, 409, "invalid_request_error", "等待绑定 Key")
			return
		}
		q, err := fetchQuota(r.Context(), s.client, s.target.String(), c.Key)
		if err != nil {
			problem(w, 502, "api_error", err.Error())
			return
		}
		jsonOut(w, 200, q)
	case "POST /console/desktop":
		if c.Key == "" {
			problem(w, 409, "invalid_request_error", "请先绑定 Key")
			return
		}
		if err := s.openDesktop(); err != nil {
			problem(w, 500, "api_error", err.Error())
			return
		}
		w.WriteHeader(204)
	default:
		problem(w, 404, "not_found_error", "接口不存在")
	}
}
func localServer(h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
}

func (s *service) bind(w http.ResponseWriter, r *http.Request, key string) {
	key = strings.TrimSpace(key)
	if len(key) < 8 || len(key) > 4096 || strings.ContainsAny(key, " \r\n\t") {
		problem(w, 400, "invalid_request_error", "请输入完整的 Levacloud API Key")
		return
	}
	q, err := fetchQuota(r.Context(), s.client, s.target.String(), key)
	if err != nil {
		problem(w, 422, "api_error", err.Error())
		return
	}
	if err = s.store.setKey(key); err != nil {
		problem(w, 500, "api_error", "无法保存密钥")
		return
	}
	jsonOut(w, 200, q)
}
