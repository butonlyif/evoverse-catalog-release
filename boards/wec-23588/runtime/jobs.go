package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Only embedded, reviewed entries can be launched. The browser supplies an ID.
type app struct {
	Name, App, Model, Entry, Version, Hash string
	Flow                                   []string
}
type job struct {
	Inference            string
	ID, App, Phase       string
	CPUTimeMs, MemoryMiB *float64
	Open                 map[string]bool
	Started              time.Time
	Elapsed              float64
	Devices              map[string]bool
	Peaks                map[string]float64
}

func (p *portal) enableBoard(key string) error {
	if p.Demo || (!p.OpenLAN && len(key) < 32) || len(p.Apps) > 0 {
		return errors.New("board control requires a separate token and hardware mode")
	}
	raw, err := assets.ReadFile("wed-apps.json")
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, &p.Apps); err != nil {
		return err
	}
	p.token = key
	p.Managed = true
	p.Results = map[string]string{}
	return nil
}
func verifyEntry(dir string, a app) error {
	path := filepath.Join(dir, a.Entry)
	real, err := filepath.EvalSymlinks(path)
	if err != nil || real != path {
		return errors.New("入口缺失或路径变化")
	}
	data, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != a.Hash {
		return errors.New("入口校验失败")
	}
	return nil
}
func (p *portal) manage(w http.ResponseWriter, r *http.Request, a app) {
	switch r.PathValue("action") {
	case "start":
		if p.Active != "" || p.Processes[a.App] > 0 {
			http.Error(w, "已有任务运行", 409)
			return
		}
		src := "/data/evoverse/apps/" + a.App + "/" + a.Version
		if err := verifyEntry(src, a); err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		dir, err := os.MkdirTemp("/run/wed-jobs", "app-")
		if err != nil {
			http.Error(w, "工作目录不可用", 503)
			return
		}
		j := &job{ID: filepath.Base(dir), App: a.App, Phase: "准备中", Started: time.Now(), Devices: map[string]bool{}, Peaks: map[string]float64{}}
		p.Job = j
		p.Active = a.App
		p.Message = a.Name + " · 准备中"
		go p.run(j, a, src, dir)
	case "stop":
		if p.Active != a.App || p.Job == nil || r.Header.Get("X-Run-ID") != p.Job.ID {
			http.Error(w, "该次运行已结束", 409)
			return
		}
		j := p.Job
		j.Phase = "停止中"
		p.Message = a.Name + " · 停止中"
		go p.stopUnit(j)
	default:
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(202)
}
func unit(j *job) string { return "wed-" + j.ID + ".service" }
func (p *portal) stopUnit(j *job) {
	for i := 0; i < 25; i++ {
		p.Lock()
		running := p.Job == j && p.Active != "" && j.Phase == "停止中"
		p.Unlock()
		if !running {
			return
		}
		if exec.Command("systemctl", "stop", unit(j)).Run() == nil {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	p.Lock()
	defer p.Unlock()
	if p.Job == j && p.Active != "" {
		j.Phase = "停止失败"
		p.Message = "停止未确认，请重试"
	}
}
func command(j *job, a app, dir string) *exec.Cmd {
	args := []string{"--quiet", "--pipe", "--wait", "--collect", "--unit=" + unit(j), "--working-directory=" + dir,
		"-p", "KillMode=control-group", "-p", "TimeoutStopSec=3s", "-p", "RuntimeMaxSec=300s", "-p", "MemoryMax=1800M", "-p", "TasksMax=192",
		"-p", "NoNewPrivileges=yes", "-p", "ProtectSystem=strict", "-p", "ProtectHome=yes", "-p", "PrivateTmp=yes", "-p", "ProtectKernelTunables=yes", "-p", "ProtectControlGroups=yes", "-p", "ReadWritePaths=" + dir,
		"-p", "CapabilityBoundingSet=", "-p", "InaccessiblePaths=-/run/wed-control.key -/run/systemd/private -/run/dbus",
		"--setenv=HOME=" + dir, "--setenv=PYTHONUNBUFFERED=1"}
	env := "/data/evoverse/env/"
	vendor := env + "vendor/"
	args = append(args, "--setenv=LD_LIBRARY_PATH="+vendor+"rockchip-rknnrt-2.5.0:"+vendor+"rockchip-librga-1.10.0:"+vendor+"rockchip-mpp-aarch64-ee946af0")
	switch a.App {
	case "npu_mobilenet", "npu_throughput":
		args = append(args, "--setenv=PYTHONPATH="+env+"4e1c982bc8bfb2a8/site-packages")
	case "packing-replay":
		args = append(args, "--setenv=PYTHONPATH="+env+"a6f08610a40cfe00/site-packages")
	}
	if a.App == "cold-store-monitor" {
		args = append(args, "-p", "PrivateNetwork=yes")
	}
	if strings.HasSuffix(a.Entry, ".py") {
		args = append(args, "/usr/bin/python3")
	} else {
		args = append(args, "/bin/bash")
	}
	return exec.Command("systemd-run", append(args, dir+"/"+a.Entry)...)
}
func (p *portal) run(j *job, a app, src, dir string) {
	defer os.RemoveAll(dir)
	err := exec.Command("cp", "-a", src+"/.", dir).Run()
	if err == nil {
		err = verifyEntry(dir, a)
	}
	p.Lock()
	var cmd *exec.Cmd
	var diag diagnostic
	if err == nil && j.Phase != "停止中" {
		cmd = command(j, a, dir)
		cmd.Stdout = &diag
		cmd.Stderr = &diag
		err = cmd.Start()
		if err == nil {
			select {
			case p.wake <- struct{}{}:
			default:
			}
		}
	}
	p.Unlock()
	if err == nil && cmd != nil {
		err = cmd.Wait()
	}
	p.Lock()
	defer p.Unlock()
	j.Elapsed = time.Since(j.Started).Seconds()
	switch {
	case j.Phase == "停止中":
		j.Phase = "已停止"
	case err != nil:
		j.Phase = "运行失败 · " + err.Error()
	default:
		j.Phase = "已退出 · 代码 0"
	}
	if err != nil && j.Phase != "已停止" && diag.reason != "" {
		j.Phase = diag.reason
	}
	j.Open = nil
	if err == nil && cmd != nil && j.Phase != "已停止" {
		j.Inference = diag.inference(a.App, dir)
	}
	p.Results[a.App] = j.Phase
	if j.Inference != "" {
		p.Results[a.App] += " · " + j.Inference
	}
	p.Active = ""
	p.Message = a.Name + " · " + j.Phase
}
func (p *portal) observe(m readings) {
	j := p.Job
	if j == nil || p.Active == "" {
		return
	}
	j.Elapsed = time.Since(j.Started).Seconds()
	base := "/sys/fs/cgroup/system.slice/" + unit(j) + "/"
	raw, _ := os.ReadFile(base + "cgroup.procs")
	j.Open = map[string]bool{}
	if len(raw) == 0 {
		return
	}
	if j.Phase == "准备中" {
		j.Phase = "运行中"
		p.Message = j.App + " · 运行中"
	}
	if b, e := os.ReadFile(base + "cpu.stat"); e == nil {
		var us uint64
		if _, err := fmt.Sscanf(string(b), "usage_usec %d", &us); err == nil {
			v := float64(us) / 1000
			j.CPUTimeMs = &v
		}
	}
	if b, e := os.ReadFile(base + "memory.current"); e == nil {
		if n, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64); err == nil {
			v := float64(n) / 1048576
			j.MemoryMiB = &v
		}
	}
	for _, pid := range strings.Fields(string(raw)) {
		path := "/proc/" + pid + "/fd"
		fds, _ := os.ReadDir(path)
		for _, fd := range fds {
			name, _ := os.Readlink(path + "/" + fd.Name())
			switch name {
			case "/dev/dri/renderD129", "/dev/dri/card1", "/dev/rknpu":
				j.Open["NPU"] = true
			case "/dev/rga":
				j.Open["RGA"] = true
			case "/dev/mpp_service":
				j.Open["MPP"] = true
			case "/dev/mali0":
				j.Open["GPU"] = true
			}
		}
	}
	for k := range j.Open {
		j.Devices[k] = true
	}
	for k, v := range m {
		if v.Unit == "%" && (k == "cpu" || k == "gpu" || strings.HasPrefix(k, "npu") || strings.HasPrefix(k, "RGA ") || strings.HasPrefix(k, "VPU ")) {
			if old, ok := j.Peaks[k]; !ok || v.Value > old {
				j.Peaks[k] = v.Value
			}
		}
	}
}

// Publish only known causes. Application output may contain personal or system data.
type diagnostic struct{ reason, tail, marker string }

func (d *diagnostic) Write(b []byte) (int, error) {
	s := d.tail + string(b)
	for _, marker := range []string{"NPU_INFERENCE_OK", "PET_SORT_OK", "NPU_THROUGHPUT_OK"} {
		if strings.Contains(s, marker) {
			d.marker = marker
		}
	}
	d.tail = s[max(0, len(s)-32):]
	for _, v := range [][2]string{
		{"NO_SECOND_SCREEN", "未检测到第二块屏幕"}, {"NO_LIBRGA", "应用未找到 librga"}, {"mpp_create failed", "MPP 初始化失败"},
		{"no CAN interface", "未发现 CAN 接口"}, {"no V4L2", "未发现采集设备"},
		{"NO_DISPLAY", "未发现显示设备"}, {"No module named", "Python 依赖缺失"},
		{"Permission denied", "权限不足"}, {"BLOCKED", "条件不满足"},
	} {
		if strings.Contains(s, v[0]) {
			if d.reason == "" || v[0] != "BLOCKED" {
				d.reason = v[1]
			}
			break
		}
	}
	return len(b), nil
}

func (d *diagnostic) inference(id, dir string) string {
	switch {
	case id == "npu_mobilenet" && d.marker == "NPU_INFERENCE_OK":
		return "应用确认两次推理结果一致"
	case id == "npu_throughput" && d.marker == "NPU_THROUGHPUT_OK":
		return "应用确认吞吐测试完成"
	case id == "pet-sort" && d.marker == "PET_SORT_OK":
		var report struct {
			Output struct {
				US int64 `json:"run_duration_us"`
			}
		}
		if b, e := os.ReadFile(filepath.Join(dir, "pet_sort_result.json")); e == nil && json.Unmarshal(b, &report) == nil && report.Output.US > 0 {
			return fmt.Sprintf("应用报告 RKNN 推理耗时 %.3f ms", float64(report.Output.US)/1000)
		}
		return "应用报告分类完成"
	}
	return ""
}
