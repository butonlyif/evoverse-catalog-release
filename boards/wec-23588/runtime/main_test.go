package main

import (
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadOnly(t *testing.T) {
	s := sampler{root: t.TempDir()}
	put := func(k, v string) {
		p := filepath.Join(s.root, k)
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(v), 0644); e != nil {
			t.Fatal(e)
		}
	}
	put("/proc/stat", "cpu 0 0 0 1")
	put("/sys/class/devfreq/fb000000.gpu/load", "0@800000000Hz")
	put("/sys/class/devfreq/fdab0000.npu/load", "invalid")
	put("/proc/rknpu/load", "Core0: 0%, Core2: 80%")
	put("/proc/mpp_service/load_interval", "0")
	put("/proc/mpp_service/load", "fdc38100.rkvdec-core load: 99% utilization: 95%")
	put("/proc/rkisp0", "stream (frame:30 rate:33ms frameloss:2)")
	put("/sys/class/thermal/thermal_zone1/type", "soc-thermal")
	put("/sys/class/thermal/thermal_zone1/temp", "42600")
	now := time.Now()
	m := s.sample(now)
	for _, k := range []string{"cpu", "npu", "npu1", "mem", "ddr", "VPU rkvdec-core fdc38100"} {
		if _, ok := m[k]; ok {
			t.Errorf("unexpected %s", k)
		}
	}
	for k, v := range map[string]float64{"gpu": 0, "gpu.freq": 800, "npu0": 0, "npu2": 80, "temp": 42.6, "rkisp0 L1 frameloss": 2} {
		if r, ok := m[k]; !ok || r.Value != v {
			t.Errorf("%s %+v", k, r)
		}
	}
	if s.read("/proc/mpp_service/load_interval") != "0" {
		t.Fatal("driver modified")
	}
	put("/proc/stat", "cpu 1 0 0 2")
	put("/proc/mpp_service/load_interval", "1000")
	m = s.sample(now.Add(time.Second))
	if m["cpu"].Value != 50 || m["VPU rkvdec-core fdc38100"].Value != 99 {
		t.Fatal(m)
	}
}
func TestControls(t *testing.T) {
	p := &portal{token: strings.Repeat("z", 32)}
	for _, tt := range []struct {
		path       string
		auth, demo bool
		code       int
	}{
		{"/api/start/no", false, false, 403}, {"/api/stop/no", true, true, 403}, {"/api/start/no", true, false, 404}, {"/api/state", false, false, 200}, {"/api/frame", false, false, 403},
	} {
		p.Demo = tt.demo
		method := "POST"
		if tt.path == "/api/state" || tt.path == "/api/frame" {
			method = "GET"
		}
		r := httptest.NewRequest(method, tt.path, nil)
		if tt.auth {
			r.Header.Set("Authorization", "Bearer "+p.token)
		}
		w := httptest.NewRecorder()
		p.routes().ServeHTTP(w, r)
		if w.Code != tt.code || strings.Contains(w.Body.String(), p.token) {
			t.Fatal(tt, w.Code)
		}
	}
}
func TestViewer(t *testing.T) {
	p := portal{viewer: "192.168.0.10", host: "192.168.0.1:8358"}
	for _, c := range []struct {
		ip, host, method string
		status           int
	}{
		{p.viewer, p.host, "GET", 200}, {"192.168.0.11", p.host, "GET", 403}, {p.viewer, "foreign.test", "GET", 403}, {p.viewer, p.host, "POST", 403},
	} {
		r := httptest.NewRequest(c.method, "/api/state", nil)
		r.RemoteAddr = c.ip + ":4165"
		r.Host = c.host
		w := httptest.NewRecorder()
		p.routes().ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatal(c, w.Code)
		}
	}
}
func TestStickyNPU(t *testing.T) {
	m := readings{"npu": {100, "%", "devfreq"}, "npu0": {0, "%", "driver"}, "npu1": {0, "%", "driver"}, "npu2": {0, "%", "driver"}}
	(&sampler{root: t.TempDir()}).board(m)
	if m["npu"].Value != 0 || m["npu"].Source == "" || m["raw NPU devfreq"].Value != 100 {
		t.Fatal(m)
	}
}
func TestBoardManifestAndControl(t *testing.T) {
	p := &portal{viewer: "192.168.0.10", host: "192.168.0.1:8358"}
	key := strings.Repeat("x", 64)
	if e := p.enableBoard(key); e != nil || len(p.Apps) != 38 {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, a := range p.Apps {
		if seen[a.App] || len(a.Flow) < 2 || len(a.Version) != 64 || len(a.Hash) != 64 || !filepath.IsLocal(a.Entry) || strings.ContainsAny(a.App, "/\\") {
			t.Fatal(a)
		}
		seen[a.App] = true
	}
	p.Active = "sensor"
	p.Job = &job{ID: "current"}
	for _, tc := range []struct {
		route, origin, key string
		want               int
	}{
		{"start/sensor", "http://foreign", key, 403}, {"start/sensor", "http://" + p.host, "", 403}, {"start/hello", "http://" + p.host, key, 409}, {"stop/sensor", "http://" + p.host, key, 409}, {"start/unknown", "http://" + p.host, key, 404},
	} {
		r := httptest.NewRequest("POST", "/api/"+tc.route, nil)
		r.RemoteAddr = p.viewer + ":40"
		r.Host = p.host
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Authorization", "Bearer "+tc.key)
		r.Header.Set("X-Run-ID", "expired")
		w := httptest.NewRecorder()
		p.routes().ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(tc.route, w.Code)
		}
	}
}
func TestDiagnosticsAndEntry(t *testing.T) {
	var d diagnostic
	d.Write([]byte("BLOCKED NO_LIBRGA sensitive data"))
	if d.reason != "应用未找到 librga" {
		t.Fatal(d.reason)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if e := os.WriteFile(filepath.Join(dir, "app"), []byte("abc"), 0600); e != nil {
		t.Fatal(e)
	}
	a := app{Entry: "app", Hash: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"}
	if e := verifyEntry(dir, a); e != nil {
		t.Fatal(e)
	}
	a.Hash = "wrong"
	if verifyEntry(dir, a) == nil {
		t.Fatal("accepted wrong entry")
	}
}

func TestLANReadOnly(t *testing.T) {
	_, lan, _ := net.ParseCIDR("192.168.100.149/24")
	p := portal{Managed: true, host: "192.168.100.149:8358", viewer: "192.168.100.239", readers: lan, token: "test"}
	for _, c := range []struct {
		ip, method, path string
		status           int
	}{
		{"192.168.100.10", "GET", "/api/state", 200}, {"192.168.101.10", "GET", "/api/state", 403}, {"192.168.100.10", "POST", "/api/start/hello", 403}, {"192.168.100.10", "GET", "/api/frame", 403}} {
		r := httptest.NewRequest(c.method, c.path, nil)
		r.Host = p.host
		r.RemoteAddr = c.ip + ":4242"
		r.Header.Set("Origin", "http://"+p.host)
		r.Header.Set("Authorization", "Bearer test")
		w := httptest.NewRecorder()
		p.routes().ServeHTTP(w, r)
		if w.Code != c.status || c.status == 200 && !strings.Contains(w.Body.String(), `"ReadOnly":true`) {
			t.Fatal(c, w.Code)
		}
	}
	var d diagnostic
	d.Write([]byte("NPU_INF"))
	d.Write([]byte("ERENCE_OK\n"))
	if d.inference("npu_mobilenet", "") == "" || d.inference("pet-sort", "") != "" {
		t.Fatal("inference marker")
	}
}
func TestOpenLAN(t *testing.T) {
	_, lan, _ := net.ParseCIDR("192.168.100.149/24")
	p := portal{OpenLAN: true, host: "192.168.100.149:8358", readers: lan, Active: "sensor"}
	if err := p.enableBoard(""); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		ip, origin string
		want       int
	}{
		{"192.168.100.5", "http://" + p.host, 409}, {"192.168.100.5", "http://foreign", 403}, {"192.168.101.5", "http://" + p.host, 403}} {
		r := httptest.NewRequest("POST", "/api/start/hello", nil)
		r.Host = p.host
		r.RemoteAddr = c.ip + ":1001"
		r.Header.Set("Origin", c.origin)
		w := httptest.NewRecorder()
		p.routes().ServeHTTP(w, r)
		if w.Code != c.want {
			t.Fatal(c, w.Code)
		}
	}
}
