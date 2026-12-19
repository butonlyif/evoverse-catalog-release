# TJ375N1156X Development Board (catalog item manifest)

- **Board id**: `tj375n1156x-devkit`
- **Kit part number**: TJ375N1156X-DK
- **Vendor**: Elitestek Co., Ltd. (TJ-Series TJ375 N1156X Development Board)
- **Board revision**: A1 (schematic document version 1.2, 2026-03-30)
- **FPGA**: Efinix TJ375N1156X, Titanium family, 1156-ball FBGA, timing model C4
- **Adapters**: `efinity` (FPGA target)
- **Material version**: 1.0.0
- **Generation status**: `GENERATED`; Stage0 Efinity compile PASS (bootstrap + replay); no programming, no board validation

## What this item contains

| Path | Content |
| --- | --- |
| `board.yaml` | Identity, standalone composition, FPGA development target |
| `hardware.yaml` | Components, device behaviours, interfaces, power, clocks, memories, debug chains, capabilities, cross-chip links |
| `sources.yaml` | Provenance for every cited page (schematic sheets 1-19, UG pages 1-50, QSG pages 1-2, OOB project files) |
| `pinout/fpga.csv` | 564 confirmed ball-level rows, read from the schematic geometry and cross-checked against the UG pin tables |
| `pinout/fpga.candidate.csv`, `pinout/fpga.grounding-report.json` | Geometrically grounded extraction draft and its per-pin report |
| `pinout/device-authority/` | Efinity 2026.1 pinout report for TJ375N1156X and the derived exact-part authority (1156 balls) |
| `constraints/tj375n1156x-devkit.banks.isf` | Board IO-bank voltages (OOB reference configuration) |
| `jackets/stage0/` | Generated Stage0 Efinity project, pins ISF, SDC and RTL |
| `docs/generated/board-manual.md` | Consolidated board manual (architecture, tables, bring-up, evidence) |
| `docs/source/` | Controlled first-party documents (schematic, user guide, quick start guide) |
| `demos/tj375n1156x_oob/` | Official out-of-box reference design (Efinity project, peri.xml, SDC, RTL, bitstream) |

## Evidence boundaries

- The pinout is board-level evidence: geometric schematic reading plus the
  vendor user-guide pin tables, with every ball resolved through the Efinity
  package report. Unexplained differences between the two vendor vocabularies
  are recorded in the row notes (AC-coupling `_C_`, transceiver-side `_T_`,
  FMC clock index, `FX10_`/`FPGA_` CDI aliases).
- **Stage0 native compile**: PASS (bootstrap + replay, Efinity 2026.1,
  bitstream generated). **Not run**: bitstream programming, eMMC/SD/PCIe/
  Ethernet bring-up, any hardware measurement. A compile PASS is
  implementation evidence, not hardware-validation evidence.
- The `docs/source/` PDFs are the vendor's own documents. **Check
  redistribution terms with Elitestek/Efinix before this item is published to
  a public catalog**; the digests are recorded in `sources.yaml` so the bytes
  can be verified.
- Manufacturer attributions that rest only on a part-number family convention
  are marked `manufacturer_state: UNVERIFIED` in `hardware.yaml`; three facts
  (`regulator-u32`, `reset-controller-u12`, `ddr-vddq`) remain `UNVERIFIED`
  and are listed in the manual's uncertainty section.

## Publication checklist (evoverse-catalog)

1. Copy `catalog/boards/tj375n1156x-devkit/` into `evoverse-catalog/boards/`.
2. Register the item in `catalog.yaml` under `items.boards` with
   `id`, `path`, `version`, `provenance`, `license` and `status`.
3. Keep this `.md` manifest at the item root (otherwise the catalog validator
   reports `ITEM_MANIFEST_MISSING`).
4. Run `scripts/refresh_digest.py`, push, tag `catalog-v<version>`, then
   `scripts/publish_catalog.py`.
5. After a customer sync, confirm visibility with
   `evoverse catalog status --require-board tj375n1156x-devkit`.
