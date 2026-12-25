---
kind: carrier
id: rk3588j-evm
belongs_to_board: ws-e2
---

[English](rk3588j-evm.en.md) | 中文

# RK3588J EVM — WS-E2 载板（TJ375_RK3588J_EVM）说明文档

易灵思 **TJ375_RK3588J_EVM** 评估底板（原理图 V01，25 页，2026-09-21，
sha256 `33B139DA…`），经 4× ADF6-80-03.5-L-4-2-A-TR BTB 连接器承载
**WS-E2 核心模组**（TJ375 FPGA + RK3588）。载板物料由 2026-12-07 战役从
原理图重新生成：`board.yaml`（kind=carrier, parent_module=ws-e2）、
`hardware.yaml`、`pinout/rk3588.csv`（carrier 边界视图）、
`platform-material.json` 与 `jackets/stage0/`。

## 1. BTB 配对（载板侧无位号）

| 载板连接器 | 页 | 配对模组连接器 | 携带信号 |
|---|---|---|---|
| BTB_CONNECTOR_0_1 | p23 | SOM U13A/B + U14A/B（RK3588 BTB） | GPIOB/TYPEC/GPIOL/PCIE20_0-2/HDMI1_TX/HDMI_RX/RK_GMAC1/RK_QSE0-1/RK_I2C/RK_UART/RK_I2S0/USB20_HOST/RK_SDMMC0 等 |
| BTB_CONNECTOR_2_3 | p24 | SOM U9A/B + U12A/B（TJ375 BTB） | GPIOT/GPIOR/Q1-Q3 SERDES + RK3588 HDMI0/eDP0 TX 数据对 |

## 2. RK3588 侧外设（经 BTB 0_1）

| 外设 | 器件/连接器 | 页 | 说明 |
|---|---|---|---|
| 调试串口 | FT232RL-REEL-S（U15）+ MAX3232IPWR | p4 | UART2 M0 debug；RS232/RS485/UART7/8 |
| TF 卡 | LCK-TF-01AH1809-YLG（J6） | p5 | SDMMC0 + DET |
| 看门狗 | SGM820B-3.0XTDB8G/TR | p5 | WDT |
| 音频 | ES8388（U23） | p6 | I2S0（MCLK/LRCK/SCLK/SDI0/SDO0） |
| MIPI 摄像头 | QSE0/1 端口 | p7 | RK_QSE0/1（EN/SCL/SDA/MCLK） |
| HDMI | TX0/TX1/RX 端口 | p8 | HDMI0/eDP0（数据对走 BTB 2_3）、HDMI1/eDP1（走 BTB 0_1）、HDMI_RX |
| USB | TypeC0/1（USB3）+ USB2 HOST×2 | p9 | TYPEC0/1 OTG + USB20_HOST0/1 |
| 以太网 | RTL8111HS + YT6801SH + RJ45 | p10 | GMAC1 RGMII 14 网（3V3）；YT6801 走 PCIe |
| PCIe/M.2/SATA | PCIE20_0/1/2 + PCIE30_PORT0/1 | p11 | combo_mux0/1/2 + PCIE30（经模组 TJ375 Q0） |

## 3. TJ375 侧外设（经 BTB 2_3 + 板上）

| 外设 | 器件/连接器 | 页 | 说明 |
|---|---|---|---|
| 调试/JTAG | FT4232HL-REEL（U48） | p13 | JTAG TJ_RSICV_*；FT_CRESET_N/FT_VQPS_EN（CRESET_N 载板驱动） |
| CAN-FD/RS485/RS232 | TJA1051T/3/1J ×2、CMT83085 | p4/p14 | 工业 总线 |
| eMMC | FEMDRW032G-88A19（U61A） | p15 | TJ375 配置 eMMC 32GB，终接 TJ_eMMC_* |
| MIPI/HS_LVDS | QSE3/4 + HS_LVDS1 端口 | p16 | TJ_HS_LVDS0/1（GPIOB 球对）+ TJ_HS_MIPI2（GPIOT 37-47） |
| SFP+ | G72SK210C01（CON8）×2 | p17 | Q1 SERDES（TJ_SFP0/1_RXP/N+TXP/N） |
| SDI 12G | SMBus 0x2c/0x1c | p18 | Q1 SERDES（TJ_SDI0/1） |
| EtherCAT | LAN9252I/PT | p19 | TJ375 industrial ETH |
| FMC | FMCA HPC | p20 | Q2/Q3 SERDES（FMCA_DP0-7 + GBTCLK0/1） |
| IO 扩展 | XL9555 | p21 | LEVEL SHIFTER 区 |
| 电源 | TPS548A28RWWR×2 / TPS568230RJER / TPS562211DRLR×2 / TPS56528DDAR | p22 | 12V_IN；SOM_PWR_GOOD |

## 4. 电源轨与 banks（视觉复核 p22/p23）

0R 链接块：BL0/BL3/TR0/TL0 = TJ_VCC_QSE（P10 跳线 3V3|1V8，默认 3V3）；
BL1/BL2/TL1-5/TR1-3/TR5/BR1/BR3/BR4 = VCC_3V3；2A/2B/2C = FMC_VADJ
（P9 跳线 NC=1.8V）；2E/4D = VCC_1V8；**2D = VCC_1V2（1.2V，唯一 override）**。
模组 banks.isf：`boards/ws-e2/constraints/ws-e2.banks.isf`。

## 5. 保留资产与记录（上一战役交付，BSP/执行记录）

- `baselines/ws-e2-rk3588j-minimal/`：已验证固件基线（build-ready 2026-09-24）。
- `bsp/`：BSP 交付（manifest.json = Adapter 资格判定输入；源锁在
  evoverse-rockchip-platform `bsp/ws-e2/bsp-source-lock.json`）。
- `platforms/environment/` + `platforms/rk3588/platform-development.json`：
  环境执行记录（receipt b8f5dda5 时代）。
- `reference-projects/rk3588/minimal-linux/`。

## 6. 资格状态（诚实边界）

载板物料 2026-12-07 重新生成，生成链全 GENERATED；interface-coverage.json
为重新播种的 UNVERIFIED 缺口清单（硬件/固件测试 NOT_RUN）。载板不携带
hardware PASS 声明。

## 7. 文档

- 生成手册：`docs/generated/board-manual.md`
- 模组页：[ws-e2](../../ws-e2.md)
