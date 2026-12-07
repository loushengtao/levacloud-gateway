package main

import (
	"bytes"
	"context"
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
	"strconv"
	"strings"
	"time"
)

const upstream = "https://levacloud.cc/sub2api"
const address = "127.0.0.1:3426"
const baseURL = "http://" + address

//go:embed web design/prototype.css design/settings.css design/preferences.js design/settings.js design/quota-view.js design/icons/*.svg
var assets embed.FS

type service struct {
	importPath  string
	store       *store
	admin       string
	target      *url.URL
	client      *http.Client
	host        string
	openDesktop func(context.Context) error
}

func fixedClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func gatewayClient() *http.Client {
	client := fixedClient()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// Start the timer after sending the request and leave streaming bodies open.
	transport.ResponseHeaderTimeout = 5 * time.Minute
	client.Transport = transport
	return client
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
	c, aliases, generation := s.store.value.clone(), maps.Clone(s.store.aliases), s.store.generation
	s.store.mu.RUnlock()
	id, ok := identify(r, c.Token)
	if !ok {
		problem(w, 401, "authentication_error", "需要本机客户端凭据")
		return
	}
	target := s.target
	apiKey := c.Key
	if (len(c.CustomModels) > 0 || len(aliases) > 0) && (r.URL.Path == "/v1/messages" || r.URL.Path == "/v1/messages/count_tokens") {
		if modelID, err := peekRequestModel(r); err == nil && modelID != "" {
			if cm, matched := c.findCustomModel(modelID); matched {
				apiKey = cm.Key
				if cm.BaseURL != "" {
					if parsed, err := url.Parse(cm.BaseURL); err == nil && parsed.Host != "" {
						target = parsed
					}
				}
				if modelID != cm.ID {
					_ = rewriteRequestModel(r, cm.ID)
				}
			} else if realID, ok := aliases[modelID]; ok && realID != "" && realID != modelID {
				_ = rewriteRequestModel(r, realID)
			}
		}
	}
	if apiKey == "" {
		if r.URL.Path == "/v1/models" && len(c.CustomModels) > 0 {
			data := make([]map[string]any, 0, len(c.CustomModels))
			ids := make([]string, 0, len(c.CustomModels))
			for _, cm := range c.CustomModels {
				data = append(data, map[string]any{"id": cm.ID, "display_name": cm.displayLabel(), "type": "model"})
				ids = append(ids, cm.ID)
			}
			jsonOut(w, 200, map[string]any{"data": data, "pigeon_model_ids": ids, "has_more": false})
			return
		}
		problem(w, 503, "api_error", "请先在 Pigeon 中绑定订阅凭证")
		return
	}
	start := time.Now()
	// Hand the native request body directly to the reverse proxy. Model selection,
	// prompt construction and the on-wire encoding belong to the client.
	proxy := httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(target)
			p.Out.Host = target.Host
			endToEnd := p.Out.Header
			p.Out.Header = make(http.Header)
			for _, name := range []string{"Content-Type", "Content-Encoding", "Accept", "User-Agent", "Anthropic-Version", "Anthropic-Beta", "X-App", "X-Stainless-Lang", "X-Stainless-Package-Version", "X-Stainless-OS", "X-Stainless-Arch", "X-Stainless-Runtime", "X-Stainless-Runtime-Version", "X-Claude-Code-Session-Id"} {
				for _, v := range endToEnd.Values(name) {
					p.Out.Header.Add(name, v)
				}
			}
			p.Out.Header.Set("X-Api-Key", apiKey)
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
			if r.URL.Path == "/v1/models" && resp.StatusCode == http.StatusOK && len(c.CustomModels) > 0 {
				const maxModelsBody = 4 << 20
				raw, err := io.ReadAll(io.LimitReader(resp.Body, maxModelsBody+1))
				_ = resp.Body.Close()
				if err == nil && len(raw) <= maxModelsBody {
					merged := injectCustomModelsIntoModelsResponse(raw, c.CustomModels)
					resp.Body = io.NopCloser(bytes.NewReader(merged))
					resp.ContentLength = int64(len(merged))
					resp.Header.Set("Content-Length", strconv.Itoa(len(merged)))
					resp.Header.Del("Content-Encoding")
				} else {
					resp.Body = io.NopCloser(bytes.NewReader(raw))
					resp.ContentLength = int64(len(raw))
				}
			}
			if id != "" && r.URL.Path == "/v1/messages" {
				s.store.observe(resp, id, generation, start)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			status, message := http.StatusBadGateway, "无法连接 Levacloud"
			if r.Context().Err() == context.Canceled {
				status = 499 // The caller disconnected before the upstream replied.
			} else if os.IsTimeout(err) {
				status, message = http.StatusGatewayTimeout, "等待 Levacloud 响应超时"
			}
			if id != "" && r.URL.Path == "/v1/messages" {
				s.store.remember(id, generation, requestRecord{Started: start, Status: status, Duration: time.Since(start).Milliseconds()})
			}
			if status != 499 {
				problem(w, status, "api_error", message)
			}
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
		c = s.store.value.clone()
		prefs, records, generation := maps.Clone(s.store.prefs), maps.Clone(s.store.records), s.store.generation
		s.store.mu.RUnlock()
		jsonOut(w, 200, map[string]any{"bound": c.Key != "", "base": "http://" + s.host, "canImport": err == nil, "version": version, "preferences": prefs, "records": records, "generation": generation, "customModels": customModelViews(c.CustomModels)})
	case "POST /console/custom-models":
		var in customModel
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in) != nil {
			problem(w, 400, "invalid_request_error", "自定义模型参数无效")
			return
		}
		models, err := s.store.upsertCustomModel(in)
		if err != nil {
			problem(w, 400, "invalid_request_error", err.Error())
			return
		}
		jsonOut(w, 200, map[string]any{"customModels": models})
	case "DELETE /console/custom-models":
		var in struct {
			ID string `json:"id"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			problem(w, 400, "invalid_request_error", "缺少模型 ID")
			return
		}
		models, err := s.store.deleteCustomModel(in.ID)
		if err != nil {
			problem(w, 400, "invalid_request_error", err.Error())
			return
		}
		jsonOut(w, 200, map[string]any{"customModels": models})
	case "POST /console/preferences":
		var prefs map[string]string
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&prefs) != nil || prefs == nil {
			problem(w, 400, "invalid_request_error", "偏好设置无效")
			return
		}
		discardModelPreferences(prefs)
		if !validPreferences(prefs) {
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
	case "POST /console/update/apply":
		tag, err := applySelfUpdate(r.Context())
		if err != nil {
			problem(w, 502, "api_error", err.Error())
			return
		}
		jsonOut(w, 200, map[string]any{"tag": tag, "status": "restarting"})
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
			problem(w, 409, "invalid_request_error", "等待绑定订阅凭证")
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
			problem(w, 409, "invalid_request_error", "等待绑定订阅凭证")
			return
		}
		q, err := fetchQuota(r.Context(), s.client, s.target.String(), c.Key)
		if err != nil {
			problem(w, 502, "api_error", err.Error())
			return
		}
		jsonOut(w, 200, q)
	case "POST /console/desktop":
		if c.Key == "" && len(c.CustomModels) == 0 {
			problem(w, 409, "invalid_request_error", "请先绑定订阅凭证")
			return
		}
		if err := s.openDesktop(r.Context()); err != nil {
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
		problem(w, 400, "invalid_request_error", "请输入完整的订阅凭证")
		return
	}
	q, err := fetchQuota(r.Context(), s.client, s.target.String(), key)
	if err != nil {
		problem(w, 422, "api_error", err.Error())
		return
	}
	if q.invalid {
		problem(w, 422, "authentication_error", "订阅凭证已失效，请核对后重试")
		return
	}
	if err = s.store.setKey(key); err != nil {
		problem(w, 500, "api_error", "无法保存密钥")
		return
	}
	jsonOut(w, 200, q)
}
