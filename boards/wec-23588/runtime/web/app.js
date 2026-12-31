"use strict";
const $ = (id) => document.getElementById(id);
let state = {},
  values = {},
  historyData = {},
  selected = "cpu",
  part = "rk3588",
  parts = {},
  lastStamp = "",
  changed = 0;
const modules = [
  ["cpu", "CPU"],
  ["gpu", "Mali-G610"],
  ["npu", "NPU"],
  ["mem", "内存"],
  ["temp", "最高温度"],
  ...Array.from({ length: 8 }, (_, i) => [
    "cpu" + i,
    (i < 4 ? "A55" : "A76") + " · " + i,
  ]),
  ...[0, 1, 2].map((i) => ["npu" + i, "NPU · " + i]),
  ["ddr", "DDR"],
  ["RGA", "RGA"],
  ["VPU", "VPU"],
  ["rkisp", "ISP"],
  ["rkcif", "CIF"],
  ["card", "显示"],
  ["PCIe", "PCIe"],
  ["MPP", "MPP"],
  ["PD", "电源域"],
  ["CLK", "时钟频率"],
  ["EN ", "时钟使能"],
  ["Rail", "供电电压"],
  ["VOP", "VOP2"],
  ["PWM", "风扇 PWM"],
  ["Cooling", "热管理"],
  ["eth", "以太网"],
];
const tiles = modules.slice(0, 5);
const colors = ["#1477da", "#755ad1", "#e8580c", "#0a9789", "#cb7528"];
function el(tag, txt, cls) {
  const node = document.createElement(tag);
  node.textContent = txt;
  if (cls) node.className = cls;
  return node;
}
function fmt(m) {
  if (!m) return "—";
  if (m.Unit === "power") return m.Value ? "开启" : "关闭";
  if (m.Unit === "link") return m.Value ? "已连接" : "未连接";
  return Number(m.Value.toFixed(2)) + " " + m.Unit;
}
function go(id) {
  for (const s of document.querySelectorAll("section")) s.hidden = s.id !== id;
  for (const b of document.querySelectorAll("nav button"))
    b.classList.toggle("active", b.dataset.to === id);
  document.querySelector("aside").hidden = id === "apps";
  if (id !== "apps") stopPreview();
  render();
  window.scrollTo(0, 0);
}
document
  .querySelectorAll("[data-to]")
  .forEach((b) => (b.onclick = () => go(b.dataset.to)));
function drawBoard() {
  const layout = [
    ["rk3588", "RK3588", 244, 96, 162, 148],
    ["rk806", "RK806", 104, 124, 80, 60],
    ["rk860-2", "RK860-2", 102, 208, 65, 36],
    ["rk860-3", "RK860-3", 102, 257, 65, 36],
    ["klm4g1fete-b041", "eMMC", 455, 105, 98, 73],
    ["es8311", "ES8311", 453, 219, 69, 43],
    ["ft232rl", "FT232RL", 326, 274, 78, 36],
    ["ip4294cz10-tbr", "IP4294", 200, 278, 73, 34],
    ["rtl8211f-cg-sw", "PHY", 105, 58, 68, 40],
    ["rtl8211f-cg-sw-p22", "PHY", 213, 42, 68, 40],
    ["sit3232e", "3232E", 562, 105, 58, 35],
    ["sit3485e", "3485E", 562, 149, 58, 35],
    ["con1", "CON1", 90, -3, 91, 48],
    ["con2", "CON2", 199, -3, 91, 38],
    ["hdmi", "HDMI", 325, -3, 78, 37],
    ["usb18-200s-r", "USB", 437, -3, 76, 46],
    ["91-usb01-270", "USB-C", 540, -3, 62, 35],
    ["dc-044a-25a", "DC", -4, 78, 57, 48],
    ["j13", "J13", -4, 160, 59, 76],
    ["kf2edgrm-3.5-2p", "2P", -4, 264, 58, 46],
    ["qfa1201p03ac", "QFA", 93, 333, 96, 30],
    ["qha1251p02ac", "QHA", 212, 333, 90, 30],
    ["qha1251p02ac-p27", "QHA", 328, 333, 90, 30],
    ["mirco-sim-klb-6p", "SIM", 459, 305, 79, 58],
    ["tf-15x15", "TF", 559, 289, 83, 74],
  ];
  for (const root of ["heroBoard", "largeBoard"]) {
    const metal = "metal" + root;
    let svg =
      '<svg viewBox="-14 -14 680 396" aria-label="WED-23588 逻辑布局"><defs><linearGradient id="' +
      metal +
      '" x2=".2" y2="1"><stop stop-color="#f9ffff"/><stop offset=".53" stop-color="#a1b1b9"/><stop offset="1" stop-color="#dce6eb"/></linearGradient></defs><rect y="7" width="652" height="360" rx="21" fill="#112b2a"/><rect width="652" height="360" rx="21" fill="#204746" stroke="#49756a" stroke-width="3"/>';
    for (let i = 0; i < 58; i++) {
      const x = 28 + i * 10,
        y = 18 + (i % 8) * 5;
      svg +=
        '<path fill="none" stroke="#539387" opacity=".43" d="M' +
        x +
        " " +
        y +
        "v" +
        (52 + (i % 4) * 12) +
        "L326 177 " +
        (655 - x) +
        ' 267v65"/>';
    }
    for (const x of [26, 626])
      for (const y of [24, 336])
        svg +=
          '<circle cx="' +
          x +
          '" cy="' +
          y +
          '" r="10" stroke="#d1b57a" stroke-width="6" fill="#122728"/>';
    for (let i = 0; i < 36; i++)
      svg +=
        '<rect x="' +
        (195 + (i % 3) * 10) +
        '" y="' +
        (116 + Math.floor(i / 3) * 11) +
        '" width="7" height="4" fill="#d9bc86"/>';
    layout.forEach(([id, label, x, y, w, h], i) => {
      const socket = i >= 12;
      svg +=
        '<g role="button" tabindex="0" data-id="' +
        id +
        '" transform="translate(' +
        x +
        " " +
        y +
        ')"><title>' +
        parts[id] +
        "</title>";
      if (!socket)
        for (let a = 5; a < w - 4; a += 7)
          svg +=
            '<path stroke="#cbb88d" stroke-width="3" d="M' +
            a +
            " -4v5 M" +
            a +
            " " +
            h +
            'v4"/>';
      svg +=
        '<rect rx="' +
        (i ? 4 : 11) +
        '" width="' +
        w +
        '" height="' +
        h +
        '" fill="' +
        (socket ? "url(#" + metal + ")" : "#18212a") +
        '" stroke="' +
        (i ? "#62797b" : "#a5c3ba") +
        '" stroke-width="2"/>';
      if (!i)
        svg +=
          '<text x="81" y="52" text-anchor="middle" fill="#acc1c4" font-size="15">Rockchip</text>';
      svg +=
        '<text text-anchor="middle" x="' +
        w / 2 +
        '" y="' +
        (h / 2 + (i ? 5 : 12)) +
        '" font-size="' +
        (i ? 13 : 27) +
        '" font-weight="600" fill="' +
        (socket ? "#24343c" : "#f6f9fc") +
        '">' +
        label +
        "</text></g>";
    });
    $(root).innerHTML = svg + "</svg>";
    $(root)
      .querySelectorAll("g")
      .forEach((g) => {
        g.onclick = () => choose(g.dataset.id);
        g.onkeydown = (e) => {
          if (e.key === "Enter") g.onclick();
        };
      });
  }
  for (const [id, name] of Object.entries(parts)) {
    const b = el("button", name);
    b.onclick = () => choose(id);
    $("parts").append(b);
  }
}
function choose(id) {
  part = id;
  go("board");
  document
    .querySelectorAll("g")
    .forEach((g) => g.classList.toggle("chosen", g.dataset.id === part));
}
$("zoom").onclick = () => $("largeBoard").classList.toggle("big");
function lines(target, entries) {
  $(target).replaceChildren(
    ...entries.map(([k, m]) => {
      const row = el("div", "", "line");
      row.append(el("span", k), el("b", fmt(m)), el("small", m.Source));
      return row;
    }),
  );
  if (!entries.length) $(target).append(el("p", "暂无有效采样"));
}
function matching(k) {
  return Object.entries(values).filter(
    ([key]) =>
      key.startsWith(k) ||
      (k === "temp" && key.startsWith("T ")) ||
      (k === "mem" && /total|CMA/.test(key)),
  );
}
for (const [i, [k, name]] of tiles.entries()) {
  const b = el("button", "", "card");
  b.onclick = () => {
    selected = k;
    go("soc");
  };
  b.append(el("small", name), el("b", "—"), el("div", ""));
  $("stats").append(b);
}
for (const [k, name] of modules) {
  const b = el("button", name);
  b.dataset.k = k;
  b.append(el("b", "—"), el("small", ""));
  b.onclick = () => {
    selected = k;
    render();
  };
  $("die").append(b);
}
function render() {
  $("identity").textContent = [
    state.Identity,
    state.Compatible,
    ...Object.entries(state.PHY || {}).map(([k, v]) => k + " · " + v),
  ]
    .filter(Boolean)
    .join(" / ");
  const refs = {
    con1: "eth0",
    con2: "eth1",
    "klm4g1fete-b041": "eMMC",
    hdmi: "card0-HDMI",
    rk806: "Rail vdd_gpu",
    "rk860-2": "Rail vdd_cpu_big0",
    "rk860-3": "Rail vdd_cpu_big1",
  };
  const net = [
    "eth0.link",
    "eth1.link",
    "PD npu",
    "PD gpu",
    "PD rga30",
    "card0-HDMI-A-1",
  ];
  $("quick").replaceChildren(
    ...net
      .filter((k) => values[k])
      .map((k) =>
        el(
          "span",
          k
            .replace(".link", "")
            .replace("card0-HDMI-A-1", "HDMI")
            .replace("PD ", "电源域 ") +
            " · " +
            fmt(values[k]),
        ),
      ),
  );
  for (const g of document.querySelectorAll("g[data-id]")) {
    const v =
      values[refs[g.dataset.id] + ".link"] ||
      values[refs[g.dataset.id] + "-A-1"];
    g.classList.toggle("linked", v?.Value === 1);
  }
  if (!$("home").hidden)
    tiles.forEach(([k], i) => {
      const b = $("stats").children[i],
        h = historyData[k] || [];
      b.children[1].textContent = fmt(values[k]);
      const max = k === "mem" ? values.total?.Value || 8 : 100;
      const points = h
        .map((v, j) =>
          [
            (j * 180) / Math.max(1, h.length - 1),
            43 - 40 * Math.min(v / max, 1),
          ].join(","),
        )
        .join(" ");
      b.lastChild.innerHTML =
        '<svg viewBox="0 0 180 46"><path d="M0 44H180" stroke="#e5eaf0"/><polyline fill="none" stroke="' +
        colors[i] +
        '" stroke-width="2.7" points="' +
        points +
        '"/></svg>';
    });
  if (!$("board").hidden) {
    $("part").textContent = parts[part] || part;
    const keys =
      part === "rk3588"
        ? tiles.map((x) => x[0])
        : refs[part]
          ? matching(refs[part]).map(([k]) => k)
          : [];
    $("partInfo").textContent =
      part === "rk3588"
        ? "主处理器"
        : keys.length
          ? state.PHY?.[refs[part]] || "关联链路或供电读数 · 不代表器件独立负载"
          : "Catalog 器件 · 暂无已核对的运行节点";
    $("related").replaceChildren(
      ...keys.map((k) => el("p", k + "　" + fmt(values[k]))),
    );
  }
  if (!$("soc").hidden) {
    for (const b of $("die").children) {
      const k = b.dataset.k,
        rows = matching(k);
      b.classList.toggle("active", k === selected);
      const loads = rows.filter(([, v]) => v.Unit === "%");
      const busy = loads.some(([, v]) => v.Value > 0);
      b.classList.toggle("busy", busy);
      const direct = state.Active && state.Job?.Open;
      b.classList.toggle(
        "opened",
        !!direct?.[k === "VPU" ? "MPP" : k.toUpperCase()],
      );
      b.children[0].textContent = values[k]
        ? fmt(values[k])
        : values[k + ".freq"]
          ? "负载 —"
          : rows.length
            ? rows.length + " 项"
            : "—";
      b.children[1].textContent = values[k + ".freq"]
        ? fmt(values[k + ".freq"])
        : "";
      if ((k === "RGA" || k === "VPU") && loads.length)
        b.children[0].textContent = loads
          .map(([, v]) => Math.round(v.Value) + "%")
          .join(" · ");
    }
    lines("details", matching(selected));
  }
  if (!$("system").hidden)
    lines(
      "table",
      Object.entries(values)
        .sort(([a], [b]) => a.localeCompare(b))
        .filter(([k, m]) =>
          (k + m.Source)
            .toLowerCase()
            .includes($("filter").value.toLowerCase()),
        ),
    );
}
$("filter").oninput = render;
let frameTimer, appKey;
function headers() {
  if (state.OpenLAN) return {};
  return { Authorization: "Bearer " + $("token").value };
}
function stopPreview() {
  clearInterval(frameTimer);
  frameTimer = null;
  URL.revokeObjectURL($("frame").src);
  $("frame").hidden = true;
  $("frame").removeAttribute("src");
  $("preview").textContent = "开始预览";
}
$("preview").onclick = () => {
  if (frameTimer) {
    stopPreview();
    return;
  }
  $("preview").textContent = "停止预览";
  let busy = false;
  const id = (frameTimer = setInterval(async () => {
    if (busy) return;
    busy = true;
    try {
      const r = await fetch("/api/frame", {
        headers: headers(),
        signal: AbortSignal.timeout(1500),
      });
      if (!r.ok) throw Error(r.status === 403 ? "预览未授权" : "暂无新画面");
      const blob = await r.blob();
      if (frameTimer !== id) return;
      URL.revokeObjectURL($("frame").src);
      $("frame").src = URL.createObjectURL(blob);
      $("frame").hidden = false;
      $("notice").textContent = "";
    } catch (e) {
      if (frameTimer === id) {
        $("frame").hidden = true;
        $("notice").textContent = e.message;
      }
    } finally {
      busy = false;
    }
  }, 200));
};
const entryToken = new URLSearchParams(location.hash.slice(1)).get("control");
if (entryToken) {
  history.replaceState(null, "", location.pathname);
  sessionStorage.setItem("wed-session", entryToken);
}
$("token").value = sessionStorage.getItem("wed-session") || "";
let jump = "",
  flowKey = "";
const risky = new Set([
  "nicrelay",
  "bus_sensor_scan",
  "bt_cmd_trigger",
  "camera-brightness",
  "can_capture",
  "serial-meter-bootlog",
  "usb.scanner-export",
  "audio-tone-check",
  "audio-db-alarm",
  "dualscreen",
  "gpu_dashboard",
  "evidence_clip",
  "usb-file-stats",
  "ssh-audit",
]);
async function operate(a, stop, b) {
  if (!state.OpenLAN && !$("token").value) {
    go("apps");
    $("token").focus();
    $("notice").textContent = "请从本机控制入口打开页面，或输入会话令牌";
    return;
  }
  if (
    !stop &&
    risky.has(a.App) &&
    !confirm("启动「" + a.Name + "」可能访问外设、网络或系统数据，确认运行？")
  )
    return;
  b.disabled = true;
  try {
    const r = await fetch("/api/" + (stop ? "stop" : "start") + "/" + a.App, {
      method: "POST",
      headers: { ...headers(), "X-Run-ID": state.Job?.ID || "" },
    });
    if (!r.ok) throw Error(await r.text());
    if (!stop && state.Managed) jump = a.App;
    $("notice").textContent = stop ? "停止请求已提交" : "启动请求已提交";
  } catch (e) {
    $("notice").textContent = e.message;
    $("flowError").textContent = e.message;
  } finally {
    b.disabled = false;
  }
}
function flow() {
  const j = state.Job,
    a = state.Apps?.find((x) => x.App === j?.App);
  $("flow").hidden = !a;
  if (!a) {
    flowKey = "";
    return;
  }
  if (jump === a.App) {
    jump = "";
    go("soc");
  }
  const live = state.Active === a.App;
  const current = Object.keys(j.Open || {});
  $("io").textContent = [
    j.CPUTimeMs != null ? "任务累计 CPU " + j.CPUTimeMs.toFixed(1) + " ms" : "",
    j.MemoryMiB != null ? "采样内存 " + j.MemoryMiB.toFixed(1) + " MiB" : "",
    current.length ? "当前设备 " + current.join(" · ") : "",
  ]
    .filter(Boolean)
    .join("　");
  const running = live && j.Phase === "运行中";
  if (flowKey !== j.ID) {
    flowKey = j.ID;
    $("flowError").textContent = "";
    $("track").replaceChildren(
      ...a.Flow.map((label) => {
        const node = el("div", "", "stage");
        node.append(el("b", label), el("small", ""));
        return node;
      }),
    );
    $("endRun").onclick = () => operate(a, true, $("endRun"));
  }
  $("flowName").textContent =
    a.Name + " · " + j.Phase + " · " + j.Elapsed.toFixed(1) + " s";
  $("endRun").hidden = !live || state.ReadOnly;
  $("inference").textContent = a.Flow.includes("NPU")
    ? [
        "输入 · 应用自带 RGB 图片",
        j.Inference,
        j.Peaks.npu > 0 ? "" : "未采到非零负载，短时推理可能低于驱动统计精度",
      ]
        .filter(Boolean)
        .join("　")
    : "";
  $("track").classList.toggle("running", running);
  const peaks = Object.entries(j.Peaks)
    .filter(
      ([k]) =>
        ["cpu", "gpu", "npu", "npu0", "npu1", "npu2"].includes(k) ||
        k.startsWith("RGA ") ||
        k.startsWith("VPU "),
    )
    .sort();
  $("peaks").textContent = peaks.length
    ? "运行窗口内全板峰值　" +
      peaks.map(([k, v]) => k + " " + Math.round(v) + "%").join("　")
    : "暂无运行窗口采样";
  const devices = Object.keys(j.Devices);
  $("deviceEvidence").textContent = devices.length
    ? "进程曾打开　" + devices.join(" · ")
    : "尚未捕获进程的加速设备句柄";
  for (const [i, node] of [...$("track").children].entries()) {
    const label = a.Flow[i].replace("?", ""),
      k = label.toLowerCase();
    const hw = label === "VENC" || label === "VDEC" ? "MPP" : label;
    const opened = running ? !!j.Open?.[hw] : !!j.Devices[hw];
    const matches = Object.entries(values).filter(
      ([id, m]) =>
        m.Unit === "%" &&
        (id === k ||
          id.startsWith(label + " ") ||
          (hw === "MPP" && id.startsWith("VPU ") && id.includes(k))),
    );
    const load = matches.length
      ? Math.max(...matches.map(([, m]) => m.Value))
      : null;
    node.classList.toggle("seen", opened);
    node.lastChild.textContent =
      running && load !== null
        ? "全板 " + Math.round(load) + "%"
        : opened
          ? hw + " 已打开"
          : "";
  }
}
function apps() {
  const list = state.Apps || [],
    active = list.find((a) => a.App === state.Active);
  $("summary").textContent =
    active?.Name ||
    (state.Demo
      ? "模拟模式 · 应用控制已关闭"
      : list.length
        ? list.length + " 个登记应用"
        : state.Inventory?.length
          ? state.Inventory.length + " 个应用目录 · 只读"
          : "未登记应用");
  $("message").textContent = state.Message || $("summary").textContent;
  $("auth").hidden = !list.length || state.ReadOnly || state.OpenLAN;
  $("preview").hidden = state.Managed || !active;
  $("filterApps").hidden = !list.length;
  $("access").textContent = state.OpenLAN
    ? "局域网直接控制 · 每次运行一个应用"
    : state.ReadOnly
      ? "局域网只读浏览"
      : state.Managed
        ? $("token").value
          ? "已载入控制令牌 · 每次运行一个应用"
          : "只读浏览 · 启停需要本机控制入口"
        : "";
  flow();
  const key = JSON.stringify([
    list,
    state.Active,
    state.Demo,
    state.Inventory,
    state.Processes,
    state.Job?.Phase,
    state.ReadOnly,
    state.OpenLAN,
    state.Results,
  ]);
  if (key === appKey) return;
  appKey = key;
  stopPreview();
  $("inventory").replaceChildren(
    ...(state.Inventory || [])
      .filter((n) => !list.some((a) => a.App === n))
      .map((name) => {
        const card = el("div", "");
        card.append(
          el("b", name),
          el(
            "small",
            state.Processes?.[name]
              ? "检测到关联进程"
              : "目录已发现 · 未登记控制",
          ),
        );
        return card;
      }),
  );
  $("list").replaceChildren(
    ...list.map((a) => {
      const live = active === a,
        last = state.Job?.App === a.App;
      const card = el("article", "", "appCard" + (live ? " liveCard" : ""));
      card.dataset.app = a.App;
      const bar = el("div", "", "row"),
        btn = el("button", live ? "停止" : "启动", live ? "red" : "blue");
      btn.disabled =
        (!!active && !live) || (!!state.Processes?.[a.App] && !live);
      btn.onclick = () => operate(a, live, btn);
      bar.append(
        el("b", a.Name),
        state.ReadOnly ? el("small", live ? "运行中" : "只读") : btn,
      );
      card.append(
        bar,
        el("small", a.App),
        el("p", a.Flow?.join(" → ") || "Target Agent"),
      );
      if (!last && state.Results?.[a.App])
        card.append(el("p", state.Results[a.App]));
      if (last) {
        if (state.Job.Inference) card.append(el("p", state.Job.Inference));
        const link = el("button", state.Job.Phase + " · 查看运行图 ›");
        link.onclick = () => go("soc");
        card.append(link);
      } else
        card.append(
          el(
            "small",
            state.Processes?.[a.App]
              ? "已有外部进程"
              : risky.has(a.App)
                ? "启动需确认外设或数据访问"
                : "已登记",
          ),
        );
      return card;
    }),
  );
  filterApps();
}
function filterApps() {
  const query = $("filterApps").value.trim().toLowerCase();
  for (const card of $("list").children)
    card.hidden = !card.textContent.toLowerCase().includes(query);
}
$("filterApps").oninput = filterApps;
async function poll() {
  try {
    const r = await fetch("/api/state", { signal: AbortSignal.timeout(2200) });
    if (!r.ok) throw Error();
    state = await r.json();
    if (!state.Values) throw Error();
    if (lastStamp !== state.At) {
      changed = Date.now();
      lastStamp = state.At;
      for (const [k] of tiles) {
        const val = state.Values[k]?.Value;
        historyData[k] =
          val == null ? [] : [...(historyData[k] || []), val].slice(-30);
      }
    }
    if (Date.now() - changed > 3500) throw Error();
    values = state.Values;
    $("status").textContent = state.Demo ? "模拟数据 · 非实板" : "● 实时采集";
    $("status").className = state.Demo ? "" : "live";
    $("time").textContent =
      (state.Demo ? "模拟生成 · " : "设备时间 · ") +
      new Date(state.At).toLocaleString() +
      (!state.Demo && Math.abs(Date.now() - Date.parse(state.At)) > 60000
        ? " · 设备时钟与本机不一致"
        : "");
  } catch {
    $("status").className = "";
    $("status").textContent = "采样中断";
    $("time").textContent = "等待重连";
    state = { Message: "服务不可用" };
    historyData = {};
    values = {};
    lastStamp = "";
  }
  render();
  apps();
  setTimeout(poll, state.Active ? 300 : 1000);
}
fetch("parts.json")
  .then((r) => r.json())
  .then((data) => {
    parts = data;
    drawBoard();
  });
const group = new URLSearchParams(location.search).get("apps");
for (const name of ["全部", "NPU", "RGA", "VENC", "VDEC"]) {
  const button = el("button", name);
  button.onclick = () => {
    $("filterApps").value = name === "全部" ? "" : name;
    filterApps();
  };
  $("categories").append(button);
}
$("filterApps").value = group || "";
go(entryToken || group !== null ? "apps" : "home");
poll();
