# WED-23588 Device Runtime

[中文](README.md) · [Board overview](../wec-23588.en.md)

The board package owns the Go service, the embedded portal and its sources, the component diagram, the application definitions and a prebuilt Linux ARM64 executable. The existing Catalog and BSP identifier is `wec-23588`. Startup checks for both `wed-23588` and `rockchip,rk3588` in the device tree. Unpacking does not modify firmware or start a service.

## Start on the board

Copy the runtime directory to the board. From that directory, verify the binary and start read-only access. Replace the addresses with the actual private interface and viewer addresses.

```sh
sha256sum -c SHA256SUMS
chmod 755 bin/linux-arm64/evoverse-runtime
./bin/linux-arm64/evoverse-runtime -listen 192.168.100.149:8358 -viewer 192.168.100.239 -read-lan
```

Open http://192.168.100.149:8358/ in a browser. Use /?apps=NPU to filter the application cards. For the current demonstration mode, stop the read-only service first. On an isolated, trusted LAN only, run the following as an administrator.

```sh
mkdir -p /run/wed-jobs
./bin/linux-arm64/evoverse-runtime -listen 192.168.100.149:8358 -board-apps -open-lan
```

Every device on the interface IPv4 subnet can start or stop registered jobs without credentials. HTTP is unencrypted. Never expose this mode to the internet. To restrict control to a specific computer, use -viewer and -read-lan with -board-apps instead of -open-lan and supply a private random token of at least 32 characters in /run/wed-control.key. The package contains no credentials.

## Architecture and limits

- [Sampling](sample.go) and [board discovery](board.go) read Linux and Rockchip interfaces. Missing metrics are unavailable. [The server](main.go) embeds the [page](web/index.html), [styles](web/style.css), [controller](web/app.js), [component data](web/parts.json), and branding. The board is a logical illustration based on the Catalog topology. The logo comes from the manufacturer's operating manual.
- Overview, board, RK3588, applications and system share GET /api/state. Sampling is approximately once a second at idle and every 220 ms during managed execution. Arrows describe the declared path. Device handles, task CPU time, memory and board-wide utilization are sampled separately. Short inference can report zero utilization even after the application reports success.
- [Job management](jobs.go) verifies entrypoint hashes from [38 definitions](wed-apps.json). The apps, models, Python environments and vendor libraries must already exist under /data/evoverse. Applications run as temporary systemd services with root identity, an empty capability set, a read-only system tree, a private working copy and a 300-second limit. Only one managed job runs at a time. Outputs in the copy are discarded on exit. Exit status alone cannot establish hardware success.
- The separate -apps option uses Target Agent on loopback only. It requires a staged app and model, administrator configuration and EVOVERSE_TOKEN. It was not tested on this board. Runtime testing does not qualify the BSP.

## Build and verify

Run Go 1.22 or newer from this directory. Build again after changing the embedded web assets or manifest. Keep [the rkmon MIT license](internal/collect/LICENSE) with the program. The parser, types and parser tests come from [rkmon](https://github.com/isac322/rkmon) at 069eaa6a16e5a20c00726bbe2111f95558458df7.

```sh
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/linux-arm64/evoverse-runtime .
sha256sum bin/linux-arm64/evoverse-runtime > SHA256SUMS
go run . -demo
```

The last command provides simulated data on localhost:8358 without device control.
