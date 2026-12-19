English | [中文](README.md)

# tj375n1156x_oob — Official Out-of-Box Reference Design

The official out-of-box reference design for the TJ375N1156X devkit (PCIe
endpoint direction), ingested verbatim as the bitstream-level authoritative
reference material.

## Contents

| Path | Content |
|---|---|
| `hardware/tj375n1156x_oob.xml` | Efinity project XML (`enf_proj` namespace) |
| `hardware/tj375n1156x_oob.peri.xml` | PT interface design database (produced by the Efinity PT tools; a project source file) |
| `hardware/tj375n1156x_oob.pt.sdc` | Top-level timing constraints |
| `hardware/pcie_top.v` / `hardware/debug_top.v` | Reference RTL (PCIe endpoint + debug variant) |
| `hardware/debug_profile.json` | Debug profile |
| `hardware/bitstream/` | Prebuilt bitstream (`.bit` / `.hex`) |
| `scripts-driver/` | Three host-driver variants: `c-code-sysfs` / `linux-kernel-mod` / `python-script` (each with its own LICENSE) |

## Evidence boundary

- This demo is **official reference material ingested as-is**: project
  compilability, bitstream behavior and the PCIe link follow the official
  release state; the catalog has not independently re-tested the bitstream
  (re-test without a board: NOT_RUN).
- `hardware/bitstream/` is a tracked large binary (about 22.6MB) — in tension
  with the "no regular full images in the catalog" principle; the keep/slim
  ruling belongs to migration P5.
- The driver scripts are external-source material and count as untrusted input
  under repository rules; review and verify before use.
