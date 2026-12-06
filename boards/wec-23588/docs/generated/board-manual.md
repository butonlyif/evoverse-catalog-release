# WEC-23588 (RK3588) board manual

Revision `v10` · material `1.0.0` · composition `standalone`.

This combined manual presents the resolved product while preserving module and carrier facts as separate machine-owned layers.

## Architecture

```mermaid
flowchart LR
  n_rk3588["rk3588: Rockchip RK3588"]
  n_91_usb01_270["91-usb01-270: 91-USB01-270"]
  n_con1["con1: CON1"]
  n_con2["con2: CON2"]
  n_dc_044a_25a["dc-044a-25a: DC-044A-25A"]
  n_es8311["es8311: ES8311"]
  n_ft232rl["ft232rl: FT232RL"]
  n_hdmi["hdmi: HDMI"]
  n_ip4294cz10_tbr["ip4294cz10-tbr: IP4294CZ10-TBR"]
  n_j13["j13: J13"]
  n_kf2edgrm_3_5_2p["kf2edgrm-3.5-2p: KF2EDGRM-3.5-2P"]
  n_klm4g1fete_b041["klm4g1fete-b041: KLM4G1FETE-B041"]
  n_mirco_sim_klb_6p["mirco-sim-klb-6p: MIRCO-SIM-KLB-6P"]
  n_qfa1201p03ac["qfa1201p03ac: QFA1201P03AC"]
  n_qha1251p02ac["qha1251p02ac: QHA1251P02AC"]
  n_qha1251p02ac_p27["qha1251p02ac-p27: QHA1251P02AC"]
  n_rk806["rk806: RK806"]
  n_rk860_2["rk860-2: RK860-2"]
  n_rk860_3["rk860-3: RK860-3"]
  n_rtl8211f_cg_sw["rtl8211f-cg-sw: RTL8211F-CG(SW"]
  n_rtl8211f_cg_sw_p22["rtl8211f-cg-sw-p22: RTL8211F-CG(SW"]
  n_sit3232e["sit3232e: SIT3232E"]
  n_sit3485e["sit3485e: SIT3485E"]
  n_tf_15x15["tf-15x15: TF-15X15"]
  n_usb18_200s_r["usb18-200s-r: usb18-200s-r"]
```

## Development targets

| Target | Type | Adapter | Exact device | State |
| --- | --- | --- | --- | --- |
| rk3588 | soc | rk3588 | Rockchip RK3588 | CONFIRMED |

## Pin coverage

| Target | Coverage | Evidence |
| --- | --- | --- |
| rk3588 | FUNCTIONAL_PINOUT_ONLY | pinout/rk3588.csv |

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
| Device tree | platforms/rk3588/wec-23588.dts (expected DTB wec-23588.dtb) |
| Adapter profile template | platforms/rk3588/profile.template.json |
| Profile readiness | PROFILE_READY (unbound template); binding and readiness are owned by the Adapter |
| Environment requirement | `REQUIRED` |
| Requirement profile reference | platforms/rk3588/profile.template.json |
| Qualification profile | recorded by the Adapter after qualification; left empty at generation |
| Unresolved optional peripherals | — |

Environment installation and readiness are owned by the Adapter (Environment Manager); this Skill records requirements only; fetching and installing BSPs, toolchains, and container images is done by the Adapter, not by generation.
## Hardware

Facts below are rendered once from the resolved module/carrier layers. Intermediate board-to-board connector positions are intentionally excluded.

| ID | Category/Purpose | Manufacturer | Part | State | Sources |
| --- | --- | --- | --- | --- | --- |
| 91-usb01-270 | connector | — | 91-USB01-270 | CONFIRMED | schematic-p25, user-confirmation |
| con1 | connector | — | CON1 | CONFIRMED | schematic-p21, user-confirmation |
| con2 | connector | — | CON2 | CONFIRMED | schematic-p22, user-confirmation |
| dc-044a-25a | connector | — | DC-044A-25A | CONFIRMED | schematic-p15, user-confirmation |
| es8311 | power | — | ES8311 | CONFIRMED | es8311-datasheet, schematic-p2 |
| ft232rl | power | — | FT232RL | CONFIRMED | ft232rl-datasheet, schematic-p2 |
| hdmi | connector | — | HDMI | CONFIRMED | schematic-p24, user-confirmation |
| ip4294cz10-tbr | interface | — | IP4294CZ10-TBR | CONFIRMED | ip4294cz10-tbr-datasheet, schematic-p25 |
| j13 | connector | — | J13 | CONFIRMED | schematic-p26, user-confirmation |
| kf2edgrm-3.5-2p | connector | — | KF2EDGRM-3.5-2P | CONFIRMED | schematic-p15, user-confirmation |
| klm4g1fete-b041 | memory | — | KLM4G1FETE-B041 | CONFIRMED | klm4g1fete-b041-datasheet, schematic-p20 |
| mirco-sim-klb-6p | connector | — | MIRCO-SIM-KLB-6P | CONFIRMED | schematic-p26, user-confirmation |
| qfa1201p03ac | connector | — | QFA1201P03AC | CONFIRMED | schematic-p27, user-confirmation |
| qha1251p02ac | connector | — | QHA1251P02AC | CONFIRMED | schematic-p15, user-confirmation |
| qha1251p02ac-p27 | connector | — | QHA1251P02AC | CONFIRMED | schematic-p27, user-confirmation |
| rk806 | power | — | RK806 | CONFIRMED | rk806-datasheet, schematic-p17 |
| rk860-2 | power | — | RK860-2 | CONFIRMED | rk860-2-datasheet, schematic-p3 |
| rk860-3 | power | — | RK860-3 | CONFIRMED | rk860-3-datasheet, schematic-p3 |
| rtl8211f-cg-sw | interface | — | RTL8211F-CG(SW | CONFIRMED | rtl8211f-cg-sw-datasheet, schematic-p21 |
| rtl8211f-cg-sw-p22 | interface | — | RTL8211F-CG(SW | CONFIRMED | rtl8211f-cg-sw-datasheet, schematic-p22 |
| sit3232e | clock_reset | — | SIT3232E | CONFIRMED | schematic-p2, sit3232e-datasheet |
| sit3485e | clock_reset | — | SIT3485E | CONFIRMED | schematic-p2, sit3485e-datasheet |
| tf-15x15 | connector | — | TF-15X15 | CONFIRMED | schematic-p27, user-confirmation |
| usb18-200s-r | connector | — | usb18-200s-r | CONFIRMED | schematic-p25, user-confirmation |
| klm4g1fete-b041 | — | — | KLM4G1FETE-B041 | CONFIRMED | klm4g1fete-b041-datasheet, schematic-p20 |
| combo_mux0-combo_phy | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p13, schematic-p26 |
| emmc-boot_storage | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p10, schematic-p2, schematic-p20, schematic-p8 |
| gmac0-ethernet | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p10, schematic-p21 |
| gmac1-ethernet | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p14, schematic-p22 |
| hdmi_tx0-display | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p12, schematic-p14, schematic-p24, schematic-p6 |
| sdmmc0-storage_sd | — | — | — | CONFIRMED | rk3588-authority, schematic-p27, schematic-p6, schematic-p8 |
| typec_otg0-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p2, schematic-p25, schematic-p9 |
| uart2-debug_uart | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p14, schematic-p27, schematic-p6, schematic-p8 |
| usb2_host1-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p26, schematic-p9 |

## Device behaviors

Electrical behavior derived from the schematic topology (pull-up/pull-down,
driver stage, common-terminal rail). Use these facts when writing RTL and
constraints for buttons, switches, LEDs, displays, and other user-facing
devices.

| ID | Device type | Component | Active level | Segment type | Derivation (from schematic) | State | Sources |
| --- | --- | --- | --- | --- | --- | --- | --- |
| btn-pwr | push_button | qha1251p02ac-p27 | low | — | J5 button shorts the PWR_BUT net to GND through a 22R/5% series resistor (page 27); PWR_BUT is wired to PMIC RK806-1 PWRON pin 4 on page 17 with C514 100nF/10V debounce to GND, so a pressed button pulls PWRON low (RK806 active-low power-on). | CONFIRMED | schematic-p27, schematic-p17 |
| btn-recovery | push_button | qha1251p02ac-p27 | low | — | J8 button shorts the RECOVERY_KEY net to GND through R116 22R/5% (page 27); the same net runs to RK3588 SARADC pin 27 on page 10 where R59 10K/5% ('Must be mounted') pulls it up to VCCA_1V8, so a pressed button reads low (boot-rom recovery sample level). | CONFIRMED | schematic-p27, schematic-p10 |
| led-ethernet | led | rtl8211f-cg-sw | phy_driven | — | CON1/CON2 RJ45 link/activity LEDs are driven by the RTL8211F PHY LED pins, not user GPIO; pages 21/22 carry the LED speed configuration tables (LED1_1/LED1_0/LED0_1/LED0_0 rows for 10/100/1000 LinkTX states) and PHY0/PHY1 act/link net pairs to the connectors. | CONFIRMED | schematic-p21, schematic-p22 |
| led-heartbeat | led | — | high | — | J7 PLD2-3A LED-B (heart-beat LED) anode sits on the VCC_3V3 rail and its cathode returns through R115 2K2/1% to the drain of Q20 SI2302CDS-T1-GE3 N-MOSFET (source to GND, gate driven by GPIO3_C6_Heart_LED through a 1K series resistor, page 27), so the heartbeat LED is lit when GPIO3_C6_Heart_LED drives high. | CONFIRMED | schematic-p27 |
| led-power | led | — | high | — | J7 PLD2-3A LED-A (power LED) anode sits on the VCC_3V3 rail and its cathode returns to GND directly through R114 2K2/1% (page 27), so the power LED is lit whenever VCC_3V3 is present. | CONFIRMED | schematic-p27 |

## Board interfaces

| ID | Protocol | Direction | Endpoints | State | Sources |
| --- | --- | --- | --- | --- | --- |
| combo_mux0-combo_phy | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p13, schematic-p26 |
| combo_mux1-combo_phy | — | — | — | UNVERIFIED | rk3588-authority, schematic-p13, schematic-p4 |
| combo_mux2-combo_phy | — | — | — | UNVERIFIED | rk3588-authority, schematic-p1, schematic-p13, schematic-p4 |
| emmc-boot_storage | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p10, schematic-p2, schematic-p20, schematic-p8 |
| gmac0-ethernet | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p10, schematic-p21 |
| gmac1-ethernet | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p14, schematic-p22 |
| hdmi_tx0-display | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p12, schematic-p14, schematic-p24, schematic-p6 |
| hdmi_tx1-display | — | — | — | UNVERIFIED | rk3588-authority, schematic-p10, schematic-p12, schematic-p14, schematic-p6 |
| i2s0-audio | — | — | — | UNVERIFIED | rk3588-authority, schematic-p1, schematic-p10 |
| mipi_csi0-camera | — | — | — | UNVERIFIED | rk3588-authority, schematic-p11, schematic-p2, schematic-p4 |
| mipi_csi1-camera | — | — | — | UNVERIFIED | rk3588-authority, schematic-p11, schematic-p2 |
| pcie30-pcie | — | — | — | UNVERIFIED | rk3588-authority, schematic-p1, schematic-p13, schematic-p14, schematic-p2, schematic-p4, schematic-p6 |
| sdmmc0-storage_sd | — | — | — | CONFIRMED | rk3588-authority, schematic-p27, schematic-p6, schematic-p8 |
| typec_otg0-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p2, schematic-p25, schematic-p9 |
| uart2-debug_uart | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p14, schematic-p27, schematic-p6, schematic-p8 |
| usb2_host0-usb | — | — | — | UNVERIFIED | rk3588-authority, schematic-p1, schematic-p4, schematic-p9 |
| usb2_host1-usb | — | — | — | CONFIRMED | rk3588-authority, schematic-p1, schematic-p26, schematic-p9 |

## Power

| ID | Voltage | Consumers | State | Sources |
| --- | --- | --- | --- | --- |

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

- FPGA Stage0 is generated from confirmed `main_clock`, `reset`, and `user_led` facts. A generated project is not a native-build PASS.
- RK3588 remains `PROFILE_READY` until a real source root, pinned BSP commit, build environment, loader, partition layout, and artifacts are explicitly bound.
- Use the System project when both targets and their interface contract must be developed together.

## Uncertainty and conflicts

- `interfaces.combo_mux1-combo_phy` — `UNVERIFIED`
- `interfaces.combo_mux2-combo_phy` — `UNVERIFIED`
- `interfaces.hdmi_tx1-display` — `UNVERIFIED`
- `interfaces.i2s0-audio` — `UNVERIFIED`
- `interfaces.mipi_csi0-camera` — `UNVERIFIED`
- `interfaces.mipi_csi1-camera` — `UNVERIFIED`
- `interfaces.pcie30-pcie` — `UNVERIFIED`
- `interfaces.usb2_host0-usb` — `UNVERIFIED`
- `development_targets.rk3588.environment_requirement` — `REQUIRED`
- source `es8311-datasheet` — `UNVERIFIED`
- source `ft232rl-datasheet` — `UNVERIFIED`
- source `ip4294cz10-tbr-datasheet` — `UNVERIFIED`
- source `klm4g1fete-b041-datasheet` — `UNVERIFIED`
- source `rk3588-datasheet` — `UNVERIFIED`
- source `rk806-datasheet` — `UNVERIFIED`
- source `rk860-2-datasheet` — `UNVERIFIED`
- source `rk860-3-datasheet` — `UNVERIFIED`
- source `rtl8211f-cg-sw-datasheet` — `UNVERIFIED`
- source `sit3232e-datasheet` — `UNVERIFIED`
- source `sit3485e-datasheet` — `UNVERIFIED`
- source `user-confirmation` — `UNVERIFIED`

## Evidence sources

| ID | Type | Owner | Location | Observed | State |
| --- | --- | --- | --- | --- | --- |
| es8311-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| ft232rl-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| ip4294cz10-tbr-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| klm4g1fete-b041-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| rk3588-authority | manufacturer_document | Rockchip | RK3588_PinOut_V1.1_20220922.xlsx | 2026-12-06 | CONFIRMED |
| rk3588-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| rk806-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| rk860-2-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| rk860-3-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| rockchip-linux-kernel-6.1 | git_repository | rockchip-linux | https://github.com/rockchip-linux/kernel | 2026-12-06 | CONFIRMED |
| rockchip-linux-sdk-org | web_page | rockchip-linux | https://github.com/rockchip-linux | 2026-12-06 | CONFIRMED |
| rockchip-linux-uboot | git_repository | rockchip-linux | https://github.com/rockchip-linux/u-boot | 2026-12-06 | CONFIRMED |
| rtl8211f-cg-sw-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| schematic-p1 | board_document | board-owner | wec23588-v11-schematic page 1 | 2026-12-06 | CONFIRMED |
| schematic-p10 | board_document | board-owner | wec23588-v11-schematic page 10 | 2026-12-06 | CONFIRMED |
| schematic-p11 | board_document | board-owner | wec23588-v11-schematic page 11 | 2026-12-06 | CONFIRMED |
| schematic-p12 | board_document | board-owner | wec23588-v11-schematic page 12 | 2026-12-06 | CONFIRMED |
| schematic-p13 | board_document | board-owner | wec23588-v11-schematic page 13 | 2026-12-06 | CONFIRMED |
| schematic-p14 | board_document | board-owner | wec23588-v11-schematic page 14 | 2026-12-06 | CONFIRMED |
| schematic-p15 | board_document | board-owner | wec23588-v11-schematic page 15 | 2026-12-06 | CONFIRMED |
| schematic-p17 | board_document | board-owner | wec23588-v11-schematic page 17 | 2026-12-06 | CONFIRMED |
| schematic-p2 | board_document | board-owner | wec23588-v11-schematic page 2 | 2026-12-06 | CONFIRMED |
| schematic-p20 | board_document | board-owner | wec23588-v11-schematic page 20 | 2026-12-06 | CONFIRMED |
| schematic-p21 | board_document | board-owner | wec23588-v11-schematic page 21 | 2026-12-06 | CONFIRMED |
| schematic-p22 | board_document | board-owner | wec23588-v11-schematic page 22 | 2026-12-06 | CONFIRMED |
| schematic-p24 | board_document | board-owner | wec23588-v11-schematic page 24 | 2026-12-06 | CONFIRMED |
| schematic-p25 | board_document | board-owner | wec23588-v11-schematic page 25 | 2026-12-06 | CONFIRMED |
| schematic-p26 | board_document | board-owner | wec23588-v11-schematic page 26 | 2026-12-06 | CONFIRMED |
| schematic-p27 | board_document | board-owner | wec23588-v11-schematic page 27 | 2026-12-06 | CONFIRMED |
| schematic-p3 | board_document | board-owner | wec23588-v11-schematic page 3 | 2026-12-06 | CONFIRMED |
| schematic-p4 | board_document | board-owner | wec23588-v11-schematic page 4 | 2026-12-06 | CONFIRMED |
| schematic-p6 | board_document | board-owner | wec23588-v11-schematic page 6 | 2026-12-06 | CONFIRMED |
| schematic-p8 | board_document | board-owner | wec23588-v11-schematic page 8 | 2026-12-06 | CONFIRMED |
| schematic-p9 | board_document | board-owner | wec23588-v11-schematic page 9 | 2026-12-06 | CONFIRMED |
| sit3232e-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| sit3485e-datasheet | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |
| user-confirmation | manufacturer_document | unverified | unresolved | 2026-12-06 | UNVERIFIED |

Distributor and community pages are discovery-only and cannot confirm electrical or functional facts.
