# README

## About

Portway Manager is a desktop client (Wails v3 + Vue) to manage saved connection
profiles and open port-forwarding tunnels through AWS Systems Manager (SSM) or SSH.

Project settings (product name, version, dev mode) live in `build/config.yml`.

## Prerequisites

- Go 1.27+, Node 22+
- Wails v3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`
- Linux: a C toolchain, `pkg-config` and the GTK 4 / WebKitGTK 6.0 development
  packages (Fedora: `gtk4-devel webkitgtk6.0-devel`; Ubuntu 24.04+:
  `libgtk-4-dev libwebkitgtk-6.0-dev`). The old `webkit2_41` build tag no
  longer exists.
- Windows: NSIS (`makensis`) to build the installer.

## Live Development

Run `wails3 dev` in the project directory. It starts the Vite dev server with
hot reload for the frontend and rebuilds/restarts the Go side on changes.

## Building

- `wails3 build` builds the binary into `bin/`.
- `wails3 package` creates the NSIS installer on Windows (`bin/*-installer.exe`).
- Pass `EXTRA_LDFLAGS="-X main.version=v1.2.3 -X main.githubRepo=owner/repo"` to
  set the version shown in the app and the repository used for update checks.
- Fedora RPM: `./scripts/build-fedora-local.sh [version] [owner/repo]`.

Bindings for the frontend are generated into `frontend/bindings` by the build
(`wails3 generate bindings -d frontend/bindings -ts -i`).
