package main

import (
	"encoding/json"
	"encoding/pem"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestInventory(t *testing.T) {
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		t.Skip("requires disposable MySQL *_test")
	}
	cfg, e := mysql.ParseDSN(dsn)
	if e != nil || !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatal("requires *_test")
	}
	s := openDB(dsn)
	defer s.Close()
	var mode atomic.Int32
	argo := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer fake" {
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/api/v1/session/userinfo":
			fmt.Fprint(w, `{"loggedIn":true}`)
		case "/api/v1/clusters":
			fmt.Fprintf(w, `{"items":[{"name":"dev-%d","server":"https://k8s.invalid","config":{"password":"never-store"},"info":{"serverVersion":"v1.31","connectionState":{"status":"Successful"}}}]}`, mode.Load())
		case "/api/v1/applications":
			switch mode.Load() {
			case 1:
				w.WriteHeader(403)
			case 2:
				fmt.Fprint(w, `{"items":[]}`)
			case 3:
				fmt.Fprint(w, `{"items":[{}]}`)
			default:
				fmt.Fprint(w, `{"items":[{"metadata":{"name":"orders","namespace":"argocd"},"spec":{"project":"sales","destination":{"name":"dev-0","namespace":"api"},"syncPolicy":{"automated":{}}},"status":{"sync":{"status":"Synced","revision":"abc123"},"health":{"status":"Healthy"}}},{"metadata":{"name":"orders","namespace":"team"},"spec":{"destination":{"server":"https://k8s.invalid"},"syncPolicy":{"automated":{"enabled":false}}},"status":{"health":{"status":"Degraded"}}}]}`)
			}
		default:
			w.WriteHeader(404)
		}
	}))
	defer argo.Close()
	dir := t.TempDir()
	write := func(name string, b []byte) {
		if e := os.WriteFile(dir+name, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("/ca", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: argo.Certificate().Raw}))
	write("/token", []byte("fake"))
	bindings, _ := json.Marshal([]Binding{{argo.URL, "read", dir + "/token", "local", dir + "/ca"}})
	write("/bindings", bindings)
	t.Setenv("ARGO_BINDINGS", dir+"/bindings")
	router := s.router()
	call := func(method, path string, body string) string {
		t.Helper()
		req := httptest.NewRequest(method, "http://127.0.0.1:18763"+base+path, strings.NewReader(body))
		req.Header.Set("X-Console", "gitops")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	get := func(path string) Instance {
		var v Instance
		if e := json.Unmarshal([]byte(call("GET", path, "")), &v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	create := func() string {
		v := Instance{Config: Config{Name: "Inventory QA", Code: fmt.Sprintf("inv-%d", time.Now().UnixNano()), Server: argo.URL, Read: "read", CA: "local", Group: "QA", Timeout: 3, Interval: 60, Max: 2}, Enabled: true}
		b, _ := json.Marshal(v)
		var res Instance
		json.Unmarshal([]byte(call("POST", "", string(b))), &res)
		return fmt.Sprintf("/%d", res.ID)
	}
	a, b := create(), create()
	defer call("DELETE", a, `{"config_version":1}`)
	defer call("DELETE", b, `{"config_version":1}`)
	s.collectDue()
	orig := get(a)
	if orig.Clusters != 1 || orig.Apps != 2 || orig.Success == "" || get(b).Apps != 2 {
		t.Fatal(orig)
	}
	apps := call("GET", a+"/applications", "")
	for _, value := range []string{"Healthy", "abc123", "Degraded", `"auto_sync":true`, `"auto_sync":false`} {
		if !strings.Contains(apps, value) {
			t.Fatal(apps)
		}
	}
	if os.Getenv("TEST_UI") == "1" {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Host = "127.0.0.1:18763"
			r.Header.Del("Origin")
			router.ServeHTTP(w, r)
		}))
		defer ts.Close()
		cmd := exec.Command("node", "web/inventory.mjs", ts.URL, orig.Code)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%s %v", out, e)
		}
		orig = get(a)
	}
	for _, m := range []int32{1, 3} {
		mode.Store(m)
		call("POST", a+"/refresh", "")
		row := get(a)
		clusters := call("GET", a+"/clusters", "")
		if row.Success != orig.Success || row.CollectionError == "" || row.Apps != 2 || !strings.Contains(clusters, "dev-0") || strings.Contains(clusters, "never-store") {
			t.Fatal(row, clusters)
		}
	}
	mode.Store(2)
	call("POST", a+"/refresh", "")
	if get(a).Apps != 0 || get(b).Apps != 2 || get(a).CollectionError != "" {
		t.Fatal("snapshot replacement")
	}
}
