package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type Config struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Group    string `json:"group_name"`
	Server   string `json:"server_url"`
	Console  string `json:"console_url"`
	Read     string `json:"readonly_credential_id"`
	Deploy   string `json:"deploy_credential_id"`
	CA       string `json:"ca_certificate_id"`
	Tags     string `json:"tags"`
	Notes    string `json:"description"`
	Timeout  int    `json:"timeout_seconds"`
	Interval int    `json:"check_interval"`
	Max      int    `json:"max_concurrency"`
}
type Instance struct {
	Clusters        int    `json:"cluster_count"`
	Apps            int    `json:"application_count"`
	Success         string `json:"last_success"`
	Attempt         string `json:"last_attempt"`
	CollectionError string `json:"collection_error"`

	Config
	ID      int64  `json:"id"`
	Enabled bool   `json:"enabled"`
	Version int64  `json:"config_version"`
	Health  string `json:"health_status"`
	Last    string `json:"last_check_at"`
	Error   string `json:"last_error"`
}

var key = regexp.MustCompile("^[a-z][a-z0-9_-]{0,63}$")

func endpoint(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(s, "?#") && len(s) <= 512
}
func (v *Config) valid() bool {
	v.Name = strings.TrimSpace(v.Name)
	v.Group = strings.TrimSpace(v.Group)
	v.Server = strings.TrimRight(v.Server, "/")
	for _, k := range []string{v.CA, v.Deploy, v.Read} {
		if k != "" && !key.MatchString(k) {
			return false
		}
	}
	return key.MatchString(v.Code) && v.Name != "" && len([]rune(v.Name)) <= 128 && v.Group != "" && endpoint(v.Server) && (v.Console == "" || endpoint(v.Console)) && v.Timeout >= 1 && v.Timeout <= 60 && v.Interval >= 30 && v.Interval <= 86400 && v.Max >= 1 && v.Max <= 50
}

// Each approved origin is bound to a specific read-only credential. Never follow redirects.
type Binding struct{ URL, Read, TokenFile, CA, CAFile string }

func probe(ctx context.Context, v Config) string {
	return fetch(ctx, v, nil)
}
func fetch(ctx context.Context, v Config, snap *Snapshot) string {
	var bindings []Binding
	b, e := os.ReadFile(os.Getenv("ARGO_BINDINGS"))
	if e != nil || json.Unmarshal(b, &bindings) != nil {
		return "未配置可用的连接白名单"
	}
	for _, x := range bindings {
		if x.URL != v.Server || x.Read != v.Read || x.CA != v.CA || v.Read == "" {
			continue
		}
		raw, e := os.ReadFile(x.TokenFile)
		if e != nil || strings.TrimSpace(string(raw)) == "" {
			return "只读凭据不可用"
		}
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if x.CA != "" {
			pem, e := os.ReadFile(x.CAFile)
			pool := x509.NewCertPool()
			if e != nil || !pool.AppendCertsFromPEM(pem) {
				return "CA 不可用"
			}
			tlsCfg.RootCAs = pool
		}
		c := http.Client{Timeout: time.Duration(v.Timeout) * time.Second, Transport: &http.Transport{TLSClientConfig: tlsCfg, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		paths := []string{"/api/v1/session/userinfo", "/api/v1/applications?fields=items.metadata.name"}
		if snap != nil {
			paths = []string{paths[0], "/api/v1/clusters", "/api/v1/applications?fields=metadata.continue,items.metadata.name,items.metadata.namespace,items.spec.project,items.spec.destination,items.spec.syncPolicy.automated,items.status.sync.status,items.status.sync.revision,items.status.sync.revisions,items.status.health.status"}
		}
		for _, p := range paths {
			req, e := http.NewRequestWithContext(ctx, "GET", x.URL+p, nil)
			if e != nil {
				return "地址无效"
			}
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(raw)))
			res, e := c.Do(req)
			if e != nil {
				return "网络或 TLS 校验失败"
			}
			var r struct {
				LoggedIn bool
				Metadata struct{ Continue string }
				Items    json.RawMessage
			}
			body, readErr := io.ReadAll(io.LimitReader(res.Body, (32<<20)+1))
			e = json.Unmarshal(body, &r)
			res.Body.Close()
			if readErr != nil || len(body) > 32<<20 {
				return "响应不完整或超过 32 MiB"
			}
			if res.StatusCode != 200 {
				return fmt.Sprintf("%s 返回 HTTP %d", strings.Split(p, "?")[0], res.StatusCode)
			}
			if e != nil || r.Metadata.Continue != "" {
				return "资源响应无效或分页未完成"
			}
			if strings.Contains(p, "userinfo") {
				if !r.LoggedIn {
					return "未确认登录"
				}
				continue
			}
			if !strings.HasPrefix(string(r.Items), "[") || snap != nil && !snap.decode(p, r.Items) {
				return "资源列表缺失、重复或格式异常"
			}

		}
		return ""
	}
	return "地址与只读凭据、CA 未在白名单中匹配"
}
