English | [中文](README.md)

# wec-23588 BSP (public-source deliverable)

This directory carries the RK3588 BSP identity for WEC-23588; `manifest.json`
is the Adapter qualification input (requirement-based BSP manifest).

## Contents

- `manifest.json`: superproject `7f42e53799e9…` (4 gitlink components) +
  loaders + partition layout + build container identity. **Bundle bytes are
  NOT carried by git**: they ship as GitHub Release assets, with per-file
  sha256 under `bundleFiles` and the download pattern in `release.urlPattern`.
- `loaders/`: the four boot blobs from pinned rkbin `3e288fe8` (spl/ddr/bl31/
  bl32, byte-verified sha256) plus the Rockchip license text.
- `layouts/wec-23588-parameter.txt`: GPT partition layout (byte-identical to
  the built image's parameter artifact, sha256 `a4b7b520…`).

## Materialization

1. Download every `.bundle` listed in `manifest.json.bundleFiles` and verify
   each sha256.
2. `git clone superproject.bundle`, then clone each component bundle into its
   gitlink path.
3. Materialization target (Adapter candidate root):
   `<EVOVERSE_HOME>/bsp/wec-23588/7f42e537`.

Build environment: container `evoverse/rk-image-builder:2026.12.1`
(`sha256:696a10d1…`); the cross toolchain is produced by the buildroot build
itself (`aarch64-buildroot-linux-gnu-`, glibc 2.44 sysroot).

## Qualification state

The BSP tree passed the compile/build gates (build id
`fw-20261206-wec23588-c1`); **on-board boot validation has not been run**
(`UNQUALIFIED_NO_BOOT`). See `../wec-23588.en.md`.
