# Build Directory

The build directory is used to house all the build files and assets for your application. 

The structure is:

* darwin - macOS specific files
* windows - Windows specific files
* linux - Linux specific files (empaquetado RPM para Fedora)
* appicon.svg / appicon.png - Fuente del logo (ver "Icono" mas abajo)

## Configuracion

`config.yml` (Wails v3) guarda los datos del producto (nombre, version,
empresa, ...) y la configuracion de `wails3 dev`. Si cambias `info`,
regenera los archivos de Windows con:

```bash
wails3 update build-assets -config build/config.yml -dir build -name portway-manager -binaryname portway-manager
```

Los archivos de build (`Taskfile.yml`, `linux/Taskfile.yml`,
`windows/Taskfile.yml`) se invocan desde el `Taskfile.yml` de la raiz via
`wails3 build` / `wails3 package` / `wails3 dev`.

## Windows

- `icon.ico` - Icono de la aplicacion y del instalador.
- `info.json` - Metadatos del exe (clic derecho -> propiedades -> detalles).
- `wails.exe.manifest` - Manifiesto de la aplicacion.
- `nsis/project.nsi`, `nsis/wails_tools.nsh` - Instalador NSIS
  (`wails3 package`, genera `bin/portway-manager-<arch>-installer.exe` e
  incluye el bootstrapper de WebView2).

## macOS

`darwin/` conserva los plists de antes; el proyecto ya no se construye para
macOS (ver `Taskfile.yml`).

## Linux

`wails3 build` solo produce el binario (`bin/portway-manager`). El paquete
RPM para Fedora se arma a mano, orquestado por
`.github/workflows/release-linux-fedora.yaml`:

- `linux/rpm/portway-manager.spec.template` - Plantilla del spec de RPM. El
  workflow reemplaza los tokens `{{.Info.*}}`/`{{.Author.*}}` (leidos de
  `build/config.yml`) y los guarda como `linux/rpm/portway-manager.spec`
  antes de correr `rpmbuild`. Ese `.spec` generado no se versiona (se
  regenera en cada build).
- `linux/portway-manager_0.0.0_amd64/usr/share/applications/io.github.whoisfran.PortwayManager.desktop` -
  Plantilla del `.desktop` (mismo mecanismo de tokens). El nombre de la
  carpeta padre (`portway-manager_0.0.0_amd64`) es solo la convencion de
  layout FHS que usa el workflow para ubicar el icono; no significa que
  exista una version "0.0.0" real.
- `linux/portway-manager_0.0.0_amd64/usr/share/icons/hicolor/<N>x<N>/apps/portway-manager.png` -
  Iconos en 48, 64, 128, 256 y 512, generados desde `appicon.svg`; junto a
  `hicolor/scalable/apps/portway-manager.svg` (copia de `appicon.svg`).

Para probar el empaquetado en un Fedora real (fuera de CI):

```bash
./scripts/build-fedora-local.sh [version] [owner/repo]
```

## Icono

`appicon.svg` es la fuente vectorial del logo; todo lo demas (`appicon.png`,
`windows/icon.ico`, el PNG de Linux) se genera a partir de el. Si cambias el
logo, regenera los tres:

```bash
convert -background none -density 384 build/appicon.svg -resize 1024x1024 build/appicon.png

for s in 16 32 48 64 128 256; do
  convert -background none -density $((s*3)) build/appicon.svg -resize ${s}x${s} /tmp/icon_${s}.png
done
convert /tmp/icon_{16,32,48,64,128,256}.png build/windows/icon.ico

for s in 48 64 128 256 512; do
  convert -background none -density $((s*3)) build/appicon.svg -resize ${s}x${s} \
    build/linux/portway-manager_0.0.0_amd64/usr/share/icons/hicolor/${s}x${s}/apps/portway-manager.png
done
cp build/appicon.svg build/linux/portway-manager_0.0.0_amd64/usr/share/icons/hicolor/scalable/apps/portway-manager.svg
```
