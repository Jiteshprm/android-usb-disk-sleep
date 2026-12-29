#!/bin/sh
# Puts everything on the box and sets the timer.
#
#   ./install.sh <box>                      lists the drives it has
#   ./install.sh <box> <drive> [minutes]    installs it, for that drive (20 minutes unless told otherwise, 1 to 20)
#
# <box> is how adb knows it: its address with the port, for example 192.168.0.10:5555, or its serial number.
set -e
cd "$(dirname "$0")"
ROOT=${ROOT:-/data/adb} # Magisk's folder on the box
BOX=$1 DRIVE=$2 MINUTES=${3:-20}
[ -n "$BOX" ] || { sed -n '4,7s/^# \{0,1\}//p' "$0"; exit 2; }

box() { adb -s "$BOX" shell "$@" < /dev/null; }
case $BOX in *:*) adb connect "$BOX" > /dev/null;; esac
[ "$(box id -u | tr -d '\r')" = 0 ] || { echo "adb isn't root on the box. Try: adb -s $BOX root"; exit 1; }

if [ -z "$DRIVE" ]; then echo "Drives on the box:"; box ls /mnt/media_rw; exit; fi
case $DRIVE in *[!A-Za-z0-9_.-]*) echo "That isn't a drive's name: $DRIVE"; exit 2;; esac
case $MINUTES in ''|*[!0-9]*) echo "Minutes: 1 to 20"; exit 2;; esac
[ "$MINUTES" -ge 1 ] && [ "$MINUTES" -le 20 ] || { echo "Minutes: 1 to 20"; exit 2; }
box "[ -d '/mnt/media_rw/$DRIVE' ]" || { echo "The box has no drive $DRIVE. It has:"; box ls /mnt/media_rw; exit 1; }
box "[ -d '$ROOT/service.d' ]" || { echo "There's no $ROOT/service.d on the box: is Magisk on it?"; exit 1; }

case $(box getprop ro.product.cpu.abi | tr -d '\r') in
  arm64*) arch=arm64;;
  armeabi*) arch=arm;;
  *) echo "Only made for ARM boxes"; exit 1;;
esac
[ -f "build/$arch/spin" ] || ./build.sh

box "mkdir -p '$ROOT/disk-sleep'"
adb -s "$BOX" push "build/$arch/spin" scripts/set-timer.sh scripts/keep-timer.sh "$ROOT/disk-sleep/" > /dev/null
box "printf 'DRIVE=%s\nMINUTES=%s\n' '$DRIVE' '$MINUTES' > '$ROOT/disk-sleep/settings'
printf '#!/system/bin/sh\n/system/bin/setsid /system/bin/sh %s/disk-sleep/keep-timer.sh > /dev/null 2>&1 < /dev/null &\n' '$ROOT' > '$ROOT/service.d/disk-sleep.sh'
chown -R root:root '$ROOT/disk-sleep' '$ROOT/service.d/disk-sleep.sh'
chmod 755 '$ROOT/disk-sleep' '$ROOT/disk-sleep/spin' '$ROOT/disk-sleep/set-timer.sh' '$ROOT/disk-sleep/keep-timer.sh' '$ROOT/service.d/disk-sleep.sh'
chmod 644 '$ROOT/disk-sleep/settings'"
box "sh '$ROOT/disk-sleep/set-timer.sh'"
box "'$ROOT/service.d/disk-sleep.sh'"
echo "Installed. It's set again each time the box starts, and when the drive is plugged back in."
