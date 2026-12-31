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

[English](ws-e2.en.md) | 中文

# WS-E2 — TJ375 + RK3588 异构核心模组（SOM_NOR）

![WS-E2 板卡照片](ws-e2.png)

Efinix **TJ375N1156X**（Titanium，FCBGA1156，p20-31）+ Rockchip **RK3588**
（FCBGA1088，p3-18）异构模组，模组原理图权威为 **TBS2009_SOM_NOR**（深南电路
V1.0，34 页，2026-09-18，sha256 `90F19576…`）；载板为 **TJ375_RK3588J_EVM**
（易灵思/Elitestek Edison V1.0，25 页，2026-09-21，sha256 `33B139DA…`，
见 [载板页](carriers/rk3588j-evm/rk3588j-evm.md)）。板级拓扑、接口清单与双端
pinout 由原理图几何读图直接派生，顶层 `soc-major-topology.yaml`、`hardware.yaml`
与 `board.yaml`（kind=module，carriers=[rk3588j-evm]）是机器可读权威。

## 关键存储与启动（NOR 变体权威）

| 器件 | 角色 | 说明 |
|---|---|---|
| GD25LB512MEYIGR | TJ375 配置源 | QSPI NOR 512Mb，active-serial x4（FPGA_CDI0-3/SS/CCK，som p21 文字层验证） |
| BWMZCX32H2A-64GI-X ×2 | RK3588 LPDDR4X DRAM | 每封装 4GB 32-bit（备料 ATL4X8G32M2D-46）：U3800=CH0(dies A+B)、U3801=CH1(C+D)；合计 8GB / 64-bit 总线（som p15 双料号行 + 视觉裁图） |
| FEMDRW128G-88A19 | RK3588 启动 eMMC | 128GB HS400 8bit+DS（som p16） |
| RK806-1 | PMIC | RK3588 全域供电（som p13）+ RK860-2/3 核心电（som p14 U2300/U2301） |
| RS2CG5705B + Y8100 | PCIe 时钟发生器 | TSSOP20（som p19），25MHz 基准；网络名 PI6C_* 为遗留命名 |

## 模组内跨片直连（不经 BTB）

| 链路 | RK3588 侧 | TJ375 侧 | 证据 |
|---|---|---|---|
| PCIe 3.0 | PCIE30 PORT0(lane0/1)+PORT1(lane2/3) | Q0 SERDES（220nF AC 耦合） | som p11/p26/p27 裁图 |
| MIPI CSI0/CSI1 | MIPI CSI0/CSI1 RX | MIPI0/1_TX（串容改网名） | som p9/p26 网名+球交叉 |
| GMAC0 RGMII | GMAC0 12 网（TXCLK/RXCLK/TXEN/TXD0-3/RXD0-3/RXDV_CRS） | bank 4B（M1/P2/P4/P5/R5/T3-T5/U1-U3/V1） | som p8+p21 同名网 |

## 模组出板（BTB）

4× **ADF6-80-03.5-L-4-2-A-TR**（每物理连接器 A/B 两个 symbol part）：

- **U13A/B + U14A/B**（som p32，RK3588 BTB）→ 载板 `BTB_CONNECTOR_0_1`（EVM p23）：
  GPIOB/MIPI DPHY/TYPEC0-1/GPIOL/PCIE20_0-2/HDMI1_TX/HDMI_RX/RK_GMAC1(14 网)/
  RK_QSE0-1/VCCIO/RK_I2C5-6/RK_UART0/2/7/8/RK_I2S0/USB20_HOST0-1/RK_SDMMC0/
  SARADC/BOOT/RECOVERY/PWRON。
- **U9A/B + U12A/B**（som p33，TJ375 BTB）→ 载板 `BTB_CONNECTOR_2_3`（EVM p24）：
  GPIOT/GPIOR/Q1-Q3 SERDES；RK3588 HDMI0/eDP0 TX 数据对（10 差分网）也走此连接器。

## FPGA stage0 与 banks

- stage0 角色（jackets/stage0/）：`main_clock`=CLK_25MHz@M10（som p22 Y11 振荡器，
  模组侧）、`reset`=CRESET_N@F2（CRESET_N/CDONE 复用球）、`user_led`=TJ_USER_LED0
  （K1→载板 LED）。stage0 工程已生成未编译（native build NOT_RUN）。
- banks.isf：`constraints/ws-e2.banks.isf`（重放安全，仅 set_device_property）；
  载板实际电源轨唯一 override **2D=1.2V**；`import_gpio --dry-run` 待 stage0
  peri.xml 生成后补跑。

## 平台物料

- 载板根 `carriers/rk3588j-evm/platform-material.json`：RK3588 平台构建契约
  （boardId=ws-e2, carrierId=rk3588j-evm, moduleId=ws-e2）。
- `carriers/rk3588j-evm/bsp/`：BSP 交付（manifest.json = Adapter 资格判定输入）。
- `platforms/rk3588/`：平台构建请求、catalog-candidate、platform.yaml 与板级 DTS。

## 资格状态（诚实边界）

本物料由 board-create 战役（2026-12-07）从原理图几何读图全量重新生成；
生成链（vertical/material-generate/platform-material）全 GENERATED，missing 0。
**Efinity 编译（stage0 jacket）与硬件验证 NOT_RUN**——本板不携带 compile/hardware PASS 声明。

## 板级派生状态（P4 硬件事实门）

器件级事实已有原理图页级溯源（上表，CONFIRMED），但**板级派生事实仍是 EVB/vendor 占位**。
逐项状态、证据与来源以机器可读权威
`carriers/rk3588j-evm/platforms/rk3588/board-facts.json` 为准（schema
`schemas/board-facts-v1.schema.json`；`scripts/validate_catalog.py` 闭集校验，来源引用必须
存在于本板目录内）。每个事实项声明派生状态 `BOARD_DERIVED` / `VENDOR_PLACEHOLDER` /
`UNKNOWN` 与证据 `CONFIRMED` / `UNVERIFIED` / `NOT_RUN`；本文档不再重复逐项状态。

上述板级事实补齐前（或所有者明确接受 `EXPERIMENTAL` 标记前），本板不得进入正式资格构建：构建成功 ≠ 启动资格，`BOOT_TESTED` / `BOARD_QUALIFIED` 门保持关闭。另有 7 份器件 datasheet 源（BWMZCX32H / FEMDRW / RK3588 / RK806-1 / RK860-2 / RK860-3 / RS2CG5705B）`UNVERIFIED` 待补。

## 文档

- 生成手册：`carriers/rk3588j-evm/docs/generated/board-manual.md`
- 载板页：[rk3588j-evm](carriers/rk3588j-evm/rk3588j-evm.md)
- 机器可读权威：`board.yaml` / `hardware.yaml` / `soc-major-topology.yaml`
