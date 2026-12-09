#!/usr/bin/env bash
# Empaqueta un RPM de Fedora localmente, replicando los mismos pasos
# que .github/workflows/release-linux-fedora.yaml, sin necesitar CI
# ni un repo git. Pensado para probar el empaquetado antes de hacer
# un release real.
#
# Uso:
#   ./scripts/build-fedora-local.sh [version] [repo]
#
# version es opcional (default: 0.0.0-dev). No necesita el prefijo "v".
# repo es opcional (default: whoisfran/portway-manager) y va como
# "owner/repo" -- es el mismo valor que en CI viaja como
# main.githubRepo (ver .github/workflows/release-linux-fedora.yaml),
# de donde App.CheckForUpdates lee el ultimo release de GitHub. Solo
# hace falta pasarlo distinto si estas probando este script contra un
# fork.
set -euo pipefail

VERSION="${1:-0.0.0-dev}"
REPO="${2:-whoisfran/portway-manager}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

for bin in wails3 rpmbuild; do
	command -v "$bin" >/dev/null || {
		echo "Falta '$bin' en el PATH." >&2
		exit 1
	}
done

# Lee un valor del bloque "info:" de build/config.yml (claves entre comillas).
cfg() {
	sed -n "s/^  $1: \"\(.*\)\"\(  *#.*\)\{0,1\}$/\1/p" build/config.yml | head -n 1
}

echo "==> Compilando frontend + binario (wails3 build)"
wails3 build EXTRA_LDFLAGS="-X main.version=v$VERSION -X main.githubRepo=$REPO"

echo "==> Generando spec y .desktop desde las plantillas"
spec=$(cat build/linux/rpm/portway-manager.spec.template)
spec=$(echo "$spec" | sed -e "s/{{.Info.ProductVersion}}/$VERSION/g")
spec=$(echo "$spec" | sed -e "s/{{.Info.Comments}}/$(cfg comments)/g")
spec=$(echo "$spec" | sed -e "s/{{.Author.Name}}/$(cfg companyName)/g")
spec=$(echo "$spec" | sed -e "s/{{.libwebkit2gtk.PackageName}}/webkitgtk6.0/g")
spec=$(echo "$spec" | sed -e "s/{{.ChangelogDate}}/$(LC_ALL=C date -u +'%a %b %d %Y')/g")
echo "$spec" >build/linux/rpm/portway-manager.spec

desktop=$(cat "build/linux/portway-manager_0.0.0_amd64/usr/share/applications/io.github.whoisfran.PortwayManager.desktop")
desktop=$(echo "$desktop" | sed -e "s/{{.Info.ProductName}}/$(cfg productName)/g")
desktop=$(echo "$desktop" | sed -e "s/{{.Info.Comments}}/$(cfg comments)/g")
desktop=$(echo "$desktop" | sed -e "s#/usr/local/bin/portway-manager#/usr/bin/portway-manager#g")
echo "$desktop" >build/linux/io.github.whoisfran.PortwayManager.desktop

echo "==> Empaquetando el RPM"
topdir="$ROOT_DIR/build/linux/rpmbuild"
rm -rf "$topdir"
mkdir -p "$topdir"/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

install -m 0755 bin/portway-manager "$topdir/SOURCES/portway-manager"
icons=build/linux/portway-manager_0.0.0_amd64/usr/share/icons/hicolor
for s in 48 64 128 256 512; do
  install -m 0644 "$icons/${s}x${s}/apps/portway-manager.png" "$topdir/SOURCES/portway-manager-${s}.png"
done
install -m 0644 "$icons/scalable/apps/portway-manager.svg" "$topdir/SOURCES/portway-manager.svg"
install -m 0644 build/linux/io.github.whoisfran.PortwayManager.desktop "$topdir/SOURCES/io.github.whoisfran.PortwayManager.desktop"
cp build/linux/rpm/portway-manager.spec "$topdir/SPECS/portway-manager.spec"

rpmbuild --define "_topdir $topdir" -bb "$topdir/SPECS/portway-manager.spec"

output="build/linux/portway-manager_${VERSION}_amd64.rpm"
cp "$topdir"/RPMS/x86_64/*.rpm "$output"

echo
echo "Listo: $output"
echo
echo "Instalar:        sudo dnf install ./$output"
echo "Desinstalar:      sudo dnf remove portway-manager"
echo "Probar el binario sin empaquetar: ./bin/portway-manager"
