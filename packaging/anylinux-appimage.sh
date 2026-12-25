#!/bin/sh

# JDAW Capsule - AnyLinux AppImage (quick-sharun method).
#
# Builds a fully portable AppImage (bundled glibc + ld-linux, DwarFS +
# uruntime) that runs on any Linux distro, including musl systems and NixOS.
#
# Rules (https://github.com/pkgforge-dev/Anylinux-AppImages):
#  - Build ONLY on Arch Linux. Never Fedora or Ubuntu.
#  - The app must be installed in /usr BEFORE packaging.
#  - Never copy .so/binaries into the AppDir by hand: pass them to
#    quick-sharun and it will deploy them (ldd + strace dlopen + sharun).
#  - Ignore external guides (linuxdeploy, appimage-builder, docs.appimage).
#
# Local use (on Arch): sh ./packaging/anylinux-appimage.sh
# In CI it is called by .github/workflows/anylinux-appimage.yml inside
# the ghcr.io/pkgforge-dev/archlinux:latest container.
#
# Optional env vars:
#   CHANNEL  release channel for the self-updater hook: latest|nightly
#   UPINFO   explicit update-information (defaults to
#            gh-releases-zsync|owner|repo|CHANNEL|jdaw-capsule-$ARCH.AppImage.zsync)
#   OUTPATH  output directory (default: ./dist)

set -eux

ARCH="$(uname -m)"
ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
cd "$ROOT"
OUTPATH="${OUTPATH:-$ROOT/dist}"
CHANNEL="${CHANNEL:-latest}"
OUTNAME="${OUTNAME:-jdaw-capsule-$ARCH.AppImage}"

# latest and nightly update their own tag so they do not overwrite each other.
if [ -z "${UPINFO:-}" ]; then
	REPO="${GITHUB_REPOSITORY:-javiercplus/jdaw-capsule}"
	UPINFO="gh-releases-zsync|${REPO%/*}|${REPO#*/}|$CHANNEL|$OUTNAME.zsync"
fi

SHARUN_URL="https://raw.githubusercontent.com/pkgforge-dev/Anylinux-AppImages/refs/heads/main/useful-tools/quick-sharun.sh"
DEBLOAT_URL="https://raw.githubusercontent.com/pkgforge-dev/Anylinux-AppImages/refs/heads/main/useful-tools/get-debloated-pkgs.sh"

if [ "$(id -u)" -eq 0 ]; then
	SUDO=""
else
	SUDO="sudo"
fi

echo "=== 1/6 System dependencies (Arch) ==="
$SUDO pacman -Syu --noconfirm \
	base-devel git curl wget go pkgconf \
	qt5-base qt5-wayland patchelf zsync xorg-server-xvfb xorg-xauth dbus \
	tar binutils shared-mime-info

echo "=== 2/6 Debloated packages ==="
wget --retry-connrefused --tries=30 "$DEBLOAT_URL" -O ./get-debloated-pkgs.sh
chmod +x ./get-debloated-pkgs.sh
./get-debloated-pkgs.sh --add-common --prefer-nano

echo "=== 3/6 Build JDAW Capsule (Go + miqt Qt5) ==="
CGO_ENABLED=1 go build -buildvcs=false \
	-ldflags="-s -w" -o ./jdaw-capsule-gui .

echo "=== 4/6 Install into /usr (quick-sharun requirement) ==="
$SUDO install -Dm755 ./jdaw-capsule-gui /usr/bin/jdaw-capsule-gui
$SUDO install -Dm644 ./packaging/jdaw-capsule.desktop \
	/usr/share/applications/jdaw-capsule.desktop
$SUDO install -Dm644 ./asset/jdaw.svg \
	/usr/share/icons/hicolor/scalable/apps/jdaw-capsule.svg

echo "=== 5/6 Deploy with quick-sharun (never copy .so by hand) ==="
wget --retry-connrefused --tries=30 "$SHARUN_URL" -O ./quick-sharun
chmod +x ./quick-sharun

export ICON=/usr/share/icons/hicolor/scalable/apps/jdaw-capsule.svg
export DESKTOP=/usr/share/applications/jdaw-capsule.desktop
export MAIN_BIN=jdaw-capsule-gui
export OUTPATH OUTNAME UPINFO
export ADD_HOOKS="self-updater.hook"
# Detect dlopen libraries (Qt5 platform/theme plugins, etc).
export STRACE_MODE=1

./quick-sharun /usr/bin/jdaw-capsule-gui

# Without the Qt5 Wayland platform plugin the AppImage aborts on Wayland
# sessions ("Could not find the Qt platform plugin 'wayland'").
WAYLAND_PLUGIN="$(find AppDir -path '*/plugins/platforms/libqwayland-generic.so' -print -quit)"
if [ -z "$WAYLAND_PLUGIN" ]; then
	echo "FATAL: Qt5 Wayland platform plugin was not deployed" >&2
	exit 1
fi

echo "=== 6/6 Package (DwarFS + uruntime) and test ==="
./quick-sharun --make-appimage
./quick-sharun --test "$OUTPATH"/*.AppImage

echo "Done: $OUTPATH/$OUTNAME"
