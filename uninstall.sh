#!/bin/sh
# Turns the disk's timer off and takes everything off the box again:  ./uninstall.sh <box>
set -e
ROOT=${ROOT:-/data/adb}
BOX=$1
[ -n "$BOX" ] || { echo "usage: $0 <box>"; exit 2; }
box() { adb -s "$BOX" shell "$@" < /dev/null; }
case $BOX in *:*) adb connect "$BOX" > /dev/null;; esac
[ "$(box id -u | tr -d '\r')" = 0 ] || { echo "adb isn't root on the box. Try: adb -s $BOX root"; exit 1; }
box "[ -d '$ROOT/disk-sleep' ]" || { echo "It isn't installed"; exit 0; }
box "sh '$ROOT/disk-sleep/set-timer.sh' off" || echo "The timer couldn't be turned off (is the drive plugged in?). It may be forgotten when the drive loses power."
box "rm -r '$ROOT/disk-sleep'; rm -f '$ROOT/service.d/disk-sleep.sh'"
echo "Removed."
