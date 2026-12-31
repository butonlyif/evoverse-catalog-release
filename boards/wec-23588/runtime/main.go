package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed web wed-apps.json
var assets embed.FS

const agent = "/usr/bin/evoverse-target-agent"

type portal struct {
	sync.Mutex
	OpenLAN      bool
	readers      *net.IPNet
	Results      map[string]string
	wake         chan struct{}
	Managed      bool
	Job          *job
	viewer, host string
	device
	Demo      bool
	Apps      []app
	Active    string
	Message   string
	Values    readings
	Processes map[string]int
	At        time.Time
	token     string
	ready     bool
}

func (p *portal) sampleLoop() {
	s := sampler{root: "/"}
	var next time.Time
	for {
		now := time.Now()
		var values readings
		if p.Demo {
			values = illustration(now)
		} else {
			values = s.sample(now)
		}
		if !p.Demo && now.After(next) {
			d := s.discover()
			procs := s.processes(d.Inventory)
			p.Lock()
			p.device = d
			p.Processes = procs
			p.Unlock()
			next = now.Add(5 * time.Second)
		}
		p.Lock()
		p.observe(values)
		active := p.Active != ""
		p.Values = values
		p.At = now
		p.Unlock()
		if active {
			time.Sleep(220 * time.Millisecond)
		} else {
			select {
			case <-p.wake:
			case <-time.After(time.Second):
			}
		}
	}
}
func illustration(t time.Time) readings {
	out := readings{}
	for i, k := range strings.Fields("cpu gpu npu ddr cpu0 cpu1 cpu2 cpu3 cpu4 cpu5 cpu6 cpu7 npu0 npu1 npu2 RGA_0 VPU_dec") {
		v := 35 + 18*math.Sin(float64(t.Unix())*.21+float64(i)*.7)
		out[k] = metric{math.Round(v), "%", "模拟生成"}
	}
	out["temp"] = metric{46 + math.Sin(float64(t.Unix())*.1), "°C", "模拟生成"}
	out["mem"] = metric{3.26, "GiB", "模拟生成"}
	out["card0-HDMI-A-1"] = metric{1, "link", "模拟生成"}
	return out
}
func (p *portal) authorized(r *http.Request) bool {
	return p.token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+p.token)) == 1
}
func (p *portal) control(w http.ResponseWriter, r *http.Request) {
	if p.Demo || (!(p.OpenLAN && p.Managed) && !p.authorized(r)) {
		http.Error(w, "控制未授权", 403)
		return
	}
	p.Lock()
	defer p.Unlock()
	id := r.PathValue("id")
	for _, a := range p.Apps {
		if a.App != id {
			continue
		}
		if p.Managed {
			p.manage(w, r, a)
			return
		}
		switch r.PathValue("action") {
		case "stop":
			if p.Active != id || !p.ready {
				http.Error(w, "没有本服务启动的应用", 409)
				return
			}
			if err := exec.Command(agent, "stop-app", id).Run(); err != nil {
				http.Error(w, "停止失败，请检查 Target Agent", 409)
				return
			}
		case "start":
			if _, err := os.Stat("/data/evoverse/state/app.pid"); p.Active != "" || !os.IsNotExist(err) {
				http.Error(w, "设备已有任务或状态不可读", 409)
				return
			}
			cmd := exec.Command(agent, "run-app", id, a.Model)
			if err := cmd.Start(); err != nil {
				http.Error(w, "Target Agent 不可用", 503)
				return
			}
			p.Active = id
			p.ready = false
			p.Message = "启动中"
			go func() {
				err := cmd.Wait()
				p.Lock()
				defer p.Unlock()
				p.Active = ""
				p.ready = false
				p.Message = "应用已退出"
				if err != nil {
					p.Message = "应用退出 · " + err.Error()
				}
			}()
		default:
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(202)
		return
	}
	http.NotFound(w, r)
}
func (p *portal) routes() http.Handler {
	mux := http.NewServeMux()
	files, _ := fs.Sub(assets, "web")
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		p.Lock()
		if !p.Managed && p.Active != "" {
			b, _ := os.ReadFile("/data/evoverse/state/app.digest")
			p.ready = strings.TrimSpace(string(b)) == p.Active
			if p.ready {
				p.Message = "Target Agent 已登记进程"
			}
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		data, _ := json.Marshal(struct {
			*portal
			ReadOnly bool
		}{p, !p.OpenLAN && p.viewer != "" && ip != p.viewer})
		p.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})
	mux.HandleFunc("POST /api/{action}/{id}", p.control)
	mux.HandleFunc("GET /api/frame", func(w http.ResponseWriter, r *http.Request) {
		if p.Managed || !p.authorized(r) {
			http.Error(w, "未授权", 403)
			return
		}
		p.Lock()
		id, ready := p.Active, p.ready
		p.Unlock()
		if id == "" || !ready {
			http.NotFound(w, r)
			return
		}
		path := "/run/evoverse/" + id + ".jpg"
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 || time.Since(info.ModTime()) > 3*time.Second {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeFile(w, r, path)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p.viewer != "" || p.OpenLAN {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			read := r.Method == "GET" && (ip == p.viewer || (p.readers != nil && p.readers.Contains(net.ParseIP(ip)) && r.URL.Path != "/api/frame"))
			control := ((p.OpenLAN && p.readers != nil && p.readers.Contains(net.ParseIP(ip))) || (!p.OpenLAN && ip == p.viewer)) && p.Managed && r.Method == "POST" && r.Header.Get("Origin") == "http://"+p.host
			if err != nil || r.Host != p.host || !(read || control) {
				http.Error(w, "read-only viewer restricted", 403)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		mux.ServeHTTP(w, r)
	})
}
func main() {
	addr := flag.String("listen", "127.0.0.1:8358", "listen address")
	demo := flag.Bool("demo", false, "synthetic data, no controls")
	config := flag.String("apps", "", "trusted Target Agent application list")
	viewer := flag.String("viewer", "", "single IPv4 for read-only LAN access")
	managed := flag.Bool("board-apps", false, "enable pinned WED apps with /run/wed-control.key")
	lan := flag.Bool("read-lan", false, "allow read-only access from the listening interface IPv4 subnet")
	openLAN := flag.Bool("open-lan", false, "allow the local IPv4 subnet to control pinned apps without a token")
	flag.Parse()
	p := &portal{Demo: *demo, wake: make(chan struct{}, 1)}
	host, _, err := net.SplitHostPort(*addr)
	if err != nil || net.ParseIP(host) == nil {
		log.Fatal("expected literal listen IP and port")
	}
	if *openLAN && (!*managed || net.ParseIP(host).IsLoopback() || *viewer != "") {
		log.Fatal("open-lan requires board-apps and a private interface without viewer")
	}
	p.OpenLAN = *openLAN
	if !net.ParseIP(host).IsLoopback() {
		if !net.ParseIP(host).IsPrivate() || (!*openLAN && !net.ParseIP(*viewer).IsPrivate()) || *demo || *config != "" {
			log.Fatal("LAN mode requires a private listen address, private viewer and read-only hardware mode")
		}
		p.viewer = *viewer
		p.host = *addr
		if *lan || *openLAN {
			addrs, e := net.InterfaceAddrs()
			if e != nil {
				log.Fatal(e)
			}
			for _, addr := range addrs {
				if subnet, ok := addr.(*net.IPNet); ok && subnet.IP.To4() != nil && subnet.IP.Equal(net.ParseIP(host)) {
					p.readers = subnet
					break
				}
			}
			if p.readers == nil {
				log.Fatal("LAN requires a local interface IPv4 address")
			}
		}
	}
	if !*demo {
		p.device = (&sampler{root: "/"}).discover()
	}
	if !*demo && (!strings.Contains(p.Compatible, "rockchip,rk3588") || !strings.Contains(p.Compatible, "wed-23588")) {
		log.Fatal("WED-23588 RK3588 device tree required; for synthetic preview use -demo")
	}
	if *config != "" {
		host, _, _ := net.SplitHostPort(*addr)
		p.token = os.Getenv("EVOVERSE_TOKEN")
		if *demo || !net.ParseIP(host).IsLoopback() || len(p.token) < 24 {
			log.Fatal("control requires loopback and EVOVERSE_TOKEN (24+ characters)")
		}
		b, e := os.ReadFile(*config)
		if e != nil {
			log.Fatal(e)
		}
		if e = json.Unmarshal(b, &p.Apps); e != nil {
			log.Fatal(e)
		}
		valid := regexp.MustCompile("^sha256:[a-f0-9]{64}$")
		seen := map[string]bool{}
		for _, a := range p.Apps {
			if !valid.MatchString(a.App) || !valid.MatchString(a.Model) || seen[a.App] {
				log.Fatal("invalid app list")
			}
			seen[a.App] = true
		}
	}
	if *managed {
		var key []byte
		var e error
		if !*openLAN {
			key, e = os.ReadFile("/run/wed-control.key")
		}
		if e != nil {
			log.Fatal(e)
		}
		if e = p.enableBoard(strings.TrimSpace(string(key))); e != nil {
			log.Fatal(e)
		}
	}
	go p.sampleLoop()
	fmt.Println("http://" + *addr)
	log.Fatal((&http.Server{Addr: *addr, Handler: p.routes(), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}).ListenAndServe())
}
