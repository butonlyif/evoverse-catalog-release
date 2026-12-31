English introduction | [Item manifest](tj375n1156x-devkit.md)

# TJ375N1156X Development Board (TJ-Series)

A standalone FPGA development board from Elitestek (kit part number
`TJ375N1156X-DK`, board revision A1) built around the Efinix
**TJ375N1156X** Titanium FPGA (1156-ball FBGA, timing model C4). It targets
high-speed serial and memory-intensive designs: PCIe Gen4, four SFP+ cages,
two FMC HPC connectors, LPDDR4 and hard MIPI, with a vendor out-of-box (OOB)
reference design included as an Efinity project.

| Property | Value |
| --- | --- |
| Catalog id | `tj375n1156x-devkit` |
| Vendor | Elitestek Co., Ltd. (TJ-Series TJ375 N1156X Development Board) |
| Board revision | A1 (schematic document version 1.2, 2026-03-30) |
| FPGA | Efinix TJ375N1156X, Titanium family, timing model C4 |
| Composition | Standalone (no carrier or jacket required) |
| Toolchain adapter | `efinity` (Efinity 2026.1) |
| Material version | 1.0.0 (generation status: `draft`) |

## Interfaces and resources

| Area | What the board provides |
| --- | --- |
| PCIe | Gen4 x4 endpoint on SerDes quad Q0, edge connector P5 (reference clock from the edge connector or the on-board 100 MHz oscillator) |
| SFP+ | 4 cages (J9-J12) on SerDes quad Q1 |
| FMC | Two FMC HPC connectors: J14 (quad Q3, LA banks 2A/2B/2C) and J15 (quad Q2) |
| MIPI | Hard MIPI TX and RX blocks (4 each); QSE MIPI TX on connectors P1/P3 |
| Memory | 2 x 32-bit LPDDR4 (DDR0 = U19, DDR1 = U20), 8 GB eMMC (U15), 2 x 512 Mbit SPI NOR configuration flash (U13/U14) |
| Ethernet | 10/100/1000 Mbps RGMII through an RTL8211FI PHY |
| User I/O | 6 user LEDs, 2 user buttons, configuration reset switch SW2, CDONE indicator LED8 |
| Clocks | Four 25 MHz references (MIPI PLLs and PLLIN1), 33.33 MHz (OOB PLL), 74.25 MHz (video), 100 MHz (PLLIN1) |
| Debug / config | JTAG through the on-board FT4232H (U25) and header J16; configuration via JTAG or SPI active x1/x4/x8 through the JTAG bridge |

Every row above is traced to a schematic sheet or a vendor user-guide page in
`hardware.yaml` / `sources.yaml`; the pinout (`pinout/fpga.csv`) lists 564
confirmed balls, read from the schematic geometry and cross-checked against
the user-guide pin tables and the Efinity 2026.1 package report.

## What the catalog item contains

| Path | Content |
| --- | --- |
| `board.yaml` | Identity, standalone composition, FPGA development target |
| `hardware.yaml` | Components, interfaces, power domains, clocks, memories, debug chains, capabilities |
| `pinout/` | Confirmed ball-level pinout, grounding report and the Efinity device authority |
| `constraints/` | Board IO-bank voltages (OOB reference configuration) |
| `jackets/stage0/` | Generated Stage0 Efinity project (pins ISF, SDC, RTL) |
| `demos/tj375n1156x_oob/` | Vendor out-of-box reference design: Efinity project, `peri.xml`, SDC, RTL and bitstream |
| `docs/generated/board-manual.md` | Consolidated board manual (architecture, tables, bring-up, evidence) |

## What has and has not been verified

- **Done**: pinout confirmation (564 balls) and a Stage0 native compile that
  passes twice in a row (bootstrap + replay, Efinity 2026.1, bitstream
  generated).
- **Not run**: bitstream programming, eMMC / SD / PCIe / Ethernet bring-up,
  and any hardware measurement. A compile pass is implementation evidence,
  not hardware-validation evidence.
- Three component facts (regulator U32, reset controller U12, DDR VDDQ) are
  still marked `UNVERIFIED` in `hardware.yaml` and listed in the manual's
  uncertainty section.
- The vendor PDFs under `docs/source/` are the vendor's own documents; check
  their redistribution terms with Elitestek / Efinix before publishing this
  item to a public catalog.

## Getting started with the EvoVerse SDK

1. Sync or import the catalog and confirm the board is visible:
   `evoverse catalog status --require-board tj375n1156x-devkit`.
2. Open the OOB reference design (`demos/tj375n1156x_oob/`) in Efinity 2026.1
   to reproduce the pinout and constraint setup.
3. Treat the pinout and the Stage0 project as the starting point for your
   own design; keep `constraints/*.isf` replay-safe and keep `peri.xml` under
   version control (see the EvoVerse Efinity hard constraints).
