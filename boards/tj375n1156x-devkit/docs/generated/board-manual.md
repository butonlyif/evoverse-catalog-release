# TJ-Series TJ375 N1156X Development Board board manual

Revision `A1` · material `1.0.0` · composition `standalone`.

This combined manual presents the resolved product while preserving module and carrier facts as separate machine-owned layers.

## Architecture

```mermaid
flowchart LR
  n_fpga["fpga: Elitestek TJ375N1156X"]
  n_analog_switch_u22["analog-switch-u22: RS2166XC5"]
  n_analog_switch_u23["analog-switch-u23: RS2166XC5"]
  n_boot_switch_sw1["boot-switch-sw1: SS-12D11G5R"]
  n_clock_fanout_u16["clock-fanout-u16: LMK1C1104PWR"]
  n_clock_fanout_u17["clock-fanout-u17: LMK1C1104PWR"]
  n_clock_generator["clock-generator: Si5338A-CUSTOM"]
  n_debug_device["debug-device: FT4232H-56Q"]
  n_eeprom_u26["eeprom-u26: 93LC56BT-I/OT"]
  n_emmc_u15["emmc-u15: EMMC-H26M41208HPRI"]
  n_ethernet_jack["ethernet-jack: HR911130A"]
  n_ethernet_phy["ethernet-phy: RTL8211FI-CG"]
  n_fmc_a["fmc-a: FMC HPC"]
  n_fmc_b["fmc-b: FMC HPC"]
  n_fpga_u10["fpga-u10: TJ375N1156X"]
  n_jtag_header["jtag-header: CON 2X5"]
  n_level_shifter_u28["level-shifter-u28: SN74AXC8T245RJWR"]
  n_lpddr4_u19["lpddr4-u19: MT53E256M32D2"]
  n_lpddr4_u20["lpddr4-u20: MT53E256M32D2"]
  n_micro_sd["micro-sd: TF-01A"]
  n_nor_u13["nor-u13: GD25LB512MEYIGR"]
  n_nor_u14["nor-u14: GD25LB512MEYIGR"]
  n_pcie_edge["pcie-edge: PCIE_X4"]
  n_qse_p1["qse-p1: QSE-020-01-L-D-A-K-TR"]
  n_qse_p2["qse-p2: QSE-020-01-L-D-A-K-TR"]
  n_qse_p3["qse-p3: QSE-020-01-L-D-A-K-TR"]
  n_qse_p4["qse-p4: QSE-020-01-L-D-A-K-TR"]
  n_regulator_u1["regulator-u1: TPS548C26RXXR"]
  n_regulator_u2["regulator-u2: TPS56C230RJER"]
  n_regulator_u3["regulator-u3: TPS566238PRQFR"]
  n_regulator_u32["regulator-u32: TPBL9198-18BAPRN"]
  n_regulator_u4["regulator-u4: TPS566238PRQFR"]
  n_regulator_u5["regulator-u5: TPS566238PRQFR"]
  n_regulator_u6["regulator-u6: TPSM863257"]
  n_regulator_u7["regulator-u7: TPSM863257"]
  n_regulator_u8["regulator-u8: TPSM863257"]
  n_regulator_u9["regulator-u9: TPS566238PRQFR"]
  n_reset_controller_u12["reset-controller-u12: R3117K153C"]
  n_reset_switch_sw2["reset-switch-sw2: GT-TC048D-H025-L1"]
  n_sfp_j10["sfp-j10: 2170088-1"]
  n_sfp_j11["sfp-j11: 2170088-1"]
  n_sfp_j12["sfp-j12: 2170088-1"]
  n_sfp_j9["sfp-j9: 2170088-1"]
  n_temperature_sensor["temperature-sensor: DS18B20U"]
  n_usb_type_c["usb-type-c: TYPE_C_16PIN"]
  n_config_flash_0["config-flash-0"]
  n_config_flash_1["config-flash-1"]
  n_emmc_storage["emmc-storage"]
  n_lpddr4_0["lpddr4-0"]
  n_lpddr4_1["lpddr4-1"]
  n_config_done["config-done"]
  n_config_reset["config-reset"]
  n_jtag_chain["jtag-chain"]
  n_fpga_bank_4B_configuration_pins["fpga:bank 4B configuration pins"]
  n_U13_U14["U13/U14"]
  n_fpga_bank_4B_configuration_pins <-->|"SPI (configuration)"| n_U13_U14
  n_fpga_bank_4A["fpga:bank 4A"]
  n_U15["U15"]
  n_fpga_bank_4A <-->|"eMMC 5.1"| n_U15
  n_fpga_Q3___banks_2A_2B_2C["fpga:Q3 + banks 2A/2B/2C"]
  n_J14["J14"]
  n_fpga_Q3___banks_2A_2B_2C <-->|"FMC HPC (LA + transceiver)"| n_J14
  n_fpga_Q2["fpga:Q2"]
  n_J15["J15"]
  n_fpga_Q2 <-->|"FMC HPC (LA + transceiver)"| n_J15
  n_U25_FT4232H["U25:FT4232H"]
  n_fpga_bank_BR4___J16["fpga:bank BR4 + J16"]
  n_U25_FT4232H <-->|"JTAG"| n_fpga_bank_BR4___J16
  n_fpga_bank_TL1_TL5["fpga:bank TL1_TL5"]
  n_J4["J4"]
  n_fpga_bank_TL1_TL5 <-->|"SDIO"| n_J4
  n_fpga_Q0["fpga:Q0"]
  n_P5_edge_connector["P5:edge connector"]
  n_fpga_Q0 <-->|"PCIe Gen4 x4"| n_P5_edge_connector
  n_fpga_MIPI_hard_RX["fpga:MIPI hard RX"]
  n_P2_P4["P2/P4"]
  n_fpga_MIPI_hard_RX <-->|"MIPI D-PHY"| n_P2_P4
  n_fpga_MIPI_hard_TX["fpga:MIPI hard TX"]
  n_P1_P3["P1/P3"]
  n_fpga_MIPI_hard_TX <-->|"MIPI D-PHY"| n_P1_P3
  n_fpga_banks_BR0_BR1["fpga:banks BR0/BR1"]
  n_U29["U29"]
  n_fpga_banks_BR0_BR1 <-->|"RGMII"| n_U29
  n_fpga_Q1["fpga:Q1"]
  n_J9_J10_J11_J12_SFP__cages["J9/J10/J11/J12:SFP+ cages"]
  n_fpga_Q1 <-->|"SerDes"| n_J9_J10_J11_J12_SFP__cages
```

## Development targets

| Target | Type | Adapter | Exact device | State |
| --- | --- | --- | --- | --- |
| fpga | fpga | efinity | Elitestek TJ375N1156X | CONFIRMED |

## Pin coverage

| Target | Coverage | Evidence |
| --- | --- | --- |
| fpga | FUNCTIONAL_PINOUT_ONLY | pinout/fpga.csv |

## Hardware

Facts below are rendered once from the resolved module/carrier layers. Intermediate board-to-board connector positions are intentionally excluded.

| ID | Category/Purpose | Manufacturer | Part | State | Sources |
| --- | --- | --- | --- | --- | --- |
| analog-switch-u22 | analog_switch | — | RS2166XC5 | CONFIRMED | schematic-p15, schematic-p16 |
| analog-switch-u23 | analog_switch | — | RS2166XC5 | CONFIRMED | schematic-p15, schematic-p16 |
| boot-switch-sw1 | switch | — | SS-12D11G5R | CONFIRMED | schematic-p03, ug-p09 |
| clock-fanout-u16 | clock_fanout | Texas Instruments | LMK1C1104PWR | CONFIRMED | schematic-p10 |
| clock-fanout-u17 | clock_fanout | Texas Instruments | LMK1C1104PWR | CONFIRMED | schematic-p10 |
| clock-generator | clock_generator | Silicon Labs | Si5338A-CUSTOM | CONFIRMED | schematic-p10 |
| debug-device | debug_device | FTDI | FT4232H-56Q | CONFIRMED | schematic-p17, ug-p09, ug-p39 |
| eeprom-u26 | boot_device | Microchip | 93LC56BT-I/OT | CONFIRMED | schematic-p17 |
| emmc-u15 | emmc | SK hynix | EMMC-H26M41208HPRI | CONFIRMED | schematic-p05, ug-p11 |
| ethernet-jack | connector | — | HR911130A | CONFIRMED | schematic-p18 |
| ethernet-phy | ethernet_phy | Realtek | RTL8211FI-CG | CONFIRMED | schematic-p18, ug-p38, ug-p39 |
| fmc-a | connector | — | FMC HPC | CONFIRMED | schematic-p15, ug-p23 |
| fmc-b | connector | — | FMC HPC | CONFIRMED | schematic-p16, ug-p30 |
| fpga-u10 | fpga | Elitestek | TJ375N1156X | CONFIRMED | schematic-p04, schematic-p05, schematic-p06, schematic-p07, schematic-p08, schematic-p09, schematic-p10, schematic-p11, ug-p06, ug-p07, efinity-pinout-report |
| jtag-header | connector | — | CON 2X5 | CONFIRMED | schematic-p17, ug-p37 |
| level-shifter-u28 | level_shifter | Texas Instruments | SN74AXC8T245RJWR | CONFIRMED | schematic-p17 |
| lpddr4-u19 | lpddr | Micron | MT53E256M32D2 | CONFIRMED | schematic-p08, ug-p05 |
| lpddr4-u20 | lpddr | Micron | MT53E256M32D2 | CONFIRMED | schematic-p09, ug-p05 |
| micro-sd | connector | — | TF-01A | CONFIRMED | schematic-p07, ug-p19 |
| nor-u13 | nor | GigaDevice | GD25LB512MEYIGR | CONFIRMED | schematic-p05, ug-p09 |
| nor-u14 | nor | GigaDevice | GD25LB512MEYIGR | CONFIRMED | schematic-p05 |
| pcie-edge | connector | — | PCIE_X4 | CONFIRMED | schematic-p13, ug-p17 |
| qse-p1 | connector | — | QSE-020-01-L-D-A-K-TR | CONFIRMED | schematic-p06, ug-p13 |
| qse-p2 | connector | — | QSE-020-01-L-D-A-K-TR | CONFIRMED | schematic-p07, ug-p14 |
| qse-p3 | connector | — | QSE-020-01-L-D-A-K-TR | CONFIRMED | schematic-p06, ug-p15 |
| qse-p4 | connector | — | QSE-020-01-L-D-A-K-TR | CONFIRMED | schematic-p07, ug-p16 |
| regulator-u1 | regulator | Texas Instruments | TPS548C26RXXR | CONFIRMED | schematic-p03 |
| regulator-u2 | regulator | Texas Instruments | TPS56C230RJER | CONFIRMED | schematic-p03 |
| regulator-u3 | regulator | Texas Instruments | TPS566238PRQFR | CONFIRMED | schematic-p03 |
| regulator-u32 | supporting_ic | — | TPBL9198-18BAPRN | UNVERIFIED | schematic-p17 |
| regulator-u4 | regulator | Texas Instruments | TPS566238PRQFR | CONFIRMED | schematic-p03 |
| regulator-u5 | regulator | Texas Instruments | TPS566238PRQFR | CONFIRMED | schematic-p03 |
| regulator-u6 | regulator | Texas Instruments | TPSM863257 | CONFIRMED | schematic-p03 |
| regulator-u7 | regulator | Texas Instruments | TPSM863257 | CONFIRMED | schematic-p03 |
| regulator-u8 | regulator | Texas Instruments | TPSM863257 | CONFIRMED | schematic-p03 |
| regulator-u9 | regulator | Texas Instruments | TPS566238PRQFR | CONFIRMED | schematic-p03 |
| reset-controller-u12 | supporting_ic | — | R3117K153C | UNVERIFIED | schematic-p19 |
| reset-switch-sw2 | switch | — | GT-TC048D-H025-L1 | CONFIRMED | schematic-p03, ug-p09 |
| sfp-j10 | connector | — | 2170088-1 | CONFIRMED | schematic-p14, ug-p21 |
| sfp-j11 | connector | — | 2170088-1 | CONFIRMED | schematic-p14, ug-p21 |
| sfp-j12 | connector | — | 2170088-1 | CONFIRMED | schematic-p14, ug-p22 |
| sfp-j9 | connector | — | 2170088-1 | CONFIRMED | schematic-p14, ug-p20 |
| temperature-sensor | sensor | Analog Devices | DS18B20U | CONFIRMED | schematic-p19 |
| usb-type-c | connector | — | TYPE_C_16PIN | CONFIRMED | schematic-p17, ug-p39 |
| config-flash-0 | — | — | — | CONFIRMED | schematic-p05, ug-p09 |
| config-flash-1 | — | — | — | CONFIRMED | schematic-p05 |
| emmc-storage | — | — | — | CONFIRMED | schematic-p05, ug-p11 |
| lpddr4-0 | — | — | — | CONFIRMED | schematic-p08, ug-p05 |
| lpddr4-1 | — | — | — | CONFIRMED | schematic-p09, ug-p05 |
| config-done | — | — | — | CONFIRMED | ug-p09, schematic-p05 |
| config-reset | — | — | — | CONFIRMED | ug-p09, schematic-p05 |
| jtag-chain | — | — | — | CONFIRMED | schematic-p17, ug-p37 |
| configuration-modes | — | — | — | CONFIRMED | ug-p09 |
| ethernet | — | — | — | CONFIRMED | ug-p38, schematic-p18 |
| mipi-hard-rx | — | — | — | CONFIRMED | ug-p05, ug-p12 |
| mipi-hard-tx | — | — | — | CONFIRMED | ug-p05, ug-p12 |
| pcie-endpoint | — | — | — | CONFIRMED | schematic-p13, ug-p17, oob-peri-xml |
| serdes-quads | — | — | — | CONFIRMED | schematic-p10, ug-p20 |
| sfp-ports | — | — | — | CONFIRMED | schematic-p14, ug-p20 |
| user-buttons | — | — | — | CONFIRMED | ug-p40 |
| user-leds | — | — | — | CONFIRMED | ug-p39 |

## Device behaviors

Electrical behavior derived from the schematic topology (pull-up/pull-down,
driver stage, common-terminal rail). Use these facts when writing RTL and
constraints for buttons, switches, LEDs, displays, and other user-facing
devices.

| ID | Device type | Component | Active level | Segment type | Derivation (from schematic) | State | Sources |
| --- | --- | --- | --- | --- | --- | --- | --- |
| btn-user-0 | push_button | — | low | — | UG Table 44: SW3 on 4B_GPIOB_P_31 reads low when pressed; an internal pull-up must be enabled in Interface Designer. | CONFIRMED | ug-p40, schematic-p05 |
| btn-user-1 | push_button | — | low | — | UG Table 44: SW4 on 4B_GPIOB_P_32 reads low when pressed; an internal pull-up must be enabled in Interface Designer. | CONFIRMED | ug-p40, schematic-p05 |
| led-cdone | led | — | high | — | UG p9: CDONE (ball F2) drives LED8; it turns on when the FPGA enters user mode after successful configuration. | CONFIRMED | ug-p09, schematic-p05 |
| led-power-good | led | — | high | — | UG p9: the power-good LEDs (LED7) illuminate once all rails are stable; the LED is driven by board power sequencing, not by the FPGA. | CONFIRMED | ug-p09, schematic-p03 |
| led-user-0 | led | — | high | — | UG Table 43: LED1 on 4B_GPIOB_N_41 is active high; Efinity must configure the pin as an output. | CONFIRMED | ug-p39, schematic-p05 |
| led-user-1 | led | — | high | — | UG Table 43: LED2 on 4B_GPIOB_P_42 is active high. | CONFIRMED | ug-p39, schematic-p05 |
| led-user-2 | led | — | high | — | UG Table 43: LED3 on 4B_GPIOB_N_42 is active high. | CONFIRMED | ug-p39, schematic-p05 |
| led-user-3 | led | — | high | — | UG Table 43: LED4 on 4B_GPIOB_P_33 is active high. | CONFIRMED | ug-p39, schematic-p05 |
| led-user-4 | led | — | high | — | UG Table 43: LED5 on 4B_GPIOB_P_34 is active high. | CONFIRMED | ug-p39, schematic-p05 |
| led-user-5 | led | — | high | — | UG Table 43: LED6 on 4B_GPIOB_P_35 is active high. | CONFIRMED | ug-p39, schematic-p05 |

## Board interfaces

| ID | Protocol | Direction | Endpoints | State | Sources |
| --- | --- | --- | --- | --- | --- |
| configuration-spi | SPI (configuration) | INOUT | fpga:bank 4B configuration pins ↔ U13/U14 | CONFIRMED | ug-p09, schematic-p05 |
| emmc | eMMC 5.1 | INOUT | fpga:bank 4A ↔ U15 | CONFIRMED | schematic-p05, ug-p11 |
| fmc-a | FMC HPC (LA + transceiver) | INOUT | fpga:Q3 + banks 2A/2B/2C ↔ J14 | CONFIRMED | schematic-p15, ug-p23 |
| fmc-b | FMC HPC (LA + transceiver) | INOUT | fpga:Q2 ↔ J15 | CONFIRMED | schematic-p16, ug-p30 |
| jtag | JTAG | INOUT | U25:FT4232H ↔ fpga:bank BR4 + J16 | CONFIRMED | schematic-p17, ug-p37 |
| micro-sd | SDIO | INOUT | fpga:bank TL1_TL5 ↔ J4 | CONFIRMED | schematic-p07, ug-p19 |
| pcie-gen4-x4 | PCIe Gen4 x4 | INOUT | fpga:Q0 ↔ P5:edge connector | CONFIRMED | schematic-p10, schematic-p13, ug-p17, oob-peri-xml |
| qse-mipi-rx | MIPI D-PHY | IN | fpga:MIPI hard RX ↔ P2/P4 | CONFIRMED | schematic-p07, ug-p12, ug-p14, ug-p16 |
| qse-mipi-tx | MIPI D-PHY | OUT | fpga:MIPI hard TX ↔ P1/P3 | CONFIRMED | schematic-p06, ug-p12, ug-p13, ug-p15 |
| rgmii-ethernet | RGMII | INOUT | fpga:banks BR0/BR1 ↔ U29 | CONFIRMED | schematic-p18, ug-p38, ug-p39 |
| sfp-plus-x4 | SerDes | INOUT | fpga:Q1 ↔ J9/J10/J11/J12:SFP+ cages | CONFIRMED | schematic-p14, ug-p20, ug-p21, ug-p22 |

## Power

| ID | Voltage | Consumers | State | Sources |
| --- | --- | --- | --- | --- |
| vcc-12v | 12.0 V | U1, U2, U6, U7, U8 | CONFIRMED | schematic-p03, ug-p09 |
| vcc-5v | 5.0 V | board peripherals | CONFIRMED | schematic-p03, ug-p09 |
| vcc-3v3 | 3.3 V | VCCIO 3.3 V banks, FMC VADJ source, USB/JTAG | CONFIRMED | schematic-p03, ug-p09 |
| vcc-1v8 | 1.8 V | VCCIO 1.8 V banks, VCCAUX / VDDA_H, QSE / MIPI I/O | CONFIRMED | schematic-p03, ug-p09 |
| vcc-1v2 | 1.2 V | LPDDR4 VDD1 / VDD2 | CONFIRMED | schematic-p03, ug-p09 |
| vcc-1v1 | 1.1 V | VDDA_C / VDDA_D, DDR_VDDQ source | CONFIRMED | schematic-p03, ug-p09 |
| vcc-0v95 | 0.95 V | VCCA_BL/BR/TL/TR | CONFIRMED | schematic-p03, schematic-p11 |
| vcc-0v85 | 0.85 V | FPGA core, VDD_PLL, VCC_SERDES | CONFIRMED | schematic-p03, schematic-p11 |
| ddr-vddq | 1.1 V | LPDDR4 VDDQ | UNVERIFIED | schematic-p11 |
| vccio-qse | 1.8 V | BL1/BL3/TL0 VCCIO | CONFIRMED | schematic-p12, ug-p19, ug-p37 |
| vccio-mipi | 1.8 V | 4D VCCIO | CONFIRMED | schematic-p12, ug-p20, ug-p37 |
| vccio-bl0 | 1.8 V | BL0 VCCIO | CONFIRMED | schematic-p12, ug-p37 |
| fmc-vadj | 1.8 V | 2A/2B/2C VCCIO | CONFIRMED | schematic-p12, ug-p37 |
| vqps | 1.8 V | VQPS pin | CONFIRMED | schematic-p12, ug-p37 |

## Clocks

| ID | Frequency | Consumers | State | Sources |
| --- | --- | --- | --- | --- |
| clk-25m-0 | 25.0 MHz | MIPI2 PLL | CONFIRMED | ug-p10, schematic-p06 |
| clk-25m-1 | 25.0 MHz | MIPI1 PLL | CONFIRMED | ug-p10, schematic-p07 |
| clk-25m-2 | 25.0 MHz | PLLIN1 | CONFIRMED | ug-p10, schematic-p06 |
| clk-25m-3 | 25.0 MHz | MIPI0 PLL | CONFIRMED | ug-p10, schematic-p05 |
| clk-33m33 | 33.33 MHz | PLLIN1, OOB PLL pll_inst2 | CONFIRMED | ug-p10, schematic-p06, oob-peri-xml |
| clk-74m25 | 74.25 MHz | PLLIN1, video timing | CONFIRMED | ug-p10, schematic-p07 |
| clk-100m-0 | 100.0 MHz | PLLIN1 | CONFIRMED | ug-p10, schematic-p05 |
| clk-100m-1 | 100.0 MHz | PLLIN1, OOB PLL pllep | CONFIRMED | ug-p10, schematic-p06, oob-peri-xml |
| clk-100m-2 | 100.0 MHz | PLLIN1 | CONFIRMED | ug-p10, schematic-p05 |
| clk-100m-hcsl | 100.0 MHz | Q0_REFCLK1 (PCIe) | CONFIRMED | ug-p10, schematic-p10 |
| clk-156m25-hcsl | 156.25 MHz | Q1_REFCLK0 (SFP+ quad) | CONFIRMED | ug-p10, schematic-p10 |
| clk-si5338 | UNVERIFIED | Q1/Q2/Q3_REFCLK1, FPGA_SI5338_CLK | CONFIRMED | schematic-p10, ug-p10 |
| clk-12m-ftdi | 12.0 MHz | U25 FT4232H | CONFIRMED | schematic-p17 |
| clk-25m-eth | 25.0 MHz | U29 RTL8211FI | CONFIRMED | schematic-p18 |

## Bring-up and development

### Bring-up

1. Review every `UNVERIFIED` or `CONFLICT` item before power-up.
2. Confirm rails, clock frequency, reset polarity, boot mode, and debug path from controlled sources.
3. Run the FPGA native unified compile; record compile evidence separately from programming and hardware evidence.
4. Bind the RK3588 profile to a real pinned BSP before any build claim.
5. Program, boot, and board-test only with their own evidence receipts.

### Development guide

| Target | Type | Adapter | Exact device | State |
| --- | --- | --- | --- | --- |
| fpga | fpga | efinity | Elitestek TJ375N1156X | CONFIRMED |

- FPGA Stage0 is generated from confirmed `main_clock`, `reset`, and `user_led` facts. A generated project is not a native-build PASS.
- RK3588 remains `PROFILE_READY` until a real source root, pinned BSP commit, build environment, loader, partition layout, and artifacts are explicitly bound.
- Use the System project when both targets and their interface contract must be developed together.

## Uncertainty and conflicts

- `components.regulator-u32` — `UNVERIFIED`
- `components.reset-controller-u12` — `UNVERIFIED`
- `power_domains.ddr-vddq` — `UNVERIFIED`

## Evidence sources

| ID | Type | Owner | Location | Observed | State |
| --- | --- | --- | --- | --- | --- |
| efinity-authority | tool_output | Efinix Inc. | pinout/device-authority/TJ375N1156X.authority.json | 2026-12-10 | CONFIRMED |
| efinity-pinout-report | tool_output | Efinix Inc. | pinout/device-authority/TJ375N1156X.pinout.csv | 2026-12-10 | CONFIRMED |
| oob-peri-xml | board_document | Elitestek Co., Ltd. | demos/tj375n1156x_oob/hardware/tj375n1156x_oob.peri.xml | 2026-12-10 | CONFIRMED |
| oob-project-xml | board_document | Elitestek Co., Ltd. | demos/tj375n1156x_oob/hardware/tj375n1156x_oob.xml | 2026-12-10 | CONFIRMED |
| oob-rtl | board_document | Elitestek Co., Ltd. | demos/tj375n1156x_oob/hardware/pcie_top.v | 2026-12-10 | CONFIRMED |
| oob-sdc | board_document | Elitestek Co., Ltd. | demos/tj375n1156x_oob/hardware/tj375n1156x_oob.pt.sdc | 2026-12-10 | CONFIRMED |
| qsg-p01 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-qsg-v1.1.pdf | 2026-12-10 | CONFIRMED |
| qsg-p02 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-qsg-v1.1.pdf | 2026-12-10 | CONFIRMED |
| schematic-p01 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p02 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p03 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p04 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p05 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p06 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p07 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p08 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p09 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p10 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p11 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p12 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p13 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p14 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p15 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p16 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p17 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p18 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| schematic-p19 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156xdevboard_sch_reva1_v1.2.pdf | 2026-12-10 | CONFIRMED |
| ug-p01 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p02 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p03 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p04 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p05 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p06 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p07 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p08 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p09 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p10 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p11 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p12 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p13 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p14 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p15 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p16 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p17 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p18 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p19 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p20 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p21 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p22 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p23 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p24 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p25 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p26 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p27 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p28 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p29 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p30 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p31 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p32 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p33 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p34 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p35 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p36 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p37 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p38 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p39 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p40 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p41 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p42 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p43 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p44 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p45 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p46 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p47 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p48 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p49 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |
| ug-p50 | board_document | Elitestek Co., Ltd. | docs/source/tj375n1156x-devkit-ug-v1.7.pdf | 2026-12-10 | CONFIRMED |

Distributor and community pages are discovery-only and cannot confirm electrical or functional facts.
