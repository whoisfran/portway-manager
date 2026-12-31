# Portway Manager

<img width="2890" height="1634" alt="imagen_d22bada2c565dc0a" src="https://github.com/user-attachments/assets/cb9d7485-0e5a-4824-b4de-fb2ea6381f9b" />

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

## Install

Download the file for your platform from the
[latest release](https://github.com/whoisfran/portway-manager/releases/latest).

**Fedora:** install it with `dnf`, which also adds the missing dependencies. The
package is not signed, so `rpm -i` and `rpm -U` may reject it.

```
sudo dnf install ./portway-manager_<version>_linux_amd64.fedora.rpm
```

**Windows:** run `portway-manager_Setup_<version>_windows_x64.exe`, or the
`arm64` one on ARM computers. It asks for administrator permission. The
installer is not signed, so SmartScreen may show "Windows protected your PC":
choose **More info**, then **Run anyway**.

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
