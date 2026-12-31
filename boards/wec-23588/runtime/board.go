package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var clocks = regexp.MustCompile("^(a|h|p)?clk_(rkvdec|rkvenc|rga|isp|npu|gpu|vop|vdpu|cif|jpeg)")

func (s *sampler) board(m readings) {
	if raw, ok := m["npu"]; ok {
		m["raw NPU devfreq"] = raw
		delete(m, "npu")
	}
	a, aok := m["npu0"]
	b, bok := m["npu1"]
	c, cok := m["npu2"]
	if aok && bok && cok {
		m["npu"] = metric{(a.Value + b.Value + c.Value) / 3, "%", a.Source + " · 三核均值"}
	}
	power := func(k, p string, on bool) {
		var n float64
		if on {
			n = 1
		}
		m[k] = metric{n, "power", p}
	}
	const pd = "/sys/kernel/debug/pm_genpd/pm_genpd_summary"
	for _, l := range strings.Split(s.read(pd), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || strings.HasPrefix(f[0], "/") {
			continue
		}
		if f[1] == "on" || strings.HasPrefix(f[1], "off") {
			power("PD "+f[0], pd, f[1] == "on")
		}
	}
	const clk = "/sys/kernel/debug/clk/clk_summary"
	for _, l := range strings.Split(s.read(clk), "\n") {
		f := strings.Fields(l)
		if len(f) < 9 || !clocks.MatchString(f[0]) {
			continue
		}
		if v, e := strconv.ParseUint(f[4], 10, 64); e == nil {
			m["CLK "+f[0]] = metric{float64(v) / 1e6, "MHz", clk + " · 配置频率"}
			if f[8] == "Y" || f[8] == "N" {
				power("EN "+f[0], clk, f[8] == "Y")
			}
		}
	}
	add := func(k, p, u string, d float64) {
		if v, e := strconv.ParseUint(s.read(p), 10, 64); e == nil {
			m[k] = metric{float64(v) / d, u, p}
		}
	}
	for _, p := range s.paths("/sys/class/regulator/regulator.*") {
		k := s.read(p + "/name")
		if strings.HasPrefix(k, "vdd") {
			add("Rail "+k, p+"/microvolts", "mV", 1000)
		}
	}
	for _, p := range s.paths("/sys/class/hwmon/hwmon*/pwm1") {
		add("PWM "+filepath.Base(filepath.Dir(p)), p, "/255", 1)
	}
	for _, p := range s.paths("/sys/class/thermal/cooling_device*") {
		add("Cooling "+s.read(p+"/type")+" "+filepath.Base(p), p+"/cur_state", "level", 1)
	}
	for _, p := range s.paths("/sys/block/mmcblk[0-9]") {
		if s.read(p+"/device/type") == "MMC" {
			add("eMMC "+s.read(p+"/device/name"), p+"/size", "GiB", 2097152)
		}
	}
	for _, p := range s.paths("/sys/kernel/debug/dri/[0-9]/summary") {
		for _, l := range strings.Split(s.read(p), "\n") {
			u, st, ok := strings.Cut(l, ": ")
			if ok && strings.HasPrefix(u, "Video Port") && (st == "ACTIVE" || st == "DISABLED") {
				power("VOP "+u, p, st == "ACTIVE")
			}
		}
	}
}

type device struct {
	Identity, Compatible string
	Inventory            []string
	PHY                  map[string]string
}

func (s *sampler) discover() device {
	d := device{Identity: strings.TrimRight(s.read("/proc/device-tree/model"), "\x00"), Compatible: strings.ReplaceAll(s.read("/proc/device-tree/compatible"), "\x00", " "), PHY: map[string]string{}}
	for _, path := range s.paths("/sys/class/net/eth*/phydev/uevent") {
		for _, l := range strings.Split(s.read(path), "\n") {
			if strings.HasPrefix(l, "DRIVER=") {
				d.PHY[strings.Split(path, "/")[4]] = strings.TrimPrefix(l, "DRIVER=")
			}
		}
	}
	for _, path := range s.paths("/data/evoverse/apps/*") {
		if info, err := os.Stat(filepath.Join(s.root, path)); err == nil && info.IsDir() {
			d.Inventory = append(d.Inventory, filepath.Base(path))
		}
	}
	return d
}

// Only publish a count for known application directories, never arguments or PIDs.
func (s *sampler) processes(names []string) map[string]int {
	counts := map[string]int{}
	for _, name := range names {
		counts[name] = 0
	}
	for _, p := range s.paths("/proc/[0-9]*/exe") {
		exe, err := os.Readlink(filepath.Join(s.root, p))
		if err != nil {
			continue
		}
		if strings.HasPrefix(filepath.Base(exe), "python") {
			args := strings.Split(s.read(filepath.Dir(p)+"/cmdline"), "\x00")
			if len(args) > 1 && strings.HasSuffix(args[1], ".py") {
				exe = args[1]
				if !filepath.IsAbs(exe) {
					cwd, e := os.Readlink(filepath.Join(s.root, filepath.Dir(p), "cwd"))
					if e != nil {
						continue
					}
					exe = filepath.Join(cwd, exe)
				}
			}
		}
		path, ok := strings.CutPrefix(filepath.Clean(exe), "/data/evoverse/apps/")
		if !ok {
			continue
		}
		name, _, ok := strings.Cut(path, "/")
		if _, known := counts[name]; ok && known {
			counts[name]++
		}
	}
	return counts
}
