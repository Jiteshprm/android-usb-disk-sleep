#!/system/bin/sh
# Keeps the disk's sleep timer set: at the start of the box, and again whenever the drive is plugged back in, since the
# disk forgets it without power. Runs as long as the box does. Once a minute it looks at the number the box gave the
# USB device, which is another one after each time it's plugged in. That doesn't touch the disk, so it can sleep on.

DIR=$(cd "$(dirname "$0")" && pwd)
EVERY=${EVERY:-60}

# Which USB device the drive is on now; nothing when it isn't mounted.
usb() {
  part=$(grep " /mnt/media_rw/$DRIVE " /proc/mounts | head -n 1 | sed 's/^[^ ]*:\([0-9]*,[0-9]*\) .*/\1/;s/,/:/')
  [ -n "$part" ] && [ -e "/sys/dev/block/$part" ] || return
  d=$(readlink -f "/sys/dev/block/$part")
  while [ -n "$d" ] && [ ! -e "$d/devnum" ]; do d=${d%/*}; done
  [ -n "$d" ] && echo "$(cat "$d/busnum"):$(cat "$d/devnum")"
}

# All of it is read before it runs, so replacing this file doesn't trip the one that's running.
keep() {
  echo $$ > "$DIR/pid"
  rm -f "$DIR/off"
  sh "$DIR/set-timer.sh"
  . "$DIR/settings"
  last=$(usb)
  while sleep "$EVERY"; do
    # Uninstalled, or another one has taken over.
    [ "$(cat "$DIR/pid" 2>/dev/null)" = $$ ] || exit 0
    [ -e "$DIR/off" ] && continue
    . "$DIR/settings"
    now=$(usb)
    [ -n "$now" ] && [ "$now" != "$last" ] || continue
    echo "$(date '+%Y-%m-%d %H:%M:%S') The drive was plugged in again" >> "$DIR/log"
    sh "$DIR/set-timer.sh"
    last=$now
  done
}
keep
exit 0
