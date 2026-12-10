# WS-E2 RK3588 (TBS2009 SOM) board manual

Revision `v1` · material `1.0.0` · composition `module_carrier`.

This combined manual presents the resolved product while preserving module and carrier facts as separate machine-owned layers.

## Architecture

```mermaid
flowchart LR
  n_rk3588["rk3588: Rockchip RK3588"]
  n_fpga["fpga: Efinix TJ375N1156X"]
  n_adf6_80_03_5_l_4_2_a_tr["adf6-80-03.5-l-4-2-a-tr: ADF6-80-03.5-L-4-2-A-TR"]
  n_adf6_80_03_5_l_4_2_a_tr_p33["adf6-80-03.5-l-4-2-a-tr-p33: ADF6-80-03.5-L-4-2-A-TR"]
  n_bwmzcx32h2a_64gi_x["bwmzcx32h2a-64gi-x: BWMZCX32H2A-64GI-X"]
  n_evm_con_btb_01["evm-con-btb-01: BTB_CONNECTOR_0_1"]
  n_evm_con_btb_23["evm-con-btb-23: BTB_CONNECTOR_2_3"]
  n_evm_con_sd["evm-con-sd: LCK-TF-01AH1809-YLG"]
  n_evm_con_sfp["evm-con-sfp: G72SK210C01"]
  n_evm_es8388["evm-es8388: ES8388"]
  n_evm_femdrw032g["evm-femdrw032g: FEMDRW032G-88A19"]
  n_evm_ft232rl["evm-ft232rl: FT232RL-REEL-S"]
  n_evm_ft4232hl["evm-ft4232hl: FT4232HL-REEL"]
  n_evm_lan9252["evm-lan9252: LAN9252I/PT"]
  n_evm_max3232_p4["evm-max3232-p4: MAX3232IPWR"]
  n_evm_rtl8111hs["evm-rtl8111hs: RTL8111HS"]
  n_evm_sgm820b["evm-sgm820b: SGM820B-3.0XTDB8G/TR"]
  n_evm_tja1051t["evm-tja1051t: TJA1051T/3/1J"]
  n_evm_tps548a28["evm-tps548a28: TPS548A28RWWR"]
  n_evm_tps562211["evm-tps562211: TPS562211DRLR"]
  n_evm_tps56528["evm-tps56528: TPS56528DDAR"]
  n_evm_tps568230["evm-tps568230: TPS568230RJER"]
  n_evm_xl9555["evm-xl9555: XL9555"]
  n_evm_yt6801sh["evm-yt6801sh: YT6801SH"]
  n_femdrw128g_88a19["femdrw128g-88a19: FEMDRW128G-88A19"]
  n_rk806_1["rk806-1: RK806-1"]
  n_rk860_2["rk860-2: RK860-2"]
  n_rk860_3["rk860-3: RK860-3"]
  n_rs2cg5705b["rs2cg5705b: RS2CG5705B"]
  n_ddr_schematic["ddr-schematic: lpddr4x"]
  n_evm_emmc_tj["evm-emmc-tj: FEMDRW032G-88A19"]
  n_rk3588 <-->|"combo_mux0-combo_phy"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"combo_mux1-combo_phy"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"combo_mux2-combo_phy"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"emmc-boot_storage"| n_femdrw128g_88a19
  n_tj375n1156x["tj375n1156x"]
  n_rk3588 <-->|"gmac0-ethernet"| n_tj375n1156x
  n_rk3588 <-->|"gmac1-ethernet"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"hdmi_tx0-display"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"hdmi_tx1-display"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"i2s0-audio"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"mipi_csi0-camera"| n_tj375n1156x
  n_rk3588 <-->|"mipi_csi1-camera"| n_tj375n1156x
  n_rk3588 <-->|"pcie30-pcie"| n_tj375n1156x
  n_rk3588 <-->|"sdmmc0-storage_sd"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"typec_otg0-usb"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"uart2-debug_uart"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"usb2_host0-usb"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"usb2_host1-usb"| n_adf6_80_03_5_l_4_2_a_tr
  n_rk3588 <-->|"ethernet x12"| n_fpga
  n_rk3588 <-->|"camera x10"| n_fpga
  n_rk3588 <-->|"camera x10"| n_fpga
  n_rk3588 <-->|"pcie x18"| n_fpga
```

## Development targets

| Target | Type | Adapter | Exact device | State |
| --- | --- | --- | --- | --- |
| rk3588 | soc | rk3588 | Rockchip RK3588 | CONFIRMED |
| fpga | fpga | efinity | Efinix TJ375N1156X | CONFIRMED |

## Pin coverage

| Target | Coverage | Evidence |
| --- | --- | --- |
| rk3588 | FUNCTIONAL_PINOUT_ONLY | pinout/rk3588.csv |
| fpga | FUNCTIONAL_PINOUT_ONLY | pinout/fpga.csv |

## SoC development material

Per SoC development target: the selected official sources, generated files,
declared accelerator facts, the recorded environment requirement, and unresolved
optional peripherals. Environment installation, profile binding, and readiness
verdicts are owned by the Adapter (Environment Manager). Native build, image
packaging, boot, and hardware validation are separate evidence boundaries and
are not claimed here.

### rk3588

| Item | Value |
| --- | --- |
| Adapter | rk3588 |
| Device | Rockchip RK3588 |
| Official BSP source | rockchip-linux-kernel-6.1 — rockchip-linux (https://github.com/rockchip-linux/kernel) CONFIRMED |
| Build environment source | rockchip-linux-sdk-org — rockchip-linux (https://github.com/rockchip-linux) CONFIRMED |
| Host / toolchain | — |
| Device tree | platforms/rk3588/rk3588j-evm.dts (expected DTB ws-e2.dtb) |
| Adapter profile template | platforms/rk3588/profile.template.json |
| Profile readiness | PROFILE_READY (unbound template); binding and readiness are owned by the Adapter |
| Environment requirement | `REQUIRED` |
| Requirement profile reference | platforms/rk3588/profile.template.json |
| Qualification profile | recorded by the Adapter after qualification; left empty at generation |
| Unresolved optional peripherals | pcie3.0-x4 (PCIE30 PORT0+PORT1 经模组 TJ375 Q0, 载板 PCIe/M.2/SATA 插槽), pcie2.0 x3 (combo_mux0/1/2, 载板 PCIe/M.2/SATA), typec0/typec1 (USB3 + DP mux Type-C), usb2.0-host0/host1, hdmi-tx0/hdmi-tx1/hdmi-rx, gmac1-gigabit-ethernet (RTL8111HS); gmac0 经模组 TJ375, sata (SATA30 combo), sdmmc0 (TF 卡座 J6), audio (I2S0 + ES8388), TJ375 侧: SFP+ x2 / SDI 12G x2 / FMC HPC / EtherCAT LAN9252 / CAN-FD x2 / 载板 eMMC 32GB |

Environment installation and readiness are owned by the Adapter (Environment Manager); this Skill records requirements only; fetching and installing BSPs, toolchains, and container images is done by the Adapter, not by generation.
## Hardware

Facts below are rendered once from the resolved module/carrier layers. Intermediate board-to-board connector positions are intentionally excluded.

| ID | Category/Purpose | Manufacturer | Part | State | Sources |
| --- | --- | --- | --- | --- | --- |
| adf6-80-03.5-l-4-2-a-tr | connector | — | ADF6-80-03.5-L-4-2-A-TR | CONFIRMED | schematic-p32, user-confirmation |
| adf6-80-03.5-l-4-2-a-tr-p33 | connector | — | ADF6-80-03.5-L-4-2-A-TR | CONFIRMED | schematic-p33, user-confirmation |
| bwmzcx32h2a-64gi-x | memory | — | BWMZCX32H2A-64GI-X | CONFIRMED | bwmzcx32h2a-64gi-x-datasheet, schematic-p15 |
| evm-con-btb-01 | connector | — | BTB_CONNECTOR_0_1 | CONFIRMED | evm-schematic-p23 |
| evm-con-btb-23 | connector | — | BTB_CONNECTOR_2_3 | CONFIRMED | evm-schematic-p24 |
| evm-con-sd | connector | — | LCK-TF-01AH1809-YLG | CONFIRMED | evm-schematic-p5 |
| evm-con-sfp | connector | — | G72SK210C01 | CONFIRMED | evm-schematic-p17 |
| evm-es8388 | interface | — | ES8388 | CONFIRMED | evm-schematic-p6 |
| evm-femdrw032g | memory | — | FEMDRW032G-88A19 | CONFIRMED | evm-schematic-p15 |
| evm-ft232rl | interface | — | FT232RL-REEL-S | CONFIRMED | evm-schematic-p4 |
| evm-ft4232hl | interface | — | FT4232HL-REEL | CONFIRMED | evm-schematic-p13 |
| evm-lan9252 | interface | — | LAN9252I/PT | CONFIRMED | evm-schematic-p19 |
| evm-max3232-p4 | interface | — | MAX3232IPWR | CONFIRMED | evm-schematic-p4 |
| evm-rtl8111hs | interface | — | RTL8111HS | CONFIRMED | evm-schematic-p10 |
| evm-sgm820b | interface | — | SGM820B-3.0XTDB8G/TR | CONFIRMED | evm-schematic-p5 |
| evm-tja1051t | interface | — | TJA1051T/3/1J | CONFIRMED | evm-schematic-p14 |
| evm-tps548a28 | power | — | TPS548A28RWWR | CONFIRMED | evm-schematic-p22 |
| evm-tps562211 | power | — | TPS562211DRLR | CONFIRMED | evm-schematic-p22 |
| evm-tps56528 | power | — | TPS56528DDAR | CONFIRMED | evm-schematic-p22 |
| evm-tps568230 | power | — | TPS568230RJER | CONFIRMED | evm-schematic-p22 |
| evm-xl9555 | interface | — | XL9555 | CONFIRMED | evm-schematic-p21 |
| evm-yt6801sh | interface | — | YT6801SH | CONFIRMED | evm-schematic-p10 |
| femdrw128g-88a19 | memory | — | FEMDRW128G-88A19 | CONFIRMED | femdrw128g-88a19-datasheet, schematic-p16 |
| rk806-1 | power | — | RK806-1 | CONFIRMED | rk806-1-datasheet, schematic-p13 |
| rk860-2 | power | — | RK860-2 | CONFIRMED | rk860-2-datasheet, schematic-p14 |
| rk860-3 | power | — | RK860-3 | CONFIRMED | rk860-3-datasheet, schematic-p14 |
| rs2cg5705b | clock_reset | — | RS2CG5705B | CONFIRMED | rs2cg5705b-datasheet, schematic-p19 |
| bwmzcx32h2a-64gi-x | — | — | BWMZCX32H2A-64GI-X | CONFIRMED | bwmzcx32h2a-64gi-x-datasheet, schematic-p15 |
| ddr-schematic | — | — | lpddr4x | UNVERIFIED | platforms/rk3588/platform.yaml |
| evm-emmc-tj | — | — | FEMDRW032G-88A19 | CONFIRMED | evm-schematic-p15 |
| femdrw128g-88a19 | — | — | FEMDRW128G-88A19 | CONFIRMED | femdrw128g-88a19-datasheet, schematic-p16 |
| combo_mux0-combo_phy | — | — | — | CONFIRMED | rk3588-authority, schematic-p11, schematic-p32 |
| combo_mux1-combo_phy | — | — | — | CONFIRMED | rk3588-authority, schematic-p11, schematic-p32 |
| combo_mux2-combo_phy | — | — | — | CONFIRMED | rk3588-authority, schematic-p11, schematic-p32 |
| emmc-boot_storage | — | — | — | CONFIRMED | rk3588-authority, schematic-p16, schematic-p2, schematic-p6, schematic-p8 |
| gmac0-ethernet | — | — | — | CONFIRMED | rk3588-authority, schematic-p21, schematic-p8 |
| gmac1-ethernet | — | — | — | CONFIRMED | rk3588-authority, schematic-p12, schematic-p32 |
| hdmi_tx0-display | — | — | — | CONFIRMED | rk3588-authority, schematic-p10, schematic-p12, schematic-p33, schematic-p4 |
| hdmi_tx1-display | — | — | — | CONFIRMED | rk3588-authority, schematic-p10, schematic-p12, schematic-p32, schematic-p4, schematic-p8 |
| i2s0-audio | — | — | — | CONFIRMED | rk3588-authority, schematic-p32, schematic-p8 |
| mipi_csi0-camera | — | — | — | CONFIRMED | rk3588-authority, schematic-p26, schematic-p9 |
| mipi_csi1-camera | — | — | — | CONFIRMED | rk3588-authority, schematic-p26, schematic-p9 |
| pcie30-pcie | — | — | — | CONFIRMED | rk3588-authority, schematic-p11, schematic-p12, schematic-p19, schematic-p26, schematic-p27, schematic-p4 |
| sdmmc0-storage_sd | — | — | — | CONFIRMED | rk3588-authority, schematic-p32, schematic-p4, schematic-p6 |
| typec_otg0-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p32, schematic-p7 |
| uart2-debug_uart | — | — | — | CONFIRMED | rk3588-authority, schematic-p12, schematic-p2, schematic-p32, schematic-p4, schematic-p6 |
| usb2_host0-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p32, schematic-p7 |
| usb2_host1-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p32, schematic-p7 |

## Device behaviors

Electrical behavior derived from the schematic topology (pull-up/pull-down,
driver stage, common-terminal rail). Use these facts when writing RTL and
constraints for buttons, switches, LEDs, displays, and other user-facing
devices.

| ID | Device type | Component | Active level | Segment type | Derivation (from schematic) | State | Sources |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Board interfaces

| ID | Protocol | Direction | Endpoints | State | Sources |
| --- | --- | --- | --- | --- | --- |
| combo_mux0-combo_phy | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p11, schematic-p32 |
| combo_mux1-combo_phy | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p11, schematic-p32 |
| combo_mux2-combo_phy | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p11, schematic-p32 |
| emmc-boot_storage | — | — | rk3588 ↔ femdrw128g-88a19 | CONFIRMED | rk3588-authority, schematic-p16, schematic-p2, schematic-p6, schematic-p8 |
| evm-if-debug-uart2 | — | — | — | CONFIRMED | evm-schematic-p4, evm-schematic-p23 |
| evm-if-fmc | — | — | — | CONFIRMED | evm-schematic-p20, evm-schematic-p24 |
| evm-if-fpga-jtag | — | — | — | CONFIRMED | evm-schematic-p13, evm-schematic-p24 |
| evm-if-gmac1 | — | — | — | CONFIRMED | evm-schematic-p10, evm-schematic-p23 |
| evm-if-i2s0 | — | — | — | CONFIRMED | evm-schematic-p6, evm-schematic-p23 |
| evm-if-sdmmc0 | — | — | — | CONFIRMED | evm-schematic-p5, evm-schematic-p23 |
| evm-if-sfp | — | — | — | CONFIRMED | evm-schematic-p17, evm-schematic-p24 |
| gmac0-ethernet | — | — | rk3588 ↔ tj375n1156x | CONFIRMED | rk3588-authority, schematic-p21, schematic-p8 |
| gmac1-ethernet | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p12, schematic-p32 |
| hdmi_tx0-display | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p10, schematic-p12, schematic-p33, schematic-p4 |
| hdmi_tx1-display | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p10, schematic-p12, schematic-p32, schematic-p4, schematic-p8 |
| i2s0-audio | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p32, schematic-p8 |
| mipi_csi0-camera | — | — | rk3588 ↔ tj375n1156x | CONFIRMED | rk3588-authority, schematic-p26, schematic-p9 |
| mipi_csi1-camera | — | — | rk3588 ↔ tj375n1156x | CONFIRMED | rk3588-authority, schematic-p26, schematic-p9 |
| pcie30-pcie | — | — | rk3588 ↔ tj375n1156x | CONFIRMED | rk3588-authority, schematic-p11, schematic-p12, schematic-p19, schematic-p26, schematic-p27, schematic-p4 |
| sdmmc0-storage_sd | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p32, schematic-p4, schematic-p6 |
| typec_otg0-usb | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p32, schematic-p7 |
| uart2-debug_uart | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p12, schematic-p2, schematic-p32, schematic-p4, schematic-p6 |
| usb2_host0-usb | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p32, schematic-p7 |
| usb2_host1-usb | — | — | rk3588 ↔ adf6-80-03.5-l-4-2-a-tr | CONFIRMED | rk3588-authority, schematic-p32, schematic-p7 |

## Final cross-chip interface contract

| ID | Protocol | Direction | Final endpoints | Clock | Reset | State |
| --- | --- | --- | --- | --- | --- | --- |
| xc-gmac0-ethernet | ethernet | — | rk3588 (12) ↔ fpga (12) | — | — | CONFIRMED |
| xc-mipi_csi0-camera | camera | — | rk3588 (10) ↔ fpga (10) | — | — | CONFIRMED |
| xc-mipi_csi1-camera | camera | — | rk3588 (10) ↔ fpga (10) | — | — | CONFIRMED |
| xc-pcie30-pcie | pcie | — | rk3588 (18) ↔ fpga (18) | — | — | CONFIRMED |

## Power

| ID | Voltage | Consumers | State | Sources |
| --- | --- | --- | --- | --- |
| evm-power-12v | 12V | 12V_IN | CONFIRMED | evm-schematic-p22 |

## Clocks

| ID | Frequency | Consumers | State | Sources |
| --- | --- | --- | --- | --- |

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
| rk3588 | soc | rk3588 | Rockchip RK3588 | CONFIRMED |
| fpga | fpga | efinity | Efinix TJ375N1156X | CONFIRMED |

- FPGA Stage0 is generated from confirmed `main_clock`, `reset`, and `user_led` facts. A generated project is not a native-build PASS.
- RK3588 remains `PROFILE_READY` until a real source root, pinned BSP commit, build environment, loader, partition layout, and artifacts are explicitly bound.
- Use the System project when both targets and their interface contract must be developed together.

## Uncertainty and conflicts

- `memories.ddr-schematic` — `UNVERIFIED`
- `development_targets.rk3588.environment_requirement` — `REQUIRED`
- source `bwmzcx32h2a-64gi-x-datasheet` — `UNVERIFIED`
- source `femdrw128g-88a19-datasheet` — `UNVERIFIED`
- source `rk3588-datasheet` — `UNVERIFIED`
- source `rk806-1-datasheet` — `UNVERIFIED`
- source `rk860-2-datasheet` — `UNVERIFIED`
- source `rk860-3-datasheet` — `UNVERIFIED`
- source `rs2cg5705b-datasheet` — `UNVERIFIED`
- source `user-confirmation` — `UNVERIFIED`

## Evidence sources

| ID | Type | Owner | Location | Observed | State |
| --- | --- | --- | --- | --- | --- |
| bwmzcx32h2a-64gi-x-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| efinity-pinout-report | manufacturer_document | Efinix | TJ375N1156X.pinout.csv (Efinity 2026.1 pinout report 导出) | 2026-12-07 | CONFIRMED |
| evm-schematic-p10 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 10 | 2026-12-07 | CONFIRMED |
| evm-schematic-p11 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 11 | 2026-12-07 | CONFIRMED |
| evm-schematic-p12 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 12 | 2026-12-07 | CONFIRMED |
| evm-schematic-p13 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 13 | 2026-12-07 | CONFIRMED |
| evm-schematic-p14 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 14 | 2026-12-07 | CONFIRMED |
| evm-schematic-p15 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 15 | 2026-12-07 | CONFIRMED |
| evm-schematic-p16 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 16 | 2026-12-07 | CONFIRMED |
| evm-schematic-p19 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 19 | 2026-12-07 | CONFIRMED |
| evm-schematic-p2 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 2 | 2026-12-07 | CONFIRMED |
| evm-schematic-p21 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 21 | 2026-12-07 | CONFIRMED |
| evm-schematic-p26 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 26 | 2026-12-07 | CONFIRMED |
| evm-schematic-p27 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 27 | 2026-12-07 | CONFIRMED |
| evm-schematic-p3 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 3 | 2026-12-07 | CONFIRMED |
| evm-schematic-p32 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 32 | 2026-12-07 | CONFIRMED |
| evm-schematic-p33 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 33 | 2026-12-07 | CONFIRMED |
| evm-schematic-p4 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 4 | 2026-12-07 | CONFIRMED |
| evm-schematic-p6 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 6 | 2026-12-07 | CONFIRMED |
| evm-schematic-p7 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 7 | 2026-12-07 | CONFIRMED |
| evm-schematic-p8 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 8 | 2026-12-07 | CONFIRMED |
| evm-schematic-p9 | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf page 9 | 2026-12-07 | CONFIRMED |
| femdrw128g-88a19-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| rk3588-authority | manufacturer_document | Rockchip | RK3588_PinOut_V1.1_20220922.xlsx | 2026-12-07 | CONFIRMED |
| rk3588-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| rk806-1-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| rk860-2-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| rk860-3-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| rockchip-linux-kernel-6.1 | git_repository | rockchip-linux | https://github.com/rockchip-linux/kernel | 2026-12-06 | CONFIRMED |
| rockchip-linux-sdk-org | web_page | rockchip-linux | https://github.com/rockchip-linux | 2026-12-06 | CONFIRMED |
| rockchip-linux-uboot | git_repository | rockchip-linux | https://github.com/rockchip-linux/u-boot | 2026-12-06 | CONFIRMED |
| rs2cg5705b-datasheet | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| schematic-p10 | board_document | board-owner | ws-e2-som-schematic page 10 | 2026-12-07 | CONFIRMED |
| schematic-p11 | board_document | board-owner | ws-e2-som-schematic page 11 | 2026-12-07 | CONFIRMED |
| schematic-p12 | board_document | board-owner | ws-e2-som-schematic page 12 | 2026-12-07 | CONFIRMED |
| schematic-p13 | board_document | board-owner | ws-e2-som-schematic page 13 | 2026-12-07 | CONFIRMED |
| schematic-p14 | board_document | board-owner | ws-e2-som-schematic page 14 | 2026-12-07 | CONFIRMED |
| schematic-p15 | board_document | board-owner | ws-e2-som-schematic page 15 | 2026-12-07 | CONFIRMED |
| schematic-p16 | board_document | board-owner | ws-e2-som-schematic page 16 | 2026-12-07 | CONFIRMED |
| schematic-p19 | board_document | board-owner | ws-e2-som-schematic page 19 | 2026-12-07 | CONFIRMED |
| schematic-p2 | board_document | board-owner | ws-e2-som-schematic page 2 | 2026-12-07 | CONFIRMED |
| schematic-p21 | board_document | board-owner | ws-e2-som-schematic page 21 | 2026-12-07 | CONFIRMED |
| schematic-p26 | board_document | board-owner | ws-e2-som-schematic page 26 | 2026-12-07 | CONFIRMED |
| schematic-p27 | board_document | board-owner | ws-e2-som-schematic page 27 | 2026-12-07 | CONFIRMED |
| schematic-p3 | board_document | board-owner | ws-e2-som-schematic page 3 | 2026-12-07 | CONFIRMED |
| schematic-p32 | board_document | board-owner | ws-e2-som-schematic page 32 | 2026-12-07 | CONFIRMED |
| schematic-p33 | board_document | board-owner | ws-e2-som-schematic page 33 | 2026-12-07 | CONFIRMED |
| schematic-p4 | board_document | board-owner | ws-e2-som-schematic page 4 | 2026-12-07 | CONFIRMED |
| schematic-p6 | board_document | board-owner | ws-e2-som-schematic page 6 | 2026-12-07 | CONFIRMED |
| schematic-p7 | board_document | board-owner | ws-e2-som-schematic page 7 | 2026-12-07 | CONFIRMED |
| schematic-p8 | board_document | board-owner | ws-e2-som-schematic page 8 | 2026-12-07 | CONFIRMED |
| schematic-p9 | board_document | board-owner | ws-e2-som-schematic page 9 | 2026-12-07 | CONFIRMED |
| tj375-authority | manufacturer_document | Efinix | evoverse-catalog/devices/TJ375N1156X.authority.json (1156 球 part+pins{ball:{bank,functions}}) | 2026-12-07 | CONFIRMED |
| user-confirmation | manufacturer_document | unverified | unresolved | 2026-12-07 | UNVERIFIED |
| ws-e2-evm-schematic | board_document | board-owner | TJ375_RK3588J_EVM_V01_260921-1007.pdf (25 sheets, 易灵思/Elitestek Edison V1.0) | 2026-12-07 | CONFIRMED |
| ws-e2-som-schematic | board_document | board-owner | TBS2009_SOM_NOR_20260917.pdf (34 sheets, 深南电路 RK3588_BOARD_SCH V1.0) | 2026-12-07 | CONFIRMED |

Distributor and community pages are discovery-only and cannot confirm electrical or functional facts.
