# README

## About

Portway Manager is a desktop client (Wails v3 + Vue) to manage saved connection
profiles and open port-forwarding tunnels through AWS Systems Manager (SSM) or SSH.

Project settings (product name, version, dev mode) live in `build/config.yml`.

## Requirements

| | Linux (Fedora) | Windows |
| --- | --- | --- |
| System | Fedora, x86_64 | Windows 10 or later, x64 or arm64 |
| Web runtime | GTK 4 and WebKitGTK 6.0, installed by the RPM | WebView2, added by the installer if missing |
| SSH credentials | A Secret Service provider, such as GNOME Keyring or KWallet | Credential Manager, built in |
| Tray icon | On GNOME, the AppIndicator and KStatusNotifierItem Support extension | Built in |

SSM connections also need, on both platforms:

- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html)
- [Session Manager plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html)
- An AWS profile configured on the computer, with permission to start SSM sessions

SSH connections do not need any extra tools. There is no macOS build.

Portway does not update itself. To upgrade, install the new version over the old one.

## Build prerequisites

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
