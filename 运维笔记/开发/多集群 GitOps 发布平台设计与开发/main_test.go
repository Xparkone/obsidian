package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCredentialRotation(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer second" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path == "/api/v1/session/userinfo" {
			fmt.Fprint(w, `{"loggedIn":true}`)
		} else {
			fmt.Fprint(w, `{"items":[]}`)
		}
	}))
	defer srv.Close()
	d := t.TempDir()
	put := func(name string, data []byte) {
		if e := os.WriteFile(d+name, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	put("/ca", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	b, _ := json.Marshal([]Binding{{srv.URL, "read", d + "/token", "local", d + "/ca"}})
	put("/bindings", b)
	t.Setenv("ARGO_BINDINGS", d+"/bindings")
	v := Config{Server: srv.URL, Read: "read", CA: "local", Timeout: 3}
	put("/token", []byte("first"))
	if !strings.Contains(probe(t.Context(), v), "401") {
		t.Fatal("invalid credential accepted or TLS failed")
	}
	put("/token", []byte("second"))
	if err := probe(t.Context(), v); err != "" {
		t.Fatal(err)
	}
	v.Server = "https://invalid.example"
	if probe(t.Context(), v) == "" {
		t.Fatal("unlisted URL accepted")
	}
}
func TestMySQL(t *testing.T) {
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		t.Skip("set TEST_DSN for isolated MySQL")
	}
	cfg, e := mysql.ParseDSN(dsn)
	if e != nil || !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatal("use a dedicated *_test schema")
	}
	s := openDB(dsn)
	defer func() { s.Close() }()
	r := s.router()
	call := func(method, path string, input any, status int) []byte {
		t.Helper()
		b, _ := json.Marshal(input)
		q := httptest.NewRequest(method, "http://127.0.0.1:18763"+base+path, bytes.NewReader(b))
		q.Header.Set("X-Console", "gitops")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	v := Instance{Config: Config{Name: "集群", Code: fmt.Sprintf("demo-%d", time.Now().UnixNano()), Server: "https://example.invalid", Group: "测试", Timeout: 5, Interval: 60, Max: 2}, Enabled: true}
	var out Instance
	json.Unmarshal(call("POST", "", v, 200), &out)
	path := fmt.Sprintf("/%d", out.ID)
	call("POST", "", v, 409)
	s.Close()
	s = openDB(dsn)
	r = s.router()
	json.Unmarshal(call("GET", path, nil, 200), &v)
	if v.Name != "集群" || v.Version != 1 {
		t.Fatal("persistence")
	}
	v.Name = "更新"
	call("PUT", path, v, 200)
	call("PUT", path, v, 409)
	v.Version++
	call("POST", path+"/disable", v, 200)
	call("POST", path+"/test", v, 409)
	v.Version++
	call("POST", path+"/enable", v, 200)
	v.Version++
	call("DELETE", path, v, 200)
	call("GET", path, nil, 404)
	var n int
	if s.QueryRow("SELECT COUNT(*) FROM audit_log WHERE instance_id=?", out.ID).Scan(&n) != nil || n != 5 {
		t.Fatal("audit", n)
	}
}
