# WED-23588 Device Runtime

[English](README.en.md) · [WED-23588 板卡](../wec-23588.md)

板卡包中的 `runtime/` 是设备服务和研智 enabled by EvoVerse 页面的共同源目录。板卡显示名是 WED-23588，既有 Catalog、工程和 BSP 关联键为 `wec-23588`。服务启动时检查设备树的 `wed-23588` 和 `rockchip,rk3588`。解包不会自动启动程序或改变固件。

## 设计与文件归属

| 层次 | 文件与职责 |
|---|---|
| 设备采集 | [sample.go](sample.go)、[board.go](board.go)、[rkmon 解析器](internal/collect/parse.go) 读取 procfs、sysfs 和可访问的 debugfs。缺失数据保留为空，不开启驱动统计。 |
| 运行控制 | [jobs.go](jobs.go) 通过 systemd 临时服务执行 [应用清单](wed-apps.json)，按运行编号停止任务，记录进程组、当前和曾打开的设备以及全板峰值。 |
| 服务 | [main.go](main.go) 使用 Go embed 将 web 和应用清单编入 [Linux ARM64 程序](bin/linux-arm64/evoverse-runtime)，提供状态接口和受限启停入口。 |
| 页面 | [HTML](web/index.html)、[样式](web/style.css)、[交互和 SVG 布局](web/app.js)、[器件表](web/parts.json)、[研智标识](web/yanzhi.png)。浏览器离线工作，无外部 CDN。 |
| 验证 | [服务测试](main_test.go)、[解析测试](internal/collect/parse_test.go) 和 [程序校验和](SHA256SUMS)。 |

浏览器通过概览、板卡、RK3588、应用、系统五个视图使用同一份状态。运行时采集间隔约 220 ms，页面约 300 ms 刷新。空闲时约 1 秒。短推理可能落在驱动整数统计精度以下，图像分类、宠物分类和推理吞吐分别读取应用成功标记。宠物分类另读取本次 RKNN 耗时。未观测到非零负载不代表未执行推理。

## 从板卡包启动

将解包后的 runtime 目录复制到目标板，在该目录执行以下命令。只读查看不要求安装样例应用。若更换地址，请将示例 IP 换成实际值。

```sh
sha256sum -c SHA256SUMS
chmod 755 bin/linux-arm64/evoverse-runtime
./bin/linux-arm64/evoverse-runtime -listen 192.168.100.149:8358 -viewer 192.168.100.239 -read-lan
```

如需复现当前实板的免令牌模式，先结束上面的只读服务，再按文末说明启动。应用卡片引用已安装的应用、Python 环境和 Rockchip 多媒体库，板卡包不复制客户应用及其数据。没有对应版本的应用时，卡片不能成功启动。此包不含访问令牌、私钥和运行记录。板端验证不代表新 BSP 已通过启动验证。

## WED-23588 已部署应用

板上有 /data/evoverse/apps/<名称>/<版本目录>，没有 Target Agent。独立的 -board-apps 模式按 wed-apps.json 中固定的 38 个入口运行。版本取自首次调查时各目录的修改时间排序，启动时只使用该固定版本。校验入口 SHA-256，不保证整个依赖树完整性。应用更新需要重新核对清单并构建。仅适用于可信的板端物料与隔离测试网。应用以 systemd 临时服务运行，使用 root 身份、空 capability 集、只读系统目录和独立工作副本。禁止对外网开放，HTTP 明文传输。每次仅允许一个受管任务，最长 300 秒。任务结束删除工作副本，运行时报告不会覆盖交付目录。冷库服务使用私有网络，原始报文等需要额外权限的功能可能被系统拒绝。

在已验证的板端，以管理员身份准备仅本机可读的会话令牌。以下示例仅用于新会话，不要覆盖正在使用的令牌。

```sh
umask 077
mkdir -p /run/wed-jobs
test ! -e /run/wed-control.key && head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n' >/run/wed-control.key
./bin/linux-arm64/evoverse-runtime -listen 192.168.100.149:8358 -viewer 192.168.100.239 -board-apps
```

在浏览器应用页输入通过可信设备通道取得的令牌。点击启动自动转到芯片图，可在图或卡片停止本次任务。令牌只用于本次机器会话，不随包提供。停用前先停止当前应用，再停止服务，撤销令牌。此模式不提供 JPEG 预览。

箭头来自清单中的预期方向，不代表总线实测。任务运行时动画生效。进程组对应 systemd cgroup，CPU 时间为累计值，内存为采样值。当前设备取自采样瞬间进程打开的文件描述符。历史记录保留已见设备和同一窗口内的全板负载峰值，短任务可能没有采样。不能据此把全板负载归因于单个应用。应用列表每次会话记录各卡片的最后退出状态。返回码 0 不保证硬件路径验收通过。

## 可选 Target Agent 接口

只有在已装 /usr/bin/evoverse-target-agent 且应用、模型已按其协议部署时才考虑启用。仅限回环，设置 EVOVERSE_TOKEN 为至少 24 字符的随机令牌，传入 -apps /path/to/apps.json。配置是由管理员维护的数组，每项含 Name、App、Model，后两项均为 sha256: 后跟 64 位小写十六进制摘要。不要与其他启动器并发使用。页面不会自动执行发现的目录。预览要求已登记运行中的应用将 JPEG 原子更新到 /run/evoverse/<App摘要>.jpg，3 秒过期。当前实板未装 Agent，该模式未做端到端验证。

## 构建与来源

在模块根目录使用 Go 1.22+ 执行 go test ./... 和 go vet ./...，再交叉构建。

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/linux-arm64/evoverse-runtime .
sha256sum bin/linux-arm64/evoverse-runtime > SHA256SUMS
```

internal/collect 复用 https://github.com/isac322/rkmon 的 parse.go、types.go、parse_test.go，提交 069eaa6a16e5a20c00726bbe2111f95558458df7。保留 MIT LICENSE，分发程序必须同时附带其版权和许可证。未引入上游改变性能策略或写入 load_interval 的逻辑。

## 同网段只读浏览
启动参数追加 -read-lan 可让监听地址所属的 IPv4 子网浏览页面和状态。-viewer 仍指定唯一可携令牌控制的电脑。仅在可信隔离网启用，应用清单和运行状态将对该网段可见。直接打开 /?apps=NPU 查看三个自带图片的 NPU 应用。即时 0% 不能排除短时推理，应用回执与负载分别呈现。

## 当前实板使用的局域网直接控制模式

在可信隔离网，管理员可执行以下命令，无需配对、指定 viewer 或提供令牌。上文的令牌和只读限制仅适用于其他模式。

```sh
mkdir -p /run/wed-jobs
./bin/linux-arm64/evoverse-runtime -listen 192.168.100.149:8358 -board-apps -open-lan
```

浏览器访问 http://192.168.100.149:8358/?apps= 即可直接启停应用。监听网卡同一 IPv4 子网的任何用户均可控制，包括停止他人的任务。请勿映射到公网。仍仅允许已登记的应用，限制同源请求及运行编号。
