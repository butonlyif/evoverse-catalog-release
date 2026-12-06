English | [中文](LICENSES.md)

# BSP license inventory (loaders/)

Loader license decisions are recorded in `bspSelection.licenses` of
`manifest.json`; this page is the human-readable inventory.

This directory contains only the boot binaries from the pinned Rockchip
`rkbin @ 3e288fe8` commit and their license text:

| File | Source | License |
|---|---|---|
| rk3588_spl_v1.14.bin | rkbin/bin/rk35/ | Rockchip license (see [LICENSE](LICENSE): use/copy/distribute granted; no decompiling; keep notices; AS IS) |
| rk3588_ddr_lp4_2112MHz_lp5_2400MHz_v1.24.bin | rkbin/bin/rk35/ | same |
| rk3588_bl31_v1.56.elf | rkbin/bin/rk35/ | same |
| rk3588_bl32_v1.23.bin | rkbin/bin/rk35/ | same |

Kernel/GPL-side licenses are self-evident inside the source tree:
`kernel/COPYING` (GPL-2.0), `u-boot/Licenses/README` (GPL-2.0),
`buildroot/COPYING` (GPL-2.0+), registered in `manifest.json`
`bspSelection.licenses`.
