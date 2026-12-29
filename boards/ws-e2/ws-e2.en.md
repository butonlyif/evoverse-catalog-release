---
ws_manifest_version: 2
kind: module
id: ws-e2
material_version: 1.0.0
revision: V01
fpga:
  vendor: efinix
  family: Titanium
  part: TJ375N1156X
soc:
  vendor: rockchip
  part: RK3588
carriers:
  - rk3588j-evm
---

[中文](ws-e2.md) | English

# WS-E2 — TJ375 + RK3588 heterogeneous core module (SOM_NOR)

![WS-E2 board photo](ws-e2.png)

Efinix **TJ375N1156X** (Titanium, FCBGA1156, sheets 20-31) + Rockchip **RK3588**
(FCBGA1088, sheets 3-18) heterogeneous module. Module schematic authority:
**TBS2009_SOM_NOR** (Shennan Circuits V1.0, 34 sheets, 2026-09-18, sha256
`90F19576…`); carrier: **TJ375_RK3588J_EVM** (Elitestek Edison V1.0, 25 sheets,
2026-09-21, sha256 `33B139DA…`, see the
[carrier page](carriers/rk3588j-evm/rk3588j-evm.en.md)). Board topology,
interfaces and dual-end pinouts derive from geometric schematic reading;
`soc-major-topology.yaml`, `hardware.yaml` and `board.yaml` (kind=module,
carriers=[rk3588j-evm]) are the machine-readable authorities.

## Key storage and boot (NOR variant authority)

| Device | Role | Notes |
|---|---|---|
| GD25LB512MEYIGR | TJ375 config source | QSPI NOR 512Mb, active-serial x4 (FPGA_CDI0-3/SS/CCK, sheet 21 text-verified) |
| BWMZCX32H2A-64GI-X ×2 | RK3588 LPDDR4X DRAM | 4GB 32-bit per package (alt ATL4X8G32M2D-46): U3800=CH0(dies A+B), U3801=CH1(C+D); 8GB / 64-bit total (sheet 15 dual part lines + visual crops) |
| FEMDRW128G-88A19 | RK3588 boot eMMC | 128GB HS400 8bit+DS (sheet 16) |
| RK806-1 | PMIC | RK3588 full-domain power (sheet 13) + RK860-2/3 core DC/DC (sheet 14 U2300/U2301) |
| RS2CG5705B + Y8100 | PCIe clock generator | TSSOP20 (sheet 19), 25MHz reference; PI6C_* net names are legacy naming |

## In-module cross-chip direct links (no BTB)

| Link | RK3588 side | TJ375 side | Evidence |
|---|---|---|---|
| PCIe 3.0 | PCIE30 PORT0(lane0/1)+PORT1(lane2/3) | Q0 SERDES (220nF AC coupling) | sheets 11/26/27 crops |
| MIPI CSI0/CSI1 | MIPI CSI0/CSI1 RX | MIPI0/1_TX (renamed across series caps) | sheets 9/26 net+ball cross-read |
| GMAC0 RGMII | GMAC0 12 nets (TXCLK/RXCLK/TXEN/TXD0-3/RXD0-3/RXDV_CRS) | bank 4B (M1/P2/P4/P5/R5/T3-T5/U1-U3/V1) | sheets 8+21 same-name nets |

## Module exit (BTB)

4× **ADF6-80-03.5-L-4-2-A-TR** (each physical connector drawn as A/B symbol parts):

- **U13A/B + U14A/B** (sheet 32, RK3588 BTB) → carrier `BTB_CONNECTOR_0_1`
  (EVM p23): GPIOB/MIPI DPHY/TYPEC0-1/GPIOL/PCIE20_0-2/HDMI1_TX/HDMI_RX/
  RK_GMAC1(14 nets)/RK_QSE0-1/VCCIO/RK_I2C5-6/RK_UART0/2/7/8/RK_I2S0/
  USB20_HOST0-1/RK_SDMMC0/SARADC/BOOT/RECOVERY/PWRON.
- **U9A/B + U12A/B** (sheet 33, TJ375 BTB) → carrier `BTB_CONNECTOR_2_3`
  (EVM p24): GPIOT/GPIOR/Q1-Q3 SERDES; the RK3588 HDMI0/eDP0 TX data pairs
  (10 differential nets) also exit through this connector.

## FPGA stage0 and banks

- stage0 roles (jackets/stage0/): `main_clock`=CLK_25MHz@M10 (sheet 22 Y11
  oscillator, module-resident), `reset`=CRESET_N@F2 (CRESET_N/CDONE multiplexed
  ball), `user_led`=TJ_USER_LED0 (K1→carrier LED). Stage0 project generated,
  not compiled (native build NOT_RUN).
- banks.isf: `constraints/ws-e2.banks.isf` (replay-safe, set_device_property
  only); the only carrier-rail override is **2D=1.2V**; `import_gpio --dry-run`
  pending after the stage0 peri.xml bootstrap.

## Platform material

- Carrier root `carriers/rk3588j-evm/platform-material.json`: RK3588 platform
  build contract (boardId=ws-e2, carrierId=rk3588j-evm, moduleId=ws-e2).
- `carriers/rk3588j-evm/bsp/`: BSP delivery (manifest.json = Adapter
  qualification input).
- `platforms/rk3588/`: platform build request, catalog candidate, platform.yaml
  and the board DTS.

## Qualification status (honest boundary)

This material was fully regenerated from schematic geometric reading by the
board-create campaign (2026-12-07); the generation chain (vertical /
material-generate / platform-material) is GENERATED with zero missing items.
**Efinity compile (stage0 jacket) and hardware validation NOT_RUN** — this
board carries no compile/hardware PASS claim.

## Board-level derivation status (P4 hardware-fact gate)

Component-level facts carry schematic sheet-level sourcing (tables above,
CONFIRMED), but the **board-level derived facts are still EVB/vendor
placeholders**. The machine-readable authority for the per-item status,
evidence and sources is
`carriers/rk3588j-evm/platforms/rk3588/board-facts.json` (schema
`schemas/board-facts-v1.schema.json`; closed-set validated by
`scripts/validate_catalog.py`, every source ref must exist inside this board
directory). Each fact declares a derivation status `BOARD_DERIVED` /
`VENDOR_PLACEHOLDER` / `UNKNOWN` and evidence `CONFIRMED` / `UNVERIFIED` /
`NOT_RUN`; this document no longer repeats the per-item status.

Until these board-level facts are filled in (or the owner explicitly accepts
the `EXPERIMENTAL` label), this board must not enter formal qualification
builds: build success is not boot qualification, and the `BOOT_TESTED` /
`BOARD_QUALIFIED` gates stay closed. Seven component datasheet sources
(BWMZCX32H / FEMDRW / RK3588 / RK806-1 / RK860-2 / RK860-3 / RS2CG5705B)
remain `UNVERIFIED`.

## Documents

- Generated manual: `carriers/rk3588j-evm/docs/generated/board-manual.md`
- Carrier page: [rk3588j-evm](carriers/rk3588j-evm/rk3588j-evm.en.md)
- Machine-readable authorities: `board.yaml` / `hardware.yaml` /
  `soc-major-topology.yaml`
