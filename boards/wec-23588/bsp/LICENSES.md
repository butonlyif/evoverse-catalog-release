[English](LICENSES.en.md) | 中文

# BSP 许可清单（loaders/）

本目录仅含 Rockchip 固定提交 `rkbin @ 3e288fe8` 的引导二进制及其许可文本：

| 文件 | 来源 | 许可 |
|---|---|---|
| rk3588_spl_v1.14.bin | rkbin/bin/rk35/ | Rockchip 许可（见 [LICENSE](LICENSE)：允许使用/复制/分发；禁止反向工程；保留声明；按"现状"提供） |
| rk3588_ddr_lp4_2112MHz_lp5_2400MHz_v1.24.bin | rkbin/bin/rk35/ | 同上 |
| rk3588_bl31_v1.56.elf | rkbin/bin/rk35/ | 同上 |
| rk3588_bl32_v1.23.bin | rkbin/bin/rk35/ | 同上 |

内核/GPL 侧许可在源码树内自证：`kernel/COPYING`（GPL-2.0）、
`u-boot/Licenses/README`（GPL-2.0）、`buildroot/COPYING`（GPL-2.0+），
登记于 `manifest.json` 的 `bspSelection.licenses`。
