[English](README.en.md) | 中文

# tj375n1156x_oob — 官方 Out-of-Box 参考设计

TJ375N1156X devkit 的官方 out-of-box 参考设计（PCIe endpoint 方向），以原样入库作为
bitstream 级权威参考物料。

## 目录内容

| 路径 | 内容 |
|---|---|
| `hardware/tj375n1156x_oob.xml` | Efinity 工程 XML（`enf_proj` namespace） |
| `hardware/tj375n1156x_oob.peri.xml` | PT 接口设计数据库（Efinity PT 工具产出，工程源文件） |
| `hardware/tj375n1156x_oob.pt.sdc` | 顶层时序约束 |
| `hardware/pcie_top.v` / `hardware/debug_top.v` | 参考设计 RTL（PCIe endpoint + debug 变体） |
| `hardware/debug_profile.json` | Debug profile |
| `hardware/bitstream/` | 预构建 bitstream（`.bit` / `.hex`） |
| `scripts-driver/` | 板上驱动三变体：`c-code-sysfs` / `linux-kernel-mod` / `python-script`（含各自 LICENSE） |

## 证据边界

- 本 demo 为**官方原样参考物料**：工程可编译性、bitstream 功能与 PCIe 链路均以官方
  发布态为准；catalog 未对 bitstream 做独立复测（无板复测 NOT_RUN）。
- `hardware/bitstream/` 为入库的大体积二进制（约 22.6MB）——与「catalog 不存常规完整
  Image」的原则存在张力，保留/瘦身裁决归 migration P5。
- 驱动脚本为外部来源物料，按仓库规则视为不可信输入，使用前须自行评审与验证。
