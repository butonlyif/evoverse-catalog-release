---
ws_manifest_version: 2
kind: jacket
id: stage0
display_name: WS E2 rk3588j-evm Stage-0 Skeleton
version: 1.0.0
status: active
belongs_to_board: ws-e2
delivery: project-snapshot
project_file: rk3588j-evm-stage0.xml
---

[English](stage0.en.md) | 中文

# Stage-0 — ws-e2/rk3588j-evm 骨架工程

`stage0` 是 EvoVerse SDK 为 [ws-e2](../../../ws-e2.md)（TBS2009_SOM_NOR 模组 + TJ375_RK3588J_EVM 载板）生成的最小可运行工程：FPGA（TJ375N1156X）LED 闪烁设计，只占用时钟、复位、LED 三类骨架信号，用于打通「工程生成 → 综合 → 布局布线 → 烧录 → 板上观察」的完整链路。

## 硬件资源占用

| 信号 | 方向 | 管脚 | 电平 | 板上资源 |
|---|---|---|---|---|
| `clk_50m` | in | M10 | 3.3 V LVCMOS | 板载系统时钟 |
| `arst_n` | in | F2 | 1.8 V LVCMOS | 低有效复位 |
| `led_user` | out | K1 | 1.8 V LVCMOS | 用户 LED |

管脚解析自模组 pin map（[pinout/fpga.csv](../../../pinout/fpga.csv)，SOM↔载板 BTB endpoint 映射）；电平与 bank 电压来自模块级 [constraints/ws-e2.banks.isf](../../../constraints/ws-e2.banks.isf)（载板轨读图：2A/2B/2C=FMC_VADJ 1.8V 默认，2D=1.2V，BL/TL/TR=3.3V）。

## 设计说明

`rtl/top.v`（顶层 `rk3588j_evm_stage0`）为纯同步单域逻辑：24 位计数器在 `clk_50m` 上升沿计数，`arst_n` 异步清零，`cnt[23]` 驱动 `led_user`（50 MHz 下约 0.34 s 闪烁周期）。无 PLL、无其他 IP 依赖，是验证模组+载板 FPGA 链路健康状态的最小负载。

## 文件清单与生成方式

```text
stage0/
├── rtl/top.v                              # 骨架 RTL（自动生成）
├── constraints/
│   ├── rk3588j_evm_stage0.pins.isf        # 管脚与 bank 电压（自动生成）
│   └── rk3588j_evm_stage0.sdc             # 主时钟约束（自动生成）
└── rk3588j-evm-stage0.xml                 # Efinity 2026.1 工程（自动生成）
```

全部文件由 SDK 从模组 pin map 生成，**不要手工编辑**。时序约束仅声明主时钟：`create_clock -name clk_50m -period 20.000 [get_ports clk_50m]`。

如需调整管脚，应修改板卡 pin map 后重新生成；如需承载真实功能，请新建 jacket，而不是修改 stage0。

## 引导（bootstrap）状态与 peri.xml

本 jacket 当前处于 **PT 引导前状态**：仓库内不携带 `rk3588j-evm-stage0.peri.xml`（Interface Designer 数据库，由首次 Efinity 构建按 §15 引导仪式生成）。首次编译时 ISF 会被统一流程导入并产生该文件；引导编译 + 重放编译两连 PASS 后才算 ISF 验收（含 `cli/import_gpio.bat --dry-run`）。bank 电压的读图修正（2D=1.2V）已写入 ISF，旧 PT 数据库（2026-10-15 生成，2D 仍为 1.8V）已随 2026-12-07 重生成废弃。

## 编译与烧录

1. 使用 Efinity 2026.1 打开 `rk3588j-evm-stage0.xml`（器件 TJ375N1156X，timing model C4）。
2. 依次执行 Synthesis → Place & Route → Generate Bitstream。
3. 烧录后上电，观察到用户 LED 周期性闪烁即为通过；若 LED 不亮，优先核对 1.8 V bank 电平设置与复位极性。
