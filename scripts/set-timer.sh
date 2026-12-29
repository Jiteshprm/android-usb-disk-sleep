#!/system/bin/sh
# Tells the USB disk to stop turning by itself after a while without use. The disk has its own timer for that, but
# forgets it when it loses power, so keep-timer.sh runs this when the box starts and when the drive is plugged back in.
#
#   sh set-timer.sh        sets the timer now
#   sh set-timer.sh off    turns it off until the next start, or until it's set again
#
# DRIVE and MINUTES are in the file "settings" next to this one.

DIR=$(cd "$(dirname "$0")" && pwd)
MINUTES=20
. "$DIR/settings" || exit 1

say() {
  echo "$(date '+%Y-%m-%d %H:%M:%S') $*" >> "$DIR/log"
  tail -n 50 "$DIR/log" > "$DIR/log.tmp" && mv "$DIR/log.tmp" "$DIR/log"
  echo "$*"
}

case $MINUTES in ''|*[!0-9]*) say "MINUTES has to be a number from 1 to 20"; exit 1;; esac
[ "$MINUTES" -ge 1 ] && [ "$MINUTES" -le 20 ] || { say "MINUTES has to be from 1 to 20"; exit 1; }
[ -n "$DRIVE" ] || { say "DRIVE isn't set"; exit 1; }

# keep-timer.sh leaves it alone while this is there.
if [ "$1" = off ]; then : > "$DIR/off"; else rm -f "$DIR/off"; fi

until [ "$(getprop sys.boot_completed)" = 1 ]; do sleep 5; done

# Up to 5 minutes for the drive to be there. Its partition is known by where it's mounted, the disk by its partition:
# the disk's name (sda, sdb...) can change.
i=0
while :; do
  part=$(grep " /mnt/media_rw/$DRIVE " /proc/mounts | head -n 1 | sed 's/^[^ ]*:\([0-9]*,[0-9]*\) .*/\1/;s/,/:/')
  [ -n "$part" ] && [ -e "/sys/dev/block/$part" ] && break
  i=$((i + 1))
  [ $i -ge 60 ] && { say "The drive $DRIVE isn't there"; exit 1; }
  sleep 5
done
disk=$(basename "$(dirname "$(readlink -f "/sys/dev/block/$part")")")

count=$((MINUTES * 12)) # in steps of 5 seconds
[ "$1" = off ] && count=0
for _ in 1 2 3; do
  if out=$("$DIR/spin" timer "/dev/block/$disk" $count 2>&1); then say "$disk: $out"; exit 0; fi
  sleep 10
done
say "$disk: $out"
exit 1
