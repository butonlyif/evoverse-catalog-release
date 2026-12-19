---
ws_manifest_version: 2
kind: jacket
id: stage0
display_name: TJ375N1156X DevKit Stage-0 Skeleton
version: 1.0.0
status: active
belongs_to_board: tj375n1156x-devkit
delivery: project-snapshot
project_file: tj375n1156x-devkit-stage0.xml
---

[English](stage0.en.md) | 中文

# Stage-0 — tj375n1156x-devkit 骨架工程

`stage0` 是 EvoVerse SDK 为 [tj375n1156x-devkit](../../tj375n1156x-devkit.md) 独立板生成的最小可运行工程：一个 LED 闪烁设计，只占用时钟、复位、LED 三类骨架信号，用于打通「工程生成 → 综合 → 布局布线 → 烧录 → 板上观察」的完整链路。

## 硬件资源占用

| 信号 | 方向 | 管脚 | 电平 | 板上资源 |
|---|---|---|---|---|
| `pll_refclk` | in | L25 | 3.3 V LVCMOS | 板载 100 MHz 晶振（PLL 参考时钟） |
| `clk_50m` | in | —（PLL CLKOUT0） | — | PLL_TR2 输出，50 MHz 系统时钟 |
| `arst_n` | in | U4 | 1.8 V LVCMOS | 低有效复位按键 |
| `led_user` | out | N6 | 1.8 V LVCMOS | 用户 LED |

板载晶振落在 PLLIN 专用引脚 L25（bank TR2），无法直接上 GCLK 网络，故由 `pll_inst1`（PLL_TR2，M=4 / N=1 / O=2 / CLKOUT0_DIV=4）将 100 MHz 参考时钟分频为 50 MHz 的 `clk_50m`；RTL 端口上的 `syn_peri_port = 0` 阻止 map 把 PLL 输出误判为外部 GPIO。管脚来自板卡 pin map 的自动解析。

## 设计说明

`rtl/top.v`（顶层 `tj375n1156x_devkit_stage0`）为纯同步单域逻辑：

- 24 位计数器在 `clk_50m` 上升沿计数，`arst_n` 异步清零；
- 计数器最高位 `cnt[23]` 直接驱动 `led_user`，50 MHz 下约 0.336 s 完成一个闪烁周期（约 2.98 Hz）。

除 PLL（硬 IP，在 ISF 中例化）外无其他 IP 依赖，是验证板卡健康状态的最小负载。

## 文件清单与生成方式

```text
stage0/
├── rtl/top.v                              # 骨架 RTL（自动生成）
├── constraints/
│   ├── tj375n1156x_devkit_stage0.pins.isf # 管脚、bank 电压与 PLL（自动生成）
│   └── tj375n1156x_devkit_stage0.sdc      # 主时钟约束（自动生成）
├── tj375n1156x-devkit-stage0.xml          # Efinity 2026.1 工程（自动生成）
└── tj375n1156x-devkit-stage0.peri.xml     # Interface Designer 数据库（生成物）
```

全部文件由 SDK 从板卡 pin map 生成，**不要手工编辑**。时序约束仅声明主时钟：`create_clock -name clk_50m -period 20.000 [get_ports clk_50m]`。

如需调整管脚，应修改板卡 pin map 后重新生成；如需承载真实功能，请新建 jacket，而不是修改 stage0。

## 编译与烧录

1. 使用 Efinity 2026.1 打开 `tj375n1156x-devkit-stage0.xml`（器件 TJ375N1156X）。
2. 依次执行 Synthesis → Place & Route → Generate Bitstream。
3. 烧录后上电，观察到用户 LED 周期性闪烁即为通过；若 LED 不亮，优先核对 bank TR2（3.3 V）与 bank 4B（1.8 V）电平、PLL 锁定与复位极性。
