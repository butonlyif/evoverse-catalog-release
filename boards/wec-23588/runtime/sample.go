package main

import (
	"evoverse/runtime/internal/collect"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Absence is represented by an absent metric. Never substitute zero.
type metric struct {
	Value        float64
	Unit, Source string
}
type readings map[string]metric
type sampler struct {
	root string
	cpu  map[string]collect.CPUTimes
	prev map[string]uint64
	last time.Time
}

func (s *sampler) read(path string) string {
	b, _ := os.ReadFile(filepath.Join(s.root, path))
	return strings.TrimSpace(string(b))
}
func (s *sampler) paths(pattern string) []string {
	paths, _ := filepath.Glob(filepath.Join(s.root, pattern))
	for i, p := range paths {
		rel, _ := filepath.Rel(s.root, p)
		paths[i] = "/" + filepath.ToSlash(rel)
	}
	return paths
}

var loadPattern = regexp.MustCompile("^(100|[0-9]{1,2})%?(@[0-9]+Hz)?$")
var framePattern = regexp.MustCompile("(frameloss|frame|delay|bufcnt|rate|fps)[:=] *([0-9]+)")
var corePattern = regexp.MustCompile("Core([0-9]+): *([0-9]+)%")

func (s *sampler) sample(now time.Time) readings {
	m := readings{}
	put := func(k string, v float64, u, p string) { m[k] = metric{v, u, p} }
	number := func(k, p, u string, scale float64) {
		if n, e := strconv.ParseInt(s.read(p), 10, 64); e == nil && (n >= 0 || u == "°C") {
			put(k, float64(n)/scale, u, p)
		}
	}
	next := map[string]uint64{}
	rate := func(k string, n uint64, scale float64, u, p string) {
		if old, ok := s.prev[k]; ok && n >= old && now.After(s.last) {
			put(k, float64(n-old)*scale/now.Sub(s.last).Seconds(), u, p)
		}
		next[k] = n
	}
	cpus := map[string]collect.CPUTimes{}
	for _, l := range strings.Split(s.read("/proc/stat"), "\n") {
		k, t, ok := collect.ParseCPULine(l)
		if !ok {
			continue
		}
		cpus[k] = t
		if old, ok := s.cpu[k]; ok && t.Total() > old.Total() && t.Active() >= old.Active() {
			put(k, float64(collect.CPUPctFromDelta(old, t)), "%", "/proc/stat")
		}
		if k != "cpu" {
			number(k+".freq", "/sys/devices/system/cpu/"+k+"/cpufreq/scaling_cur_freq", "MHz", 1000)
		}
	}
	s.cpu = cpus
	raw := s.read("/proc/meminfo")
	mem := collect.ParseMeminfo(raw)
	if mem.TotalKiB > 0 && strings.Contains(raw, "MemAvailable:") && mem.AvailableKiB <= mem.TotalKiB {
		put("mem", float64(mem.TotalKiB-mem.AvailableKiB)/1048576, "GiB", "/proc/meminfo")
		put("total", float64(mem.TotalKiB)/1048576, "GiB", "/proc/meminfo")
	}
	if c := collect.ParseCMA(raw); c.Available {
		put("CMA free", float64(c.FreeKiB)/1024, "MiB", "/proc/meminfo")
	}
	for k, pattern := range map[string]string{"gpu": "*gpu*", "npu": "*npu*", "ddr": "*dmc*"} {
		for _, p := range s.paths("/sys/class/devfreq/" + pattern) {
			if text := s.read(p + "/load"); loadPattern.MatchString(text) {
				n, hz := collect.ParseDevfreqLoad(text)
				put(k, float64(n), "%", p+"/load")
				if hz > 0 {
					put(k+".freq", float64(hz)/1e6, "MHz", p+"/load")
				}
			}
			number(k+".freq", p+"/cur_freq", "MHz", 1e6)
		}
	}
	for _, base := range []string{"/proc/", "/sys/kernel/debug/"} {
		p := base + "rknpu/load"
		raw := s.read(p)
		for _, a := range corePattern.FindAllStringSubmatch(raw, -1) {
			if v, e := strconv.Atoi(a[2]); e == nil && v <= 100 {
				put("npu"+a[1], float64(v), "%", p)
			}
		}
		p = base + "rkrga/load"
		for _, c := range collect.ParseRGALoad(s.read(p)) {
			put("RGA "+c.Name, float64(c.LoadPct), "%", p)
		}
	}
	const mp = "/proc/mpp_service/"
	if n, _ := strconv.Atoi(s.read(mp + "load_interval")); n > 0 {
		for _, v := range collect.ParseMPPLoad(s.read(mp + "load")) {
			if v.LoadPct >= 0 && v.LoadPct <= 100 {
				put("VPU "+v.Device+" "+v.DTNode, v.LoadPct, "%", mp+"load")
			}
		}
	}
	for _, p := range s.paths(mp + "*/task_count") {
		number("MPP "+filepath.Base(filepath.Dir(p)), p, "tasks", 1)
	}
	for _, p := range s.paths("/sys/class/thermal/thermal_zone*") {
		k := "T " + s.read(p+"/type") + " " + filepath.Base(p)
		number(k, p+"/temp", "°C", 1000)
		if v, ok := m[k]; ok && (strings.Contains(k, "soc") || strings.Contains(k, "core") || strings.Contains(k, "cpu") || strings.Contains(k, "gpu") || strings.Contains(k, "npu")) {
			if t, ok := m["temp"]; !ok || v.Value > t.Value {
				m["temp"] = v
			}
		}
	}
	for _, n := range collect.ParseNetDev(s.read("/proc/net/dev")) {
		if n.Iface == "lo" {
			continue
		}
		rate(n.Iface+" ↓", n.RxBytes, 1e-6, "MB/s", "/proc/net/dev")
		rate(n.Iface+" ↑", n.TxBytes, 1e-6, "MB/s", "/proc/net/dev")
		p := "/sys/class/net/" + n.Iface
		number(n.Iface+".link", p+"/carrier", "link", 1)
		number(n.Iface+".speed", p+"/speed", "Mb/s", 1)
	}
	for _, d := range collect.ParseDiskstats(s.read("/proc/diskstats")) {
		if strings.HasPrefix(d.Name, "mmcblk") || strings.HasPrefix(d.Name, "nvme") {
			rate(d.Name+" R", d.ReadSectors, .000512, "MB/s", "/proc/diskstats")
			rate(d.Name+" W", d.WriteSectors, .000512, "MB/s", "/proc/diskstats")
		}
	}
	for _, p := range s.paths("/sys/class/drm/card*-*/status") {
		t := s.read(p)
		if t == "connected" || t == "disconnected" {
			var n float64
			if t == "connected" {
				n = 1
			}
			put(filepath.Base(filepath.Dir(p)), n, "link", p)
		}
	}
	for _, p := range s.paths("/sys/bus/pci/devices/*/current_link_width") {
		number("PCIe "+filepath.Base(filepath.Dir(p)), p, "lanes", 1)
	}
	for _, pattern := range []string{"/proc/rkisp*", "/proc/rkcif*"} {
		for _, p := range s.paths(pattern) {
			for i, l := range strings.Split(s.read(p), "\n") {
				for _, a := range framePattern.FindAllStringSubmatch(l, -1) {
					n, e := strconv.ParseUint(a[2], 10, 64)
					if e != nil {
						continue
					}
					k := fmt.Sprintf("%s L%d %s", filepath.Base(p), i+1, a[1])
					unit := ""
					if a[1] == "delay" || a[1] == "rate" {
						unit = "ms"
					}
					put(k, float64(n), unit, p)
				}
			}
		}
	}
	s.board(m)
	s.prev = next
	s.last = now
	return m
}
