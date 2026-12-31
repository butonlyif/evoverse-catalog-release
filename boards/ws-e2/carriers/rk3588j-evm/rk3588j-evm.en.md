---
kind: carrier
id: rk3588j-evm
belongs_to_board: ws-e2
---

[中文](rk3588j-evm.md) | English

# RK3588J EVM — WS-E2 carrier (TJ375_RK3588J_EVM) documentation

Elitestek **TJ375_RK3588J_EVM** evaluation baseboard (schematic V01, 25
sheets, 2026-09-21, sha256 `33B139DA…`), hosting the **WS-E2 core module**
(TJ375 FPGA + RK3588) through 4× ADF6-80-03.5-L-4-2-A-TR BTB connectors.
Carrier material regenerated from the schematic by the 2026-12-07 campaign:
`board.yaml` (kind=carrier, parent_module=ws-e2), `hardware.yaml`,
`pinout/rk3588.csv` (carrier-boundary view), `platform-material.json` and
`jackets/stage0/`.

## 1. BTB pairing (carrier side has no designators)

| Carrier connector | Sheet | Module counterpart | Signals |
|---|---|---|---|
| BTB_CONNECTOR_0_1 | p23 | SOM U13A/B + U14A/B (RK3588 BTB) | GPIOB/TYPEC/GPIOL/PCIE20_0-2/HDMI1_TX/HDMI_RX/RK_GMAC1/RK_QSE0-1/RK_I2C/RK_UART/RK_I2S0/USB20_HOST/RK_SDMMC0 |
| BTB_CONNECTOR_2_3 | p24 | SOM U9A/B + U12A/B (TJ375 BTB) | GPIOT/GPIOR/Q1-Q3 SERDES + RK3588 HDMI0/eDP0 TX data pairs |

## 2. RK3588-side peripherals (via BTB 0_1)

| Peripheral | Device / connector | Sheet | Notes |
|---|---|---|---|
| Debug UART | FT232RL-REEL-S (U15) + MAX3232IPWR | p4 | UART2 M0 debug; RS232/RS485/UART7/8 |
| TF card | LCK-TF-01AH1809-YLG (J6) | p5 | SDMMC0 + DET |
| Watchdog | SGM820B-3.0XTDB8G/TR | p5 | WDT |
| Audio | ES8388 (U23) | p6 | I2S0 (MCLK/LRCK/SCLK/SDI0/SDO0) |
| MIPI cameras | QSE0/1 ports | p7 | RK_QSE0/1 (EN/SCL/SDA/MCLK) |
| HDMI | TX0/TX1/RX ports | p8 | HDMI0/eDP0 (data pairs via BTB 2_3), HDMI1/eDP1 (via BTB 0_1), HDMI_RX |
| USB | TypeC0/1 (USB3) + USB2 HOST×2 | p9 | TYPEC0/1 OTG + USB20_HOST0/1 |
| Ethernet | RTL8111HS + YT6801SH + RJ45 | p10 | GMAC1 RGMII 14 nets (3V3); YT6801 rides PCIe |
| PCIe/M.2/SATA | PCIE20_0/1/2 + PCIE30_PORT0/1 | p11 | combo_mux0/1/2 + PCIE30 (via module TJ375 Q0) |

## 3. TJ375-side peripherals (via BTB 2_3 + on-board)

| Peripheral | Device / connector | Sheet | Notes |
|---|---|---|---|
| Debug/JTAG | FT4232HL-REEL (U48) | p13 | JTAG TJ_RSICV_*; FT_CRESET_N/FT_VQPS_EN (carrier-driven CRESET_N) |
| CAN-FD/RS485/RS232 | TJA1051T/3/1J ×2, CMT83085 | p4/p14 | industrial buses |
| eMMC | FEMDRW032G-88A19 (U61A) | p15 | TJ375 config eMMC 32GB, terminates TJ_eMMC_* |
| MIPI/HS_LVDS | QSE3/4 + HS_LVDS1 ports | p16 | TJ_HS_LVDS0/1 (GPIOB pairs) + TJ_HS_MIPI2 (GPIOT 37-47) |
| SFP+ | G72SK210C01 (CON8) ×2 | p17 | Q1 SERDES (TJ_SFP0/1_RXP/N+TXP/N) |
| SDI 12G | SMBus 0x2c/0x1c | p18 | Q1 SERDES (TJ_SDI0/1) |
| EtherCAT | LAN9252I/PT | p19 | TJ375 industrial ETH |
| FMC | FMCA HPC | p20 | Q2/Q3 SERDES (FMCA_DP0-7 + GBTCLK0/1) |
| IO expander | XL9555 | p21 | LEVEL SHIFTER region |
| Power | TPS548A28RWWR×2 / TPS568230RJER / TPS562211DRLR×2 / TPS56528DDAR | p22 | 12V_IN; SOM_PWR_GOOD |

## 4. Rails and banks (visual re-read p22/p23)

0R junction block: BL0/BL3/TR0/TL0 = TJ_VCC_QSE (P10 jumper 3V3|1V8, default
3V3); BL1/BL2/TL1-5/TR1-3/TR5/BR1/BR3/BR4 = VCC_3V3; 2A/2B/2C = FMC_VADJ
(P9 jumper NC=1.8V); 2E/4D = VCC_1V8; **2D = VCC_1V2 (1.2V, the only
override)**. Module banks file: `boards/ws-e2/constraints/ws-e2.banks.isf`.

## 5. Preserved assets and records (previous campaign delivery, BSP/execution records)

- `baselines/ws-e2-rk3588j-minimal/`: verified firmware baseline
  (build-ready 2026-09-24).
- `bsp/`: BSP delivery (manifest.json = Adapter qualification input; source
  lock in evoverse-rockchip-platform `bsp/ws-e2/bsp-source-lock.json`).
- `platforms/environment/` + `platforms/rk3588/platform-development.json`:
  environment execution records (receipt b8f5dda5 era).
- `reference-projects/rk3588/minimal-linux/`.

## 6. Qualification status (honest boundary)

Carrier material regenerated 2026-12-07, full chain GENERATED;
interface-coverage.json is a freshly seeded UNVERIFIED gap list (hardware /
firmware tests NOT_RUN). The carrier carries no hardware PASS claim.

## 7. Documents

- Generated manual: `docs/generated/board-manual.md`
- Module page: [ws-e2](../../ws-e2.en.md)
