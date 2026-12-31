[English](README.en.md) | 中文

# wec-23588 BSP（public-source 交付）

本目录是 WEC-23588 的 RK3588 BSP 身份目录，`manifest.json` 是 Adapter
资格判定（requirement-based BSP manifest）的输入。

## 内容

- `manifest.json`：superproject `7f42e53799e9…`（4 个 gitlink 组件）+ loaders
  + 分区布局 + 构建容器身份。**bundle 字节不进 git 树**：以 GitHub Release
  资产交付，逐文件 sha256 见 `bundleFiles`，按 `release.urlPattern` 下载。
- `loaders/`：rkbin 固定提交 `3e288fe8` 内的 4 个引导 blob（spl/ddr/bl31/bl32，
  逐字节 sha256 已核对）+ Rockchip 许可文本。
- `layouts/wec-23588-parameter.txt`：GPT 分区布局（与构建产物逐字节一致，
  sha256 `a4b7b520…`）。

## 物化步骤

1. 按 `manifest.json.bundleFiles` 下载全部 `.bundle` 并核对 sha256。
2. `git clone superproject.bundle`，将各组件 bundle clone 进对应 gitlink 路径。
3. 物化目标（Adapter 候选根）：`<EVOVERSE_HOME>/bsp/wec-23588/7f42e537`。

构建环境：容器 `evoverse/rk-image-builder:2026.12.1`
（`sha256:696a10d1…`），交叉工具链由 buildroot 构建自产
（`aarch64-buildroot-linux-gnu-`，glibc 2.44 sysroot）。

## 资格状态

BSP 树通过 compile/build 门禁（build id `fw-20261206-wec23588-c1`）；
**板上启动验证未执行**（`UNQUALIFIED_NO_BOOT`）。详见 `../wec-23588.md`。
